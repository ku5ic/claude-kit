package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// layouts builds, under a temp dir, each folder shape git treats apart, and
// returns the folder to ask about, by name. plain names the ones walkTop
// must answer by itself.
func layouts(t *testing.T) (dirs map[string]string, plain []string) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	at := func(parts ...string) string { return filepath.Join(append([]string{root}, parts...)...) }
	mkdir := func(path string) string {
		if err := os.MkdirAll(path, 0o755); err != nil {
			t.Fatal(err)
		}
		return path
	}
	run := func(dir string, args ...string) {
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "protocol.file.allow=always"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	repo := func(name string) string {
		dir := mkdir(at(name))
		run(dir, "init", "-q")
		mkdir(filepath.Join(dir, "sub", "deep"))
		return dir
	}
	write := func(path, body string) {
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	link := func(target, path string) string {
		if err := os.Symlink(target, path); err != nil {
			t.Fatal(err)
		}
		return path
	}

	main := repo("Main")
	run(main, "commit", "-q", "--allow-empty", "-m", "x")
	run(main, "worktree", "add", "-q", at("linked"))
	run(main, "submodule", "add", "-q", main, "module")
	detached := repo("detached")
	run(detached, "commit", "-q", "--allow-empty", "-m", "x")
	run(detached, "checkout", "-q", "--detach")
	moved := repo("moved")
	run(moved, "config", "core.worktree", at("Main"))
	bare := repo("bare-setting")
	run(bare, "config", "core.bare", "true")
	run(at(), "init", "-q", "--bare", "bare.git")
	broken := mkdir(filepath.Join(main, "sub", "broken"))
	mkdir(filepath.Join(broken, ".git"))
	noHead := repo("no-head")
	if err := os.Remove(filepath.Join(noHead, ".git", "HEAD")); err != nil {
		t.Fatal(err)
	}
	future := repo("future")
	run(future, "config", "core.repositoryFormatVersion", "9")
	extended := repo("extended")
	run(extended, "config", "core.repositoryFormatVersion", "1")
	run(extended, "config", "extensions.nosuchthing", "1")
	linkedGit := mkdir(at("linked-git"))
	link(filepath.Join(main, ".git"), filepath.Join(linkedGit, ".git"))
	head := repo("holds-head")
	write(filepath.Join(head, "sub", "HEAD"), "x")
	noConfig := repo("no-config")
	if err := os.Remove(filepath.Join(noConfig, ".git", "config")); err != nil {
		t.Fatal(err)
	}
	nested := mkdir(filepath.Join(main, "sub", "nested"))
	run(nested, "init", "-q")

	return map[string]string{
		"a repo's root": main, "a folder below": filepath.Join(main, "sub", "deep"),
		"a repo in a repo": nested, "a detached HEAD": detached, "no config file": noConfig,
		"through a link": link(filepath.Join(main, "sub"), at("in")), "outside a repo": mkdir(at("outside")),
		"a linked worktree": at("linked"), "a submodule": filepath.Join(main, "module"),
		"core.worktree elsewhere": moved, "core.bare": bare, "a bare repo": at("bare.git"), "below a bare repo": at("bare.git", "refs"),
		"inside .git": filepath.Join(main, ".git"), "below .git": filepath.Join(main, ".git", "refs", "heads"),
		"a .git that's no repo": broken, "a .git with no HEAD": noHead, "a format git refuses": future, "an extension git refuses": extended,
		"a .git that's a link": linkedGit, "a folder holding HEAD": filepath.Join(head, "sub"),
		"another letter case": at("main", "SUB"), "no such folder": at("gone"), "a file": filepath.Join(main, ".git", "HEAD"),
	}, []string{"a repo's root", "a folder below", "a repo in a repo", "a detached HEAD", "no config file", "through a link", "outside a repo"}
}

// Whenever walkTop is sure, it says what git says.
func TestWalkTopAgreesWithGit(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	dirs, plain := layouts(t)
	agree := func(name, dir string) (sure bool) {
		t.Helper()
		out, err := exec.Command("git", "-C", dir, "rev-parse", "--show-toplevel").Output()
		want := ""
		if err == nil {
			want = strings.TrimSuffix(string(out), "\n")
		}
		got, sure := walkTop(dir)
		if sure && got != want {
			t.Errorf("%s: %q, git says %q", name, got, want)
		}
		return sure
	}
	sure := map[string]bool{}
	for name, dir := range dirs {
		sure[name] = agree(name, dir)
	}
	for _, name := range plain {
		if !sure[name] {
			t.Errorf("%s: asks git", name)
		}
	}
	main := dirs["a repo's root"]
	for name, value := range map[string]string{
		"GIT_DIR": filepath.Join(dirs["a detached HEAD"], ".git"), "GIT_WORK_TREE": dirs["outside a repo"],
		"GIT_CEILING_DIRECTORIES": main,
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv(name, value)
			if agree(name, dirs["a folder below"]) {
				t.Errorf("sure with %s set", name)
			}
		})
	}
}

func TestGitDirIsWhereGitFindsIt(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	dirs, _ := layouts(t)
	for name, dir := range dirs {
		out, wantErr := exec.Command("git", "-C", dir, "rev-parse", "--absolute-git-dir").Output()
		got, err := GitDir(dir)
		if want := strings.TrimSpace(string(out)); got != want || (err == nil) != (wantErr == nil) {
			t.Errorf("%s: %q, %v; git says %q, %v", name, got, err, want, wantErr)
		}
	}
}

func TestToplevelStartsNoGitInAPlainRepo(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	dirs, _ := layouts(t)
	t.Setenv("PATH", t.TempDir())
	if got := Toplevel(dirs["a folder below"]); got != dirs["a repo's root"] {
		t.Errorf("Toplevel = %q, want %q", got, dirs["a repo's root"])
	}
}
