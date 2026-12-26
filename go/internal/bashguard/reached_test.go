package bashguard

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/hook"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// A find or fd that writes each file it finds asks when a startup file, a
// lockfile, or a file in .git is one it may find.
func TestSearchesThatWriteAProtectedFileAsk(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	repo := gitRepo(t, filepath.Join(k.home, "repo"), "main")
	for _, file := range []string{"go.sum", "a.go", "src/b.ts", "mods/pnpm-lock.yaml", "mods/package.json", "node_modules/x/yarn.lock", "../.zshrc", "../plain/c.txt"} {
		testutil.Write(t, filepath.Join(repo, file), "a\n")
	}
	testutil.Mkdir(t, filepath.Join(repo, "holder"))
	for _, link := range []string{"linked", "holder/in"} {
		if err := os.Symlink(filepath.Join(repo, "mods"), filepath.Join(repo, link)); err != nil {
			t.Fatal(err)
		}
	}
	for want, cmds := range map[string][]string{
		"block": {
			// It names the file, so the guard knows it's reached.
			`find . -name config -exec sed -i s/a/b/ {} +`,
		},
		"ask": {
			`find . -name go.sum -exec sed -i s/a/b/ {} +`,
			`find . -type f -exec sed -i s/a/b/ {} +`,
			`find . -exec sed -i s/a/b/ {} \;`,
			`find . -exec perl -pi -e s/a/b/ {} +`,
			`find . -execdir sed -i s/a/b/ {} \;`,
			`find . -ok sed -i s/a/b/ {} \;`,
			`find . -exec sh -c 'sed -i s/a/b/ "$1"' _ {} \;`,
			`find . -exec sh -c 'echo x > {}' \;`,
			`find . -exec tee {} \;`,
			`find . -name '*.sum' -exec sed -i s/a/b/ {} +`,
			`find . -name '*.yaml' -exec sed -i s/a/b/ {} +`,
			`find mods -type f -exec sed -i s/a/b/ {} +`,
			`find .git -type f -exec sed -i s/a/b/ {} +`,
			`find . -type f -not -path './.git/*' -exec sed -i s/a/b/ {} +`,
			`cd .. && find . -maxdepth 1 -type f -exec sed -i s/a/b/ {} +`,
			`fd -x sed -i s/a/b/`,
			`fd . -x sed -i s/a/b/ {}`,
			`fd -X sed -i s/a/b/`,
			`fd go.sum -x cp a.go {}`,
			`fd -H go.sum -x cp a.go {}`,
			`fd -e yaml -x sed -i s/a/b/`,
			`fd -g '*.sum' -x sed -i s/a/b/`,
			`fd -H config .git -x sed -i s/a/b/`,
			`fd -u config -x sed -i s/a/b/`,
			`fd . mods -x sh -c 'sed -i s/a/b/ {}'`,
			`fd lock -x sh -c 'echo > "$1"' _`,
			`fd -H . ~ -d 1 -x sed -i s/a/b/`,
			`fd "$P" -x sed -i s/a/b/`,
			`fd sum -x cp a.go {.}.sum`,
			// fd reads an option after its pattern, and after its command's ;.
			`fd config .git -H -x sed -i s/a/b/`,
			`fd config . -H -x sed -i s/a/b/`,
			`fd config . -u -x sed -i s/a/b/`,
			`fd '*.sum' -g -x sed -i s/a/b/`,
			`fd go.sum . -F -x sed -i s/a/b/`,
			`fd -g 'go.{sum,mod}' -x sed -i s/a/b/`,
			`fd config -x sed -i s/a/b/ {} \; -H`,
			`fd -x sed -i s/a/b/ {} \; . mods`,
			// What it writes stands beside the file it finds.
			`fd -H HEAD -x cp a.go {//}/config`,
			`fd -H HEAD -x sh -c 'echo x > {//}/config'`,
			`fd package mods -x cp a.go {//}/pnpm-lock.yaml`,
			// A link leads to it.
			`fd . linked -x sed -i s/a/b/`,
			`find linked/ -type f -exec sed -i s/a/b/ {} +`,
			`find -L holder -type f -exec sed -i s/a/b/ {} +`,
			`find holder -follow -type f -exec sed -i s/a/b/ {} +`,
			`fd -L . holder -x sed -i s/a/b/`,
			`fd . holder --follow -x sed -i s/a/b/`,
			`fd pnpm . -x cp {} mods/`,
			`fd . "$P" -x sed -i s/a/b/`,
			`find "$P" -type f -exec sed -i s/a/b/ {} +`,
			`fd . $(cat dir) -x sed -i s/a/b/`,
			`P=mods; fd . "$P" -x sed -i s/a/b/`,
			`fd -C mods -x sed -i s/a/b/`,
			`fd --search-path mods -x sed -i s/a/b/`,
			`fd . src mods -x sed -i s/a/b/`,
			`cd .. && fd -H . plain -x cp {} .zshrc.d/ && fd -H zshrc . -d 1 -x sed -i s/a/b/`,
		},
		"pass": {
			// Nothing here writes what it finds.
			`find . -type f -exec wc -l {} +`,
			`find . -exec cat {} \;`,
			`find . -exec grep -l a {} +`,
			`fd -x wc -l`,
			`fd -t f -x shasum {}`,
			`fd . -x cp --parents {} "$(kit scratch-dir)/x/"`,
			`find . -type f -exec cp {} /tmp/x/ \;`,
			// Nor does anything here find a protected file.
			`find . -name '*.go' -exec sed -i s/a/b/ {} +`,
			`find src -type f -exec sed -i s/a/b/ {} +`,
			`find . -type f -name '*.ts' -not -path './node_modules/*' -exec sed -i s/a/b/ {} +`,
			`find . -path ./.git -prune -o -name '*.go' -exec sed -i s/a/b/ {} +`,
			`find ../plain -type f -exec sed -i s/a/b/ {} +`,
			`fd -e ts . src -x sed -i s/a/b/`,
			`fd -e go -x sed -i s/a/b/`,
			`fd -e go -e ts -x sed -i s/a/b/`,
			`fd --extension=go -x sed -i s/a/b/`,
			`fd '\.go$' -x sed -i s/a/b/`,
			`fd -g '*.go' -x sed -i s/a/b/`,
			`fd . src -x sed -i s/a/b/`,
			`fd . -E '*.sum' -E 'pnpm-lock.yaml' -x sed -i s/a/b/`,
			`fd -t d -x touch {}/x`,
			`fd config -x sed -i s/a/b/`,
			`fd go.sum . -x cp {} mods/`,
			`fd '*.go' . -g -x sed -i s/a/b/`,
			`fd . src -e ts -x sed -i s/a/b/`,
			`fd -x sed -i s/a/b/ {} \; . src`,
			`fd . holder -x sed -i s/a/b/`,
			`fd b.ts src -x cp {} {//}/c.ts`,
			`fd . -E mods -E go.sum -x sed -i s/a/b/`,
			`S=$(mktemp -d); fd . "$S" -x sed -i s/a/b/`,
			`S=$(mktemp -d); find "$S" -type f -exec sed -i s/a/b/ {} +`,
			`S=src; fd . "$S" -x sed -i s/a/b/`,
			`fd . "$P" -x wc -l`,
		},
	} {
		for _, cmd := range cmds {
			t.Run(cmd, func(t *testing.T) {
				t.Parallel()
				if got := k.hook("", repo, cmd).verdict(); got != want {
					t.Errorf("got %s, want %s", got, want)
				}
			})
		}
	}
}

