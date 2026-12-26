package explain

import (
	"context"
	"math/rand/v2"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// scriptRules is what each name in a random script may stand for. A repeated
// row comes up more often. The scripts only set variables, change folder, and
// do @, %, or ^, what the test puts there: a write in the folder the script is in,
// one in the folder $D names, and one in the folder $D ends the home's name with.
var scriptRules = map[string][]string{
	"<script>": {"D=<place>; E=<place>; <list>; <use>"},
	"<list>":   {"<step>", "<step>; <step>", "<step>; <step>; <step>"},
	"<step>": {
		"<simple>", "<simple>", "<simple>", "<simple>",
		"<simple> && <simple>", "<simple> || <simple>", "<test> && <simple>",
		"(<list>)", "{ <list>; }",
		"if <test>; then <list>; else <list>; fi",
		"for i in 1 2; do <list>; done",
		"for <name> in <value> <value>; do <list>; done",
		"f() { <list>; <local>; <list>; }; f",
	},
	"<simple>": {
		"<name>=<value>", "<name>=<value>", "<name>=<value>", "<name>=<value>",
		"<name>+=<value>", "<name>+=/.", "<name>+=/..",
		"unset <name>", "export <name>", "export <name>=<value>",
		"declare <name>=<value>", "typeset +x <name>", "<test>",
	},
	"<local>": {"local <name>", "local <name>=<value>"},
	"<test>":  {"true", "false"},
	"<name>":  {"D", "D", "D", "E"},
	"<value>": {"<place>", "$D", "$E", `""`, "' '", ".git", "a"},
	"<piece>": {"/repo", "/.git", "/repo/.git", "/.."},
	"<place>": {"~", "$HOME", "{home}", "{home}/repo/.git", "{home}/repo/a", "{other}"},
	"<use>": {
		"<go>", "<go>", "<go>", "(<go>)", "for i in 1 2; do <go>; done",
		"for i in 1 2; do <go>; <step>; done", "for i in 1 2; do <go>; <name>+=<piece>; done",
		"g() { <go>; }; <step>; g", "g() { <go>; <step>; }; g; g",
		"g() { <go>; <step>; }; g; g; g; g; g", "g() { <go>; }; <name>=<value> g", "g() { <go>; }; <name>+=<piece> g",
		"sh -c '<go>'", "env -u D sh -c '<go>'", "env -i sh -c '<go>'",
		"D=<value> sh -c '<go>'", "env D=<value> sh -c '<go>'",
	},
	"<go>": {"cd $D; @", "cd $D && @", `cd "$D"; @`, "cd $D/. && @", "cd ${D}; @", "%", "%", "%", "^"},
}

var scriptRule = regexp.MustCompile(`<[a-z]+>`)

// randomScript is text with each name in it replaced by one of its rules. A
// step more than depth steps deep is a simple one.
func randomScript(r *rand.Rand, text string, depth int) string {
	return scriptRule.ReplaceAllStringFunc(text, func(name string) string {
		below := depth
		if name == "<step>" {
			if depth == 0 {
				name = "<simple>"
			}
			below--
		}
		rules := scriptRules[name]
		return randomScript(r, rules[r.IntN(len(rules))], below)
	})
}

// Wherever bash and zsh really take a random script, a write there to a
// protected file is never a pass. Each script runs with pwd in place of the
// write.
func TestTheGuardFollowsAScriptWhereTheShellGoes(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"bash", "zsh"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			shell, err := exec.LookPath(name)
			if err != nil {
				t.Skip(err) // kit: allow a CI runner may have no zsh
			}
			home, explain := protectedHome(t, false, false, shell)
			repo, other := filepath.Join(home, "repo"), filepath.Join(filepath.Dir(home), "other")
			testutil.Mkdir(t, filepath.Join(repo, "a"))
			testutil.Mkdir(t, other)
			fill := strings.NewReplacer("{home}", home, "{other}", other).Replace
			r := rand.New(rand.NewPCG(4, 4))
			scripts := make([]string, 400)
			for i := range scripts {
				scripts[i] = fill(randomScript(r, "<script>", 2))
			}
			reached := 0
			for i, folders := range foldersOf(t, shell, repo, home, scripts) {
				for folder, file := range map[string]string{home: ".zshrc", filepath.Join(repo, ".git"): "config"} {
					if !slices.Contains(folders, folder) {
						continue
					}
					reached++
					command := strings.NewReplacer("@", "cp a "+file, "%", "cp a $D/"+file, "^", `cp a "$HOME$D/`+file+`"`).Replace(scripts[i])
					t.Run(command, func(t *testing.T) {
						t.Parallel()
						if strongest(explain("bash", command)) == "pass" {
							t.Errorf("writes %s in %s, and passes", file, folder)
						}
					})
				}
			}
			if reached < 100 {
				t.Errorf("%d scripts reached a protected file, too few to compare", reached)
			}
		})
	}
}

// foldersOf is, for each script, the folders it's in at each @, and those a
// write names at each % and ^, when shell starts it in dir. One shell runs them
// all, each in a subshell of its own.
func foldersOf(t *testing.T, shell, dir, home string, scripts []string) [][]string {
	t.Helper()
	const end = "end of script"
	var all strings.Builder
	for _, script := range scripts {
		all.WriteString("(" + strings.NewReplacer("@", "pwd -P", "%", "(cd $D/ && pwd -P)", "^", `(cd "$HOME$D/" && pwd -P)`).Replace(script) + ")\necho '" + end + "'\n")
	}
	file := filepath.Join(t.TempDir(), "scripts")
	testutil.Write(t, file, all.String())
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, shell, file)
	cmd.Dir = dir
	cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + home}
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s: %v", shell, err)
	}
	folders := make([][]string, 0, len(scripts))
	for lines := range strings.SplitSeq(strings.TrimSuffix(string(out), end+"\n"), end+"\n") {
		folders = append(folders, strings.Split(lines, "\n"))
	}
	if len(folders) != len(scripts) {
		t.Fatalf("%s ran %d of %d scripts", shell, len(folders), len(scripts))
	}
	return folders
}
