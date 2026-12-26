package guard

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"unicode"

	"github.com/ku5ic/claude-kit/go/internal/config"
)

func TestIsSensitive(t *testing.T) {
	t.Parallel()
	cfg := &config.Config{SensitivePaths: []string{"~/.ssh/", "~/.netrc", ".env", ".env.*", "id_*"}}
	cases := map[string]bool{
		"/h/.ssh/id_rsa":          true,
		`"$HOME/.ssh/config"`:     true,
		"~/.netrc":                true,
		"${HOME}/.netrc":          true,
		"/h/.netrc.bak":           false,
		"/p/.env":                 true,
		"/p/.env.production":      true,
		"/p/env.ts":               false,
		"/p/keys/id_ed25519":      true,
		"'/p/.env'":               true,
		"/other/.ssh/known_hosts": false,
		"/h/.aws/../.netrc":       true,
		"/h//.ssh/id_rsa":         true,
		"/h/.ssh":                 true,
		"/h/.sshx":                false,
		"/p/.ENV":                 true,
		"/p/.Env.Production":      true,
		"/p/keys/ID_ED25519":      true,
	}
	for path, want := range cases {
		if got := IsSensitive(cfg, "/h", path); got != want {
			t.Errorf("IsSensitive(%q) = %v, want %v", path, got, want)
		}
	}
}

// A "!entry" is an exception to the entries before it, and a later entry
// overrides it; it never clears a directory a search would read through.
func TestIsSensitiveTakesTheLastEntryAPathMatches(t *testing.T) {
	t.Parallel()
	cfg := &config.Config{SensitivePaths: []string{".env", ".env.*", "!.env.example", "~/.ssh/", "!~/.ssh/known_hosts", "!*.pub", "id_rsa.pub"}}
	cases := map[string]bool{
		"/p/.env.example":        false,
		"/p/.ENV.Example":        false,
		"/p/.env.local":          true,
		"/p/.env":                true,
		"/h/.ssh/known_hosts":    false,
		"/h/.ssh/id_ed25519":     true,
		"/h/.ssh/id_ed25519.pub": false,
		"/h/.ssh/id_rsa.pub":     true,
	}
	for path, want := range cases {
		if got := IsSensitive(cfg, "/h", path); got != want {
			t.Errorf("IsSensitive(%q) = %v, want %v", path, got, want)
		}
	}
	if !SearchesSensitive(cfg, "/h", "/h", "", true) {
		t.Error("a search over home holds ~/.ssh/, whatever its exceptions")
	}
	if SearchesSensitive(cfg, "/h", "", "*example", false) {
		t.Error("a glob that names only an exception names no credential file")
	}
	if got := SensitiveExclusion(cfg); strings.Contains(got, "{!") || strings.Contains(got, ",!") {
		t.Errorf("SensitiveExclusion = %q, holds an exception", got)
	}
}

// An exception never clears a link to a credential file: the target's own
// name decides for it.
func TestAnExceptionDoesNotClearALinkToACredentialFile(t *testing.T) {
	t.Parallel()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("KEY=1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, ".env.example")
	if err := os.Symlink(".env", link); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{SensitivePaths: []string{".env", ".env.*", "!.env.example"}}
	if !IsSensitive(cfg, "/h", link) {
		t.Errorf("IsSensitive(%q) = false for a link to .env", link)
	}
}

// A fixture credential file under scratch holds no secret, but a scratch
// link to a real one is still that file.
func TestSensitiveOutsideScratchSkipsFixturesNotLinks(t *testing.T) {
	t.Parallel()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	home, scratch := filepath.Join(dir, "home"), filepath.Join(dir, "proj", ".claude", "scratch")
	for _, d := range []string{filepath.Join(home, ".ssh"), scratch} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(home, ".ssh", "id_rsa"), filepath.Join(scratch, "k")); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{SensitivePaths: []string{".env", "*.pem", "~/.ssh/"}}
	paths := config.Paths{ClaudeDir: filepath.Join(home, ".claude")}
	for path, want := range map[string]bool{
		filepath.Join(scratch, "fx", ".env"):  false,
		filepath.Join(scratch, "a.pem"):       false,
		filepath.Join(scratch, "k"):           true,
		filepath.Join(dir, "proj", ".env"):    true,
		filepath.Join(home, ".ssh", "id_rsa"): true,
	} {
		if got := SensitiveOutsideScratch(cfg, paths, home, path); got != want {
			t.Errorf("SensitiveOutsideScratch(%q) = %v, want %v", path, got, want)
		}
	}
}

