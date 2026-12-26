package bashguard

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// A startup file is protected where a variable moved it, by each command and
// spelling its default place is. OUT is a folder outside home.
func TestAMovedStartupFileIsKnownToEachRule(t *testing.T) {
	t.Parallel()
	out := testutil.Physical(t, t.TempDir())
	for _, file := range []string{"zsh/.zshrc", "zsh/.zshrc.zwc", "zsh/aliases.zsh", "xdg/fish/conf.d/a.fish", "env.sh"} {
		testutil.Put(t, out, file, "a\n")
	}
	moved, still := newSandbox(t), newSandbox(t)
	moved.startup = map[string]string{"ZDOTDIR": out + "/zsh", "XDG_CONFIG_HOME": out + "/xdg", "BASH_ENV": out + "/env.sh"}
	for _, c := range []struct{ want, cmd string }{
		{"block", `cp a OUT/zsh/.zshrc`},
		{"block", `mv a OUT/zsh/.zshenv`},
		{"block", `install a OUT/zsh/.zlogin`},
		{"block", `echo x > OUT/zsh/.zshrc`},
		{"block", `echo x >>OUT/zsh/.zshrc.zwc`},
		{"block", `echo x > "OUT/zsh/.zshrc"`},
		{"block", `echo x > OUT/zsh/../zsh/.zshrc`},
		{"block", `echo x | tee -a OUT/zsh/.zshrc`},
		{"block", `sed -i s/a/b/ OUT/zsh/.zshrc`},
		{"block", `bash -c 'echo x > OUT/zsh/.zshrc'`},
		{"block", `echo x > OUT/xdg/fish/conf.d/new.fish`},
		{"block", `echo x > OUT/env.sh`},
		{"block", `cp a "$ZDOTDIR/.zshrc"`},
		{"block", `cp a ${ZDOTDIR}/.zshrc.zwc`},
		{"block", `echo x > $ZDOTDIR/.zshrc`},
		{"block", `echo x >> "${ZDOTDIR}/.zshrc"`},
		{"block", `echo x >> "$BASH_ENV"`},
		{"block", `sed -i s/a/b/ "$XDG_CONFIG_HOME/fish/config.fish"`},
		{"block", `find OUT/zsh -name .zshrc -exec cp a {} \;`},
		{"block", `find OUT/zsh -type f -exec sed -i s/a/b/ {} +`},
		{"block", `find OUT/zsh -name '*.zwc' -exec sed -i s/a/b/ {} +`},
		{"ask", `fd -H zshrc OUT/zsh -x sed -i s/a/b/`},
		{"pass", `cp OUT/zsh/.zshrc a`},
		{"pass", `cat OUT/zsh/.zshrc "$ZDOTDIR/.zshrc"`},
		{"pass", `echo x > OUT/zsh/aliases.zsh`},
		{"pass", `echo x > "$ZDOTDIR/aliases.zsh"`},
		{"pass", `echo x > OUT/zsh/.zshrc.bak`},
		{"pass", `ln -sf ~/.dotfiles/.zshrc OUT/zsh/.zshrc`},
		{"pass", `find OUT/zsh -name '*.zsh' -exec sed -i s/a/b/ {} +`},
		{"pass", `echo x > OUT/xdg/fish/functions/a.fish`},
		{"pass", `ls > /dev/null`},
	} {
		cmd := strings.ReplaceAll(c.cmd, "OUT", out)
		t.Run(c.cmd, func(t *testing.T) {
			t.Parallel()
			if got := moved.hook("", moved.home, cmd).verdict(); got != c.want {
				t.Errorf("got %s, want %s", got, c.want)
			}
		})
		if strings.Contains(c.cmd, "OUT/zsh/.zshrc") && c.want == "block" && !strings.HasPrefix(c.cmd, "bash") {
			t.Run("with no variable set, "+c.cmd, func(t *testing.T) {
				t.Parallel()
				if got := still.hook("", still.home, cmd).verdict(); got != "pass" {
					t.Errorf("got %s, want pass", got)
				}
			})
		}
	}
}

// The .zwc zsh runs in place of a startup file is protected as that file is.
func TestACompiledStartupFileIsProtected(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	for want, cmds := range map[string][]string{
		"block": {`cp a ~/.zshrc.zwc`, `echo x > ~/.zshenv.zwc`, `echo x > "$HOME/.zlogin.zwc"`, `mv a ` + filepath.Join(k.home, ".zprofile.zwc")},
		"pass":  {`echo x > src/a.zwc`, `cp a ~/.zfunc/b.zwc`, `cat ~/.zshrc.zwc`, `zcompile ~/.zfunc/b`, `rm -f ~/.zcompdump.zwc`},
	} {
		for _, cmd := range cmds {
			if got := k.hook("", k.home, cmd).verdict(); got != want {
				t.Errorf("%s: got %s, want %s", cmd, got, want)
			}
		}
	}
}
