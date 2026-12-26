package main

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// startupVars are cleared, then set, by each case: the developer's own would
// protect more places.
var startupVars = []string{"ZDOTDIR", "XDG_CONFIG_HOME", "XDG_DATA_HOME", "ENV", "BASH_ENV"}

// kit explain, the Bash hook, and the edit hook all protect a startup file where
// the environment or ~/.zshenv puts it. It sets env, so no t.Parallel.
func TestAMovedStartupFileIsProtected(t *testing.T) {
	outside := tmp(t)
	for _, tc := range []struct {
		name, variable, value, zshenv string
		blocked, passes               []string // from home, unless absolute
	}{
		{name: "nothing is moved", blocked: []string{".zshrc", ".zshrc.zwc"},
			passes: []string{".config/zsh/.zshrc", outside + "/.zshrc", outside + "/fish/config.fish", outside + "/env.sh"}},
		{name: "ZDOTDIR in home", variable: "ZDOTDIR", value: "HOME/.config/zsh",
			blocked: []string{".config/zsh/.zshrc", ".config/zsh/.zshrc.zwc", ".config/zsh/.zlogout", ".zshrc", ".zshenv"},
			passes:  []string{".config/zsh/aliases.zsh", ".config/zsh/.bashrc", "zsh/.zshrc"}},
		{name: "ZDOTDIR outside home", variable: "ZDOTDIR", value: outside,
			blocked: []string{outside + "/.zshrc", outside + "/.zshenv.zwc"}, passes: []string{outside + "/notes.txt"}},
		{name: "ZDOTDIR in ~/.zshenv", zshenv: "export ZDOTDIR=\"$HOME/.config/zsh\"\n",
			blocked: []string{".config/zsh/.zshrc"}, passes: []string{".config/.zshrc"}},
		{name: "XDG_CONFIG_HOME", variable: "XDG_CONFIG_HOME", value: outside,
			blocked: []string{outside + "/fish/config.fish", outside + "/fish/conf.d/new.fish", ".config/fish/config.fish"},
			passes:  []string{outside + "/fish/functions/a.fish", outside + "/.zshrc"}},
		{name: "XDG_DATA_HOME", variable: "XDG_DATA_HOME", value: outside,
			blocked: []string{outside + "/fish/vendor_conf.d/new.fish"}, passes: []string{outside + "/fish/config.fish"}},
		{name: "ENV, not there yet", variable: "ENV", value: outside + "/env.sh", blocked: []string{outside + "/env.sh"}, passes: []string{outside + "/other.sh"}},
		{name: "BASH_ENV", variable: "BASH_ENV", value: outside + "/env.sh", blocked: []string{outside + "/env.sh"}, passes: []string{outside + "/other.sh"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home, _ := sandbox(t)
			for _, name := range startupVars {
				t.Setenv(name, "")
			}
			if tc.variable != "" {
				t.Setenv(tc.variable, strings.Replace(tc.value, "HOME", home, 1))
			}
			testutil.Mkdir(t, home)
			if tc.zshenv != "" {
				testutil.Put(t, home, ".zshenv", tc.zshenv)
			}
			for _, file := range slices.Concat(tc.blocked, tc.passes) {
				if !filepath.IsAbs(file) {
					file = filepath.Join(home, file)
				}
				want := slices.ContainsFunc(tc.blocked, func(b string) bool { return b == file || filepath.Join(home, b) == file })
				for how, out := range map[string]string{
					"explain bash": explained(t, home, "bash", "cp a "+file),
					"explain edit": explained(t, home, "edit", file, "Edit"),
					"bash hook":    hooked(t, home, "bash-dispatch", "Bash", map[string]any{"command": "cp a " + file}),
					"edit hook":    hooked(t, home, "guard-dispatch", "Edit", map[string]any{"file_path": file, "old_string": "a", "new_string": "b"}),
				} {
					if got := strings.Contains(out, "rc-redirect") || strings.Contains(out, "rc-edit"); got != want {
						t.Errorf("%s of %s: blocked %v, want %v:\n%s", how, file, got, want, out)
					}
				}
			}
		})
	}
}

// explained is what `kit explain args` prints, from dir.
func explained(t *testing.T, dir string, args ...string) string {
	t.Helper()
	code, stdout, stderr := runFrom(t, dir, append([]string{"explain"}, args...)...)
	if code != 0 {
		t.Fatalf("explain %q: status %d, stderr:\n%s", args, code, stderr)
	}
	return stdout
}

// hooked is what `kit hook name` prints for a call of tool with input, from dir,
// in an environment read anew.
func hooked(t *testing.T, dir, name, tool string, input map[string]any) string {
	t.Helper()
	var out strings.Builder
	e, err := newEnv(&out, &out)
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(map[string]any{"hook_event_name": "PreToolUse", "session_id": "s1", "cwd": dir, "tool_name": tool, "tool_input": input})
	if err != nil {
		t.Fatal(err)
	}
	cmdHook(e, []string{name}, strings.NewReader(string(payload)))
	return out.String()
}