// Past the files the guard looks through, a search that may find a protected
// one asks, and one that can't stays silent.
func TestSearchOfAHugeFolderAsks(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	repo := gitRepo(t, filepath.Join(k.home, "repo"), "main")
	testutil.Mkdir(t, filepath.Join(repo, "big"))
	for i := range maxReached + 1 {
		testutil.Write(t, filepath.Join(repo, "big", strconv.Itoa(i)), "")
	}
	for cmd, want := range map[string]string{
		`find big -type f -exec sed -i s/a/b/ {} +`: "ask",
		// Any folder in there may hold what a path pattern spells.
		`find ~ -path '*/mods/pnpm-l*' -exec cp a {} \;`: "ask",
		`fd . big -x sed -i s/a/b/`:                      "ask",
		`find big -name '*.go' -exec sed -i s/a/b/ {} +`: "pass",
		`fd -e go . big -x sed -i s/a/b/`:                "pass",
		`find big -type f -exec wc -l {} +`:              "pass",
	} {
		if got := k.hook("", repo, cmd).verdict(); got != want {
			t.Errorf("got %s, want %s: %s", got, want, cmd)
		}
	}
}

// A folder the guard hasn't read may hold any path that a find's tests let
// through, so a pattern of the whole path counts as well as a name.
func TestSearchMayFindAFileInAFolderNotRead(t *testing.T) {
	t.Parallel()
	for name, wants := range map[string]map[bool][]string{
		"pnpm-lock.yaml": {
			true: {
				`find big -exec cp a {} \;`,
				`find big -path '*/mods/pnpm-l*' -exec cp a {} \;`,
				`find big/ -path '*/mods/pnpm-l*' -exec cp a {} \;`,
				`find big -wholename '*/mods/pnpm-lock.yaml' -exec cp a {} \;`,
				`find big -ipath '*/MODS/PNPM-L*' -exec cp a {} \;`,
				`find big -path 'big/mods/*' -exec cp a {} \;`,
				`find big -path 'big/?ods/pnpm-loc[jk]*' -exec cp a {} \;`,
				`find big -path "$P" -exec cp a {} \;`,
				`find big -regex '.*/mods/pnpm-l.*' -exec cp a {} \;`,
				`find big -regex 'big/mods/pnpm.lock.*' -exec cp a {} \;`,
				`find big -regex 'big/mods/\(pnpm\|x\)-lock.*' -exec cp a {} \;`,
				`find big -depth 7 -exec cp a {} \;`,
				`find big ! -path '*/src/*' -exec cp a {} \;`,
				`find big \( -path '*/a/*' -o -path '*/mods/pnpm-l*' \) -exec cp a {} \;`,
				`find big -path '*/skip' -prune -o -path '*/mods/pnpm-l*' -exec cp a {} \;`,
			},
			false: {
				`find big -path '*/mods/*.go' -exec cp a {} \;`,
				`find big -path '*/mods/pnpm-l*.txt' -exec cp a {} \;`,
				`find big -path './mods/pnpm-l*' -exec cp a {} \;`,
				`find big -path '*/mods/*' -name '*.go' -exec cp a {} \;`,
				`find big -regex '.*/mods/.*.go' -exec cp a {} \;`,
				`find big ! -path '*/pnpm-lock.yaml' -exec cp a {} \;`,
				`find big -maxdepth 1 -path '*/mods/pnpm-l*' -exec cp a {} \;`,
			},
		},
		"packages.*.lock.json": {
			true:  {`find big -name 'packages.a*.json' -exec cp a {} \;`, `find big -path '*/x/packages.a.lock.json' -exec cp a {} \;`},
			false: {`find big -name 'packages.a*.txt' -exec cp a {} \;`},
		},
	} {
		for want, cmds := range wants {
			for _, cmd := range cmds {
				st := newWriteWalk(cmd, "/home/x", "/home/x", "").st
				st.h = &hook.Hook{}
				c := &command{st: st, name: "find", args: st.segs[0].Calls[0].Words[1:]}
				s, ok := c.finderOf(runsOf(c.name, c.args)[0])
				if got := ok && s.mayFind(s.roots[0], name); got != want {
					t.Errorf("may find %s: got %v, want %v: %s", name, got, want, cmd)
				}
			}
		}
	}
}
