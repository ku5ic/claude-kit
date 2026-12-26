package config

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
)

// startupHome is a home holding zshenv as its ~/.zshenv, none when "".
func startupHome(t *testing.T, zshenv string) string {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if zshenv != "" {
		write(t, home, ".zshenv", zshenv)
	}
	return home
}

// placesAdded is what AddStartupPlaces adds to entries.
func placesAdded(home string, vars map[string]string, entries ...string) []string {
	c := &Config{RCFiles: slices.Clone(entries)}
	c.AddStartupPlaces(home, vars)
	return c.RCFiles[len(entries):]
}

func TestAVariableAddsThePlacesItMovesStartupFilesTo(t *testing.T) {
	t.Parallel()
	home := startupHome(t, "")
	outside := startupHome(t, "")
	write(t, outside, "there.sh", "")
	for _, tc := range []struct {
		name, variable, value string
		want                  []string
	}{
		{"unset", "ZDOTDIR", "", nil},
		{"relative", "ZDOTDIR", "zsh", nil},
		{"relative ENV", "ENV", "./env.sh", nil},
		{"another user's home", "ZDOTDIR", "~bob/zsh", nil},
		{"ZDOTDIR moves the zsh files alone", "ZDOTDIR", "/opt/zsh/", []string{"/opt/zsh/.zshrc", "$ZDOTDIR/.zshrc"}},
		{"a path in home is written from it", "ZDOTDIR", home + "/z", []string{"~/z/.zshrc", "$ZDOTDIR/.zshrc"}},
		{"home itself", "ZDOTDIR", home, []string{"$ZDOTDIR/.zshrc"}},
		{"$HOME is read", "ZDOTDIR", "$HOME/z", []string{"~/z/.zshrc", "$ZDOTDIR/.zshrc"}},
		{"XDG_CONFIG_HOME moves what's in ~/.config", "XDG_CONFIG_HOME", "/xdg",
			[]string{"/xdg/fish/config.fish", "$XDG_CONFIG_HOME/fish/config.fish", "/xdg/fish/conf.d/", "$XDG_CONFIG_HOME/fish/conf.d/"}},
		{"XDG_CONFIG_HOME at its default", "XDG_CONFIG_HOME", "~/.config", []string{"$XDG_CONFIG_HOME/fish/config.fish", "$XDG_CONFIG_HOME/fish/conf.d/"}},
		{"XDG_DATA_HOME moves what's in ~/.local/share", "XDG_DATA_HOME", "/data", []string{"/data/nushell/autoload/", "$XDG_DATA_HOME/nushell/autoload/"}},
		{"ENV, a file that's there", "ENV", outside + "/there.sh", []string{outside + "/there.sh", "$ENV"}},
		{"ENV, a file still to be made", "ENV", outside + "/new.sh", []string{outside + "/new.sh", "$ENV"}},
		{"ENV turned off", "ENV", os.DevNull, nil},
		{"BASH_ENV", "BASH_ENV", "${HOME}/env.sh", []string{"~/env.sh", "$BASH_ENV"}},
		{"BASH_ENV, a folder", "BASH_ENV", outside, nil},
		{"a variable that moves nothing", "KSHRC", "/x", nil},
	} {
		got := placesAdded(home, map[string]string{tc.variable: tc.value},
			"~/.zshrc", "~/.bashrc", "~/.config/fish/config.fish", "~/.config/fish/conf.d/", "~/.local/share/nushell/autoload/")
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: %s=%s adds %q, want %q", tc.name, tc.variable, tc.value, got, tc.want)
		}
	}
}