// A glob that names a credential file blocks a search only when a file
// under root it picks out is one.
func TestSearchFindsSensitiveReadsWhatTheGlobPicks(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	for _, name := range []string{"docs/adr/0012-x.md", "keys/dev.p12", ".claude/scratch/fx/key.p12"} {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cfg := &config.Config{SensitivePaths: []string{"*.p12", "~/.ssh/"}}
	cases := []struct {
		root, glob string
		want       bool
	}{
		{filepath.Join(root, "docs"), "*12*", false},
		{filepath.Join(root, "keys"), "*12*", true},
		{filepath.Join(root, "docs"), "*.{md,p12}", false},
		{filepath.Join(root, "docs"), "adr/*12*", true},
		{filepath.Join(root, "missing"), "*12*", true},
		{filepath.Join(root, "docs"), "*.md", false},
		{"", "*12*", true},
		// A fixture under scratch holds no credential, as a Read of it passes.
		{filepath.Join(root, ".claude/scratch/fx"), "*12*", false},
	}
	for _, tc := range cases {
		if got := SearchFindsSensitive(cfg, config.Paths{}, "/h", tc.root, tc.glob, true); got != tc.want {
			t.Errorf("SearchFindsSensitive(%q, %q) = %v, want %v", tc.root, tc.glob, got, tc.want)
		}
	}
}

// A ~/ entry folds case only where the home filesystem does, as on macOS.
// Not parallel: it sets foldsCase, which the parallel tests read.
func TestIsSensitiveFoldsHomeOnlyWhereTheFilesystemDoes(t *testing.T) {
	cfg := &config.Config{SensitivePaths: []string{"~/.ssh/", "~/.netrc"}}
	saved := foldsCase
	t.Cleanup(func() { foldsCase = saved })
	for _, fold := range []bool{true, false} {
		foldsCase = fold
		for _, path := range []string{"/h/.SSH/config", "~/.NETRC", "/H/.ssh/id_rsa", "/h/.ſſh/config", "~/.ßh/config"} {
			if got := IsSensitive(cfg, "/h", path); got != fold {
				t.Errorf("foldsCase %v: IsSensitive(%q) = %v", fold, path, got)
			}
		}
	}
}

// So do the paths a write is checked against. A scratch settings.json stays a
// fixture whatever the case of the folders above it.
func TestProtectedPathsFoldCaseOnlyWhereTheFilesystemDoes(t *testing.T) {
	cfg := &config.Config{RCFiles: []string{"~/.zshrc", "~/.config/fish/conf.d/", "~/.config/fish/config.fish"}, LockfileGlobs: []string{"Gemfile.lock", "packages*.lock.json"}}
	paths := config.Paths{ClaudeDir: "/H/.claude", Overlay: "/H/.claude/claude-kit.local.yml", Root: "/H/.claude/plugins/kit"}
	saved := foldsCase
	t.Cleanup(func() { foldsCase = saved })
	for _, fold := range []bool{true, false} {
		foldsCase = fold
		for name, got := range map[string]bool{
			"~/.ZSHRC":                       IsRCFile(cfg, "/H", "~/.ZSHRC"),
			"/h/.zshrc":                      IsRCFile(cfg, "/H", "/h/.zshrc"),
			"~/.zſhrc":                       IsRCFile(cfg, "/H", "~/.zſhrc"),
			"~/.zſhrc.zwc":                   IsRCFile(cfg, "/H", "~/.zſhrc.zwc"),
			"~/.conﬁg/ﬁsh/conf.d/a.fish":     IsRCFile(cfg, "/H", "~/.conﬁg/ﬁsh/conf.d/a.fish"),
			"Gemﬁle.locK":                    IsGuardedLockfile(cfg, "/p/Gemﬁle.locK"),
			"packageſ.lock.json":             IsGuardedLockfile(cfg, "/p/packageſ.lock.json"),
			"~/.claude/ſettings.json":        KitSwitch(paths, "/p", "/H/.claude/ſettings.json") != "",
			"GEMFILE.LOCK":                   IsGuardedLockfile(cfg, "/p/GEMFILE.LOCK"),
			"Packages.Api.Lock.json":         IsGuardedLockfile(cfg, "/p/Packages.Api.Lock.json"),
			"~/.claude/Settings.json":        KitSwitch(paths, "/p", "/H/.claude/Settings.json") != "",
			"a project's .Claude/settings":   KitSwitch(paths, "/p", "/p/.Claude/settings.local.json") != "",
			"~/.claude/CLAUDE-KIT.local.yml": KitSwitch(paths, "/p", "/H/.claude/CLAUDE-KIT.local.yml") != "",
			"~/.claude/plugins/KIT/kit.yml":  KitSwitch(paths, "/p", "/H/.claude/plugins/KIT/kit.yml") != "",
		} {
			if got != fold {
				t.Errorf("foldsCase %v: %s is protected: %v", fold, name, got)
			}
		}
		if files, _ := Listed(cfg, "/h", "/h/.conﬁg/ﬁsh"); slices.Contains(files, "config.fish") != fold {
			t.Errorf("foldsCase %v: Listed under ~/.conﬁg/ﬁsh = %q", fold, files)
		}
		if what := KitSwitch(paths, "/P", "/P/.claude/scratch/x/.claude/settings.json"); what != "" {
			t.Errorf("foldsCase %v: a scratch settings.json is %s", fold, what)
		}
	}
}

// A credential's bare name folds on every system, a glob for it too.
func TestIsSensitiveReadsEachSpellingOfABareName(t *testing.T) {
	t.Parallel()
	cfg := &config.Config{SensitivePaths: []string{"id_rsa", ".pgpass", "*.pfx", "*.key", "!*.pub"}}
	for name, want := range map[string]bool{
		"id_rſa": true, "ID_RſA": true, ".pgpaß": true, ".pgpaẞ": true, "prod.Key": true, "notes.ﬀx": false, "id_rßa": false, "straße.txt": false, "conﬁg.ts": false, "id_rſa.pub": false,
	} {
		if got := IsSensitive(cfg, "/h", "/p/"+name); got != want {
			t.Errorf("IsSensitive(%q) = %v, want %v", name, got, want)
		}
		if got := SearchesSensitive(cfg, "/h", "", name, false); got != want {
			t.Errorf("SearchesSensitive(%q) = %v, want %v", name, got, want)
		}
	}
}

// Each character the disk reads as plain ones, or drops, folds to the same.
// On APFS no unassigned or private one does, and trying those takes 10 s.
func TestFoldCaseKnowsEachCharacterTheDiskFolds(t *testing.T) {
	t.Parallel()
	if runtime.GOOS != "darwin" {
		t.Skip("only macOS folds names") // kit: allow foldsCase is false elsewhere
	}
	dir := t.TempDir()
	const plain = "abcdefghijklmnopqrstuvwxyz0123456789._-"
	names := []string{"q"}
	for _, first := range plain {
		names = append(names, "q"+string(first))
		for _, second := range plain {
			names = append(names, "q"+string(first)+string(second))
		}
	}
	const inPairs = "filst" // the letters a character that folds to two folds to
	for _, first := range inPairs {
		for _, second := range inPairs {
			for _, third := range inPairs {
				names = append(names, "q"+string(first)+string(second)+string(third))
			}
		}
	}
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Lstat(filepath.Join(dir, "Q")); err != nil {
		t.Skip("the temp folder's disk doesn't fold case") // kit: allow it opens no name but the file's own
	}
	opened := 0
	for char := rune(unicode.MaxASCII + 1); char <= unicode.MaxRune; char++ {
		if !unicode.IsGraphic(char) && !unicode.In(char, unicode.Cc, unicode.Cf, unicode.Z) {
			continue
		}
		spelled := "q" + string(char)
		name, err := os.ReadFile(filepath.Join(dir, spelled))
		if err != nil {
			continue
		}
		opened++
		if got := FoldCase(spelled); got != string(name) {
			t.Errorf("the disk opens %q (%U) as %q, FoldCase gives %q", spelled, char, name, got)
		}
	}
	if opened == 0 {
		t.Error("the disk opened no plain file by another character, so nothing was compared")
	}
}

// rg itself skips a credential file of any case under the exclusion.
func TestSensitiveExclusionSkipsAnyCase(t *testing.T) {
	t.Parallel()
	rg, err := exec.LookPath("rg")
	if err != nil {
		t.Skip("rg isn't on PATH") // kit: allow the exclusion is only ever passed to rg
	}
	dir := t.TempDir()
	for _, name := range []string{"prod.PEM", "a.Key", ".ENV", ".env.Local", "ID_RSA", "ok.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("foo\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cfg := &config.Config{SensitivePaths: []string{".env", ".env.*", "*.pem", "*.key", "id_rsa", "~/.ssh/"}}
	out, err := exec.Command(rg, "-l", "--hidden", "-g", SensitiveExclusion(cfg), "foo", dir).Output()
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for line := range strings.FieldsSeq(string(out)) {
		got = append(got, filepath.Base(line))
	}
	if !slices.Equal(got, []string{"ok.txt"}) {
		t.Errorf("rg -g %s found %q, want only ok.txt", SensitiveExclusion(cfg), got)
	}
}

// A startup file is known outside home, by a link on the way to it, by the
// variable that names its folder, and as the .zwc zsh runs in its place.
func TestIsRCFileKnowsAMovedFile(t *testing.T) {
	t.Parallel()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "real"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("real", filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{RCFiles: []string{"~/.zshrc", dir + "/link/.zshrc", dir + "/xdg/fish/conf.d/", "$ZDOTDIR/.zshrc", "$XDG_CONFIG_HOME/fish/conf.d/", "$BASH_ENV"}}
	for want, paths := range map[bool][]string{
		true: {
			dir + "/link/.zshrc", dir + "/real/.zshrc", dir + "/real/../link/.zshrc", dir + "/link/.zshrc.zwc", dir + "/xdg/fish/conf.d/a.fish",
			"~/.zshrc.zwc", "$HOME/.zshrc.zwc", "$ZDOTDIR/.zshrc", "${ZDOTDIR}/.zshrc", "$ZDOTDIR/.zshrc.zwc", "$XDG_CONFIG_HOME/fish/conf.d/a.fish", "$BASH_ENV", "${BASH_ENV}",
		},
		false: {
			dir + "/.zshrc", dir + "/link/.zshrc.bak", dir + "/link/other.zwc", dir + "/xdg/fish/conf.d.old/a.fish", "/h" + dir + "/link/.zshrc",
			"$ZDOTDIR/aliases.zsh", "$ZDOTDIRS/.zshrc", "$BASH_ENV.bak", "ZDOTDIR/.zshrc", ".zwc", "",
		},
	} {
		for _, path := range paths {
			if got := IsRCFile(cfg, "/h", path); got != want {
				t.Errorf("IsRCFile(%q) = %v, want %v", path, got, want)
			}
		}
	}
}

// Listed has a moved startup file below a folder, and a .zwc that's there.
func TestListedHasAMovedStartupFile(t *testing.T) {
	t.Parallel()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".zshrc.zwc"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{RCFiles: []string{"~/.zshrc", dir + "/.zshrc", dir + "/.zlogin", "$ZDOTDIR/.zshrc"}}
	got, whole := Listed(cfg, "/h", dir)
	slices.Sort(got)
	if want := []string{".zlogin", ".zshrc", ".zshrc.zwc"}; !whole || !slices.Equal(slices.Compact(got), want) {
		t.Errorf("Listed = %q, whole %v, want %q", got, whole, want)
	}
}

func TestIsRCFileAndLockfile(t *testing.T) {
	t.Parallel()
	cfg := &config.Config{
		RCFiles:       []string{"~/.zshrc", ".bashrc"},
		LockfileGlobs: []string{"pnpm-lock.yaml", "Gemfile.lock"},
	}
	if !IsRCFile(cfg, "/h", "/h/.zshrc") || !IsRCFile(cfg, "/h", "~/.bashrc") || IsRCFile(cfg, "/h", "/p/.zshrc") {
		t.Error("IsRCFile")
	}
	if !IsGuardedLockfile(cfg, "/p/pnpm-lock.yaml") || !IsGuardedLockfile(cfg, "Gemfile.lock") || IsGuardedLockfile(cfg, "/p/requirements.txt") {
		t.Error("IsGuardedLockfile")
	}
}
