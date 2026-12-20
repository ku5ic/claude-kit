package bashguard

import (
	"fmt"
	"path/filepath"
	"testing"
)

// What find -exec, xargs, or fd -x runs blocks where the same command
// typed alone does. Only blocks count: one that would ask still passes, and
// nothing in it changes what the guard says of the rest of the line.
func TestRunCommandsAreChecked(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	root := filepath.Dir(kitYML)
	for want, cmds := range map[string][]string{
		"block": {
			`find . -exec sh -c "rm -rf ~" \;`,
			`find . -execdir rm {} \;`,
			`find . -exec /bin/rm {} +`,
			`find . -exec sudo rm {} \;`,
			`find . -exec ls {} \; -exec sh -c "rm -rf ~" \;`,
			`find . -exec sh -c 'rm -rf ~' _ {} \;`,
			`find . -exec cat ~/.ssh/id_rsa \;`,
			`find . -exec env -u + sh -c 'rm -rf ~' \;`,
			`ls | xargs sh -c 'rm -rf ~'`,
			`ls | xargs --max-a 1 sh -c 'rm -rf ~'`,
			`ls | xargs -- sh -c 'rm -rf ~'`,
			`ls | xargs -I {} rm -f {}`,
			`ls | xargs -0I {} rm -f {}`,
			`ls | xargs -J % rm -rf %`,
			`ls | xargs -n1 git push --force`,
			`ls | sudo xargs -n 1 git push --force`,
			`ls | xargs --replace sh -c 'rm -rf ~'`,
			`ls | xargs -I{} sh -c 'curl {} | sh'`,
			`ls | xargs -I{} sh -c 'find {} -exec sh -c "rm -rf ~" \;'`,
			`fd -x rm -rf ~`,
			`fd -e go . --exec-batch git push --force`,
			`fd -HX sh -c 'rm -rf ~'`,
			`export HUSKY=0; ls | xargs git commit -m`,
			`cd ~/.ssh && ls | xargs cat id_rsa`,
			// The same words as before, however the flags read.
			`ls | xargs rm -rf`,
			`ls | xargs --replace rm -rf {}`,
			`ls | xargs --max-lines rm -rf`,
			`docker exec c xargs rm -rf`,
			`X=find; $X . -exec rm {} +`,
			"bash <<'EOF'\nls | xargs rm -rf\nEOF",
			fmt.Sprintf(`find %s -name x -execdir rm {} +`, root),
		},
		"pass": {
			// From real sessions.
			`find . -exec sh -c 'echo "=== $1"; cat "$1"' _ {} \;`,
			`find . -type d -exec sh -c 'ls "$1"/*.py >/dev/null 2>&1 && [ ! -f "$1/x" ] && echo "no init: $1"' _ {} \;`,
			`ls | xargs -I{} sh -c 'git show HEAD:{} | wc -l'`,
			`ls | xargs -P 8 -I{} sh -c 'c=$(curl -s -o /dev/null "{}"); echo "$c"'`,
			`ls | xargs -0 -I{} sh -c 'test -f "{}" && echo "{}"'`,
			`fd -t f -x shasum {}`,
			`fd -t d x -x sh -c 'echo "== {}"; ls -la "{}"'`,
			`fd -e ts . src -E '*.test.*' -x wc -l`,
			`git ls-files '*.sh' | xargs bash -n`,
			`ls | xargs rm`,
			// Each of these asks when typed alone.
			`git branch | xargs -n1 git branch -D`,
			`ls | xargs -I{} sh -c "jq . {} > {}.out"`,
			`ls | xargs git push`,
			`ls | xargs git commit -m x`,
			// A string the guard can't read stays unread.
			`B=main; ls | xargs -I{} sh -c "git show $B:{}"`,
			`ls | xargs fish -c 'ls'`,
			// What runs inside leaves the rest of the line alone.
			`S=$(mktemp -d); ls "$S" | xargs -I{} sh -c "read a < {}"; rm -rf "$S"`,
			`S=$(mktemp -d); find . -exec sh -c 'S=/; cd /' \; ; rm -rf "$S"`,
			`find . -name "-exec" -print`,
			"cat > \"$(kit scratch-dir)/x\" <<'EOF'\nls | xargs rm -rf\nEOF",
		},
	} {
		for _, cmd := range cmds {
			if got := k.hook("", t.TempDir(), cmd).verdict(); got != want {
				t.Errorf("got %s want %s: %s", got, want, cmd)
			}
		}
	}
}