func TestZshenvMovesTheZshFiles(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, zshenv, folder string }{
		{"a plain line", "ZDOTDIR=~/z\n", "~/z"},
		{"exported and quoted", "export ZDOTDIR=\"$HOME/z\"\n", "~/z"},
		{"only the variable quoted", "export ZDOTDIR=\"${HOME}\"/z", "~/z"},
		{"declared", "typeset -gx ZDOTDIR=$HOME/z # moved\n", "~/z"},
		{"past a test", "[[ -d ~/z ]] && export ZDOTDIR=~/z;\n", "~/z"},
		{"a space, quoted", "ZDOTDIR=\"$HOME/my z\"\n", "~/my z"},
		{"a space, escaped", "ZDOTDIR=~/my\\ z\n", "~/my z"},
		{"outside home", "ZDOTDIR='/opt/z'\n", "/opt/z"},
		{"commented out", "  # export ZDOTDIR=~/z\n", ""},
		{"another variable", "export MYZDOTDIR=~/z\n", ""},
		{"computed", "ZDOTDIR=$(dirname ~/z/x)\n", ""},
		{"from another variable", "ZDOTDIR=$XDG_CONFIG_HOME/z\n", ""},
		{"a name that starts as HOME", "ZDOTDIR=$HOMEBREW/z\n", ""},
		{"past the cap", strings.Repeat("#\n", maxZshenv/2) + "ZDOTDIR=~/z\n", ""},
		{"not there", "", ""},
	} {
		var want []string
		if tc.folder != "" {
			want = []string{tc.folder + "/.zshrc", "$ZDOTDIR/.zshrc"}
		}
		if got := placesAdded(startupHome(t, tc.zshenv), nil, "~/.zshrc"); !slices.Equal(got, want) {
			t.Errorf("%s: adds %q, want %q", tc.name, got, want)
		}
	}
	both := placesAdded(startupHome(t, "if x; then ZDOTDIR=~/a; else ZDOTDIR=~/b; fi\n"), map[string]string{"ZDOTDIR": "/c"}, "~/.zshrc")
	if want := []string{"/c/.zshrc", "$ZDOTDIR/.zshrc", "~/a/.zshrc", "~/b/.zshrc"}; !slices.Equal(both, want) {
		t.Errorf("each value counts: adds %q, want %q", both, want)
	}
}

// A ~/.zshenv that can't be read moves nothing, and a pipe there never hangs.
func TestAnUnreadableZshenvMovesNothing(t *testing.T) {
	t.Parallel()
	for name, put := range map[string]func(path string) error{
		"a folder": func(path string) error { return os.Mkdir(path, 0o755) },
		"a pipe":   func(path string) error { return syscall.Mkfifo(path, 0o600) },
		"no read permission": func(path string) error {
			return os.WriteFile(path, []byte("ZDOTDIR=~/z\n"), 0)
		},
	} {
		if name == "no read permission" && os.Getuid() == 0 {
			continue // root reads any file
		}
		home := startupHome(t, "")
		if err := put(filepath.Join(home, ".zshenv")); err != nil {
			t.Fatal(err)
		}
		if got := placesAdded(home, nil, "~/.zshrc"); len(got) > 0 {
			t.Errorf("%s: adds %q", name, got)
		}
	}
}

// The cached config holds no moved place, so an edit of ~/.zshenv counts at
// the next call.
func TestTheConfigCacheHoldsNoMovedPlace(t *testing.T) {
	t.Parallel()
	p := kitDir(t, "", map[string]string{"guards.yml": "rc_files: [\"~/.zshrc\"]\n"})
	p.ClaudeDir = t.TempDir()
	for range 2 {
		cfg, _, err := Load(p)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(cfg.RCFiles, []string{"~/.zshrc"}) {
			t.Fatalf("loaded %q", cfg.RCFiles)
		}
		cfg.AddStartupPlaces(startupHome(t, ""), map[string]string{"ZDOTDIR": "/z"})
	}
	if _, err := os.Stat(p.ConfigCache()); err != nil {
		t.Errorf("nothing was cached: %v", err)
	}
}

func TestStartupVarsReadsEachVariable(t *testing.T) {
	t.Parallel()
	got := StartupVars(strings.ToLower)
	for _, name := range []string{"ZDOTDIR", "XDG_CONFIG_HOME", "XDG_DATA_HOME", "ENV", "BASH_ENV"} {
		if got[name] != strings.ToLower(name) {
			t.Errorf("%s = %q", name, got[name])
		}
	}
}
