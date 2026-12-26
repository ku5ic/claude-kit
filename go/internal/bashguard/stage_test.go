package bashguard

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// git add asks when it would stage a credential file, named outright or
// swept in, and says which. One git ignores, or leaves alone, isn't staged.
func TestGitAddAsksBeforeStagingACredential(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	loose := gitRepo(t, filepath.Join(k.home, "loose"), "feat")
	testutil.Put(t, loose, ".env", "K=1\n")
	testutil.Put(t, loose, "sub/key.pem", "x\n")
	testutil.Put(t, loose, "src/a.go", "package a\n")
	testutil.Put(t, loose, ".gitignore", "dist\n")
	testutil.Git(t, loose, "add", ".gitignore")

	oneLoose := gitRepo(t, filepath.Join(k.home, "one-loose"), "feat")
	testutil.Put(t, oneLoose, ".env", "K=1\n")
	testutil.Put(t, oneLoose, ".gitignore", "dist\n")
	testutil.Put(t, oneLoose, "src/.gitignore", "tmp\n")
	testutil.Put(t, oneLoose, "notes.txt", "x\n")
	testutil.Git(t, oneLoose, "add", ".gitignore", "src", "notes.txt")

	ignored := gitRepo(t, filepath.Join(k.home, "ignored"), "feat")
	testutil.Put(t, ignored, ".gitignore", ".env\nkeys/\n")
	testutil.Put(t, ignored, ".env", "K=1\n")
	testutil.Put(t, ignored, "keys/a.pem", "x\n")

	tracked := gitRepo(t, filepath.Join(k.home, "tracked"), "feat")
	testutil.Put(t, tracked, ".env", "K=1\n")
	testutil.Git(t, tracked, "add", ".env")
	testutil.Put(t, tracked, ".env.example", "K=\n")

	unborn := filepath.Join(k.home, "unborn")
	testutil.Put(t, unborn, ".env", "K=1\n")
	covered := filepath.Join(k.home, "covered")
	testutil.Put(t, covered, ".env", "K=1\n")
	testutil.Put(t, covered, ".gitignore", ".env\n")

	covers := gitRepo(t, filepath.Join(k.home, "covers"), "feat")
	testutil.Put(t, covers, ".gitignore", "# secrets\n.env\n!keep\n")
	testutil.Put(t, covers, ".env", "K=1\n")
	testutil.Put(t, covers, "sub/.gitignore", "tmp\n")
	testutil.Git(t, covers, "add", ".gitignore", "sub")

	outer := gitRepo(t, filepath.Join(k.home, "outer"), "feat")
	testutil.Put(t, outer, ".gitignore", ".env\n")
	testutil.Put(t, outer, "inner/.env", "K=1\n")
	testutil.Put(t, outer, "inner/sub/a.go", "package a\n")
	inner := filepath.Join(outer, "inner")

	scratch := gitRepo(t, filepath.Join(k.home, ".claude/scratch/r"), "feat")
	testutil.Put(t, scratch, ".env", "K=1\n")

	for _, tc := range []struct{ cwd, cmd, names string }{
		{loose, `git add -A`, ".env"},
		{loose, `git add --all`, ".env"},
		{loose, `git add --al`, ".env"},
		{loose, `git add .`, ".env"},
		{loose, `git add ./`, ".env"},
		{loose, `git add -v .`, ".env"},
		{loose, `git add sub/`, "sub/key.pem"},
		{loose, `git add src sub`, "sub/key.pem"},
		{loose, `git add -- sub`, "sub/key.pem"},
		{loose, `git add .env`, ".env"},
		{loose, `git stage .env`, ".env"},
		{loose, `git stage -A`, ".env"},
		{loose, `cd sub && git add -A`, ".env"},
		{loose, `D=sub; git add "$D"`, "sub/key.pem"},
		{k.home, `git -C loose add -A`, ".env"},
		{k.home, `git -C "` + loose + `" add sub`, "sub/key.pem"},
		{ignored, `git add -Af`, ".env"},
		{ignored, `git add --force keys`, "keys/a.pem"},
		{filepath.Join(loose, "src"), `cd "$(git rev-parse --show-toplevel)" && git add -A`, ".env"},
		{loose, `git add "$PWD"`, ".env"},
		{loose, `git add "${PWD}/sub"`, "sub/key.pem"},
		{unborn, `git init && git add -A`, ".env"},
		{unborn, `git init -q; git add .`, ".env"},
		{covered, `git init && git add -A`, ""},
		// What the command adds to the top .gitignore first counts as ignored,
		// and only that.
		{oneLoose, `echo .env >> .gitignore && git add -A`, ""},
		{oneLoose, `printf '\n.env\n' >> .gitignore; git add .`, ""},
		{oneLoose, "cat >> .gitignore <<'EOF'\ndist\n.env*\nEOF\ngit add -A", ""},
		{oneLoose, `cd src && echo .env >> ../.gitignore && git add -A`, ""},
		{unborn, `git init && echo .env > .gitignore && git add -A`, ""},
		{oneLoose, `echo dist >> .gitignore && git add -A`, ".env"},
		{oneLoose, `echo .env >> src/.gitignore && git add -A`, ".env"},
		{oneLoose, `printf '%s\n' dist .env >> .gitignore && git add -A`, ""},
		{oneLoose, `echo -e "dist\n.env" >> .gitignore && git add -A`, ""},
		{oneLoose, `echo "# keep * here" >> .gitignore && git add -A`, ".env"},
		{oneLoose, `echo dist .env >> .gitignore && git add -A`, ".env"},
		{oneLoose, `echo .env >> notes.txt && git add -A`, ".env"},
		{oneLoose, `git add -A && echo .env >> .gitignore`, ".env"},
		{oneLoose, `echo .env >> .gitignore && git add -Af`, ".env"},
		{loose, `echo .env >> .gitignore && git add -A`, "sub/key.pem"},
		// A > replaces the .gitignore, so what only it ignored is loose again.
		{covers, `echo dist > .gitignore && git add -A`, ".env"},
		{covers, `> .gitignore; git add .`, ".env"},
		{covers, "cat > .gitignore <<'EOF'\ndist\nEOF\ngit add -A", ".env"},
		{covers, `echo .env > .gitignore && git add -A`, ""},
		{covers, `echo dist >> .gitignore && git add -A`, ""},
		{covers, `echo dist > sub/.gitignore && git add -A`, ""},
		{covers, `jq -r .x a.json > .gitignore; git add -A`, ""},
		// Each write lands where the shell was then.
		{oneLoose, `cd src && echo .env >> .gitignore && cd .. && git add -A`, ".env"},
		{oneLoose, `echo .env >> .gitignore && cd src && git add -A`, ""},
		{oneLoose, `(cd src && echo .env >> ../src/.gitignore); git add -A`, ".env"},
		// A write that may not run ignores nothing, and the guard counts any
		// write in a subshell as one.
		{oneLoose, `(cd src; echo .env >> ../.gitignore); git add -A`, ".env"},
		{oneLoose, `false && echo .env >> .gitignore; git add -A`, ".env"},
		{oneLoose, "for f in; do echo .env >> .gitignore; done; git add -A", ".env"},
		{oneLoose, `[ -f x ] || echo .env >> .gitignore; git add -A`, ".env"},
		{oneLoose, `true || echo .env >> .gitignore && git add -A`, ".env"},
		{oneLoose, `printf '%.0s' .env >> .gitignore; git add -A`, ".env"},
		{oneLoose, `printf '%s: %s\n' .env x >> .gitignore; git add -A`, ".env"},
		// A repo the command makes inside another takes none of its rules.
		{inner, `git init && git add -A`, ".env"},
		{inner, `git init -q -b main . && git add .`, ".env"},
		{inner, `git init -qb main && git add .`, ".env"},
		{outer, `git init inner && cd inner && git add -A`, ".env"},
		{outer, `git init inner && git -C inner add -A`, ".env"},
		{inner, `git init && cd sub && git add -A`, ".env"},
		{inner, `git init && echo .env > ` + inner + `/.gitignore && git add -A`, ""},
		{inner, `git init /nosuch && git add -A`, ""},
		{inner, `git add -A`, ""},
		{outer, `git init && git add -A`, ""},
		{tracked, `git init && git add -A`, ""},
		{loose, `git -C "$PWD" add -A`, ".env"},
		{loose, `git -C "$(pwd)/sub" add .`, "sub/key.pem"},
		{filepath.Join(loose, "src"), `git -C "$(git rev-parse --show-toplevel)" add -A`, ".env"},
		{loose, `(cd sub && git add -A)`, ".env"},
		{loose, `(cd src && cd ../sub && git add .)`, "sub/key.pem"},
		{loose, `(cd sub && ls && git add .)`, "sub/key.pem"},
		{loose, `(cd src; (cd ../sub && ls); git add .)`, ""},
		{loose, `(cd src && git add .)`, ""},
		{loose, `(cd "$X" && git add -A)`, ""},
		{loose, `(cd src || cd sub; git add .)`, ""},
		{ignored, `(cd keys && git add -A)`, ""},
		{unborn, `git add -A`, ""},
		{loose, `git add src`, ""},
		{loose, `git add src/a.go`, ""},
		{loose, `cd src && git add .`, ""},
		{loose, `git add -u`, ""},
		{loose, `git add -u .`, ""},
		{loose, `git add -An`, ""},
		{loose, `git add --dry-run .`, ""},
		{loose, `git add -p`, ""},
		{loose, `git add`, ""},
		{loose, `git add *`, "sub/key.pem"},
		{loose, `git add -A --chmod +x`, ".env"},
		{loose, `git add --chm +x -A`, ".env"},
		{loose, `git add --chmod=+x -A`, ".env"},
		{loose, `git add --chmod -x -A`, ".env"},
		{loose, `git add -A --chmod +x src`, ""},
		{loose, `git status`, ""},
		{ignored, `git add -A`, ""},
		{ignored, `git add .`, ""},
		{tracked, `git add -A`, ""},
		{scratch, `git add -A`, ""},
		{scratch, `git add .`, ""},
		{k.home, `git add -A`, ""},
		{loose, `cd "$X"; git add -A`, ""},
	} {
		k.wantStaged(tc.cwd, tc.cmd, tc.names)
	}
}

// wantStaged checks that cmd, run in cwd, asks about the credential file
// names, or passes when that's empty.
func (k *sandbox) wantStaged(cwd, cmd, names string) {
	k.t.Helper()
	r := k.hook("", cwd, cmd)
	want := "pass"
	if names != "" {
		want = "ask"
	}
	if got := r.verdict(); got != want || names != "" && !strings.Contains(r.Output, "stages "+names+",") {
		k.t.Errorf("%s: %s: got %s want %s naming %q\n%s", filepath.Base(cwd), cmd, got, want, names, r.Output)
	}
}

// credentialRepos makes four repos in k's home: loose holds a loose .env,
// sub/key.pem, and src/a.go, dotted a loose .env beside tracked files, keyed
// a loose sub/key.pem, and bare nothing but a loose .env.
func credentialRepos(k *sandbox) (loose, dotted, keyed, bare string) {
	k.t.Helper()
	repo := func(name string, files ...string) string {
		dir := gitRepo(k.t, filepath.Join(k.home, name), "feat")
		for _, file := range files {
			testutil.Put(k.t, dir, file, "x\n")
		}
		return dir
	}
	loose = repo("loose", ".env", "sub/key.pem", "src/a.go")
	dotted = repo("dotted", ".env", "notes.txt", "src/a.go", "src/deep/b.go")
	testutil.Git(k.t, dotted, "add", "notes.txt", "src")
	testutil.Put(k.t, dotted, "C#/a.go", "x\n")
	keyed = repo("keyed", "sub/key.pem", "src/a.go")
	return loose, dotted, keyed, repo("bare", ".env")
}

// A wildcard asks when a file the shell puts in its place is a loose
// credential, or holds one. The shell leaves out dotfiles for *, and hands git
// one that matches nothing as it's written.
func TestGitAddAsksWhenAWildcardStagesACredential(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	loose, dotted, keyed, bare := credentialRepos(k)
	hidden := gitRepo(t, filepath.Join(k.home, "hidden"), "feat")
	testutil.Put(t, hidden, ".cfg/key.pem", "x\n")
	testutil.Put(t, hidden, "src/a.go", "x\n")
	testutil.Put(t, k.home, "out.txt", "x\n")
	mixed := gitRepo(t, filepath.Join(k.home, "mixed"), "feat")
	testutil.Put(t, mixed, "sub/key.pem", "x\n")
	testutil.Put(t, mixed, "sub/1.txt", "x\n")
	testutil.Put(t, mixed, "sr-c/a.go", "x\n")
	testutil.Put(t, mixed, "a,b/key.pem", "x\n")
	testutil.Put(t, mixed, "c/a.go", "x\n")
	ignored := gitRepo(t, filepath.Join(k.home, "ignored"), "feat")
	testutil.Put(t, ignored, ".gitignore", ".env\n")
	testutil.Put(t, ignored, ".env", "x\n")
	tracked := gitRepo(t, filepath.Join(k.home, "tracked"), "feat")
	testutil.Put(t, tracked, ".env", "x\n")
	testutil.Git(t, tracked, "add", ".env")
	testutil.Put(t, tracked, ".env.example", "x\n")
	crowded := gitRepo(t, filepath.Join(k.home, "crowded"), "feat")
	testutil.Put(t, crowded, ".env", "x\n")
	for i := range maxGlobbed + 1 {
		testutil.Put(t, crowded, strconv.Itoa(i), "")
	}

	for _, tc := range []struct{ cwd, cmd, names string }{
		{loose, `git add .e*`, ".env"},
		{loose, `git add .en[v]`, ".env"},
		{loose, `git add .en[!x]`, ".env"},
		{loose, `git add .en[[:alpha:]]`, ".env"},
		{loose, `git add .en?`, ".env"},
		{loose, `git add ./.e*`, ".env"},
		{loose, `git add -- .e*`, ".env"},
		{loose, `git add -f .e*`, ".env"},
		{loose, `git add src .e*`, ".env"},
		{loose, `git stage .e*`, ".env"},
		{loose, `git add ".e"*`, ".env"},
		{loose, `git add .E*`, ".env"},
		{loose, `git add .*`, ".env"},
		{loose, `git add {.env,src}`, ".env"},
		{loose, `git add .{env,x}`, ".env"},
		{loose, `git add {src,.e*}`, ".env"},
		{loose, `git add s*`, "sub/key.pem"},
		{loose, `git add s*/`, "sub/key.pem"},
		{loose, `git add s{ub,x}`, "sub/key.pem"},
		{loose, `git add */k*`, "sub/key.pem"},
		{loose, `git add sub/*`, "sub/key.pem"},
		{loose, `git add "$PWD"/.e*`, ".env"},
		{loose, `git add $(pwd)/.e*`, ".env"},
		{loose, `git add ~/loose/.e*`, ".env"},
		{loose, `D=sub; git add $D/*`, "sub/key.pem"},
		{loose, `cd src && git add ../.e*`, ".env"},
		{loose, `(cd sub && git add *)`, "sub/key.pem"},
		{loose, `G="git add"; $G .e*`, ".env"},
		{loose, `G="git add .e*"; $G`, ".env"},
		{loose, "bash <<'EOF'\ngit add .e*\nEOF", ".env"},
		{loose, `cd "$X"; git -C "` + loose + `" add *`, ".env"},
		{keyed, `git add *`, "sub/key.pem"},
		{ignored, `git add -f .e*`, ".env"},
		// Quoted, or matching nothing, it's git's to match, in every folder and
		// with dotfiles.
		{loose, `git add '.e*'`, ".env"},
		{loose, `git add \*`, ".env"},
		{loose, `git add .e\*`, ".env"},
		{loose, `git add [.]env`, ".env"},
		{loose, `git add k*`, ""},
		{loose, `git add *.p[e]m`, "sub/key.pem"},
		{loose, `git add :/s*`, "sub/key.pem"},
		{bare, `git add *`, ".env"},
		// One the guard can't expand counts as the folder it's in.
		{loose, `git add **/k*`, ".env"},
		{loose, `git add sub/**/*.x`, "sub/key.pem"},
		{loose, `git add "s*"ub/*`, ".env"},
		{crowded, `git add *`, ".env"},
		{dotted, `shopt -s dotglob; git add *`, ".env"},
		{dotted, `setopt GLOB_DOTS && git add *`, ".env"},
		{dotted, `bash -O dotglob -c 'git add *'`, ".env"},
		{dotted, `GLOBIGNORE=x; git add *`, ".env"},
		{dotted, `set -f; git add *`, ".env"},
		{dotted, `set -euf -o pipefail; git add *`, ".env"},
		{dotted, `noglob git add *`, ".env"},
		{dotted, `bash -fc 'git add *'`, ".env"},
		{dotted, `shopt -s extglob; git add @(.env|x)`, ".env"},
		// bash before 5.2 takes .* as .. too.
		{loose, `cd src && git add .*`, ".env"},
		{keyed, `git add .*`, ""},
		{hidden, `git add .*/*`, ".cfg/key.pem"},
		{hidden, `git add .* .*/*`, ".cfg/key.pem"},
		{hidden, `git add ../out.txt src`, ""},
		{hidden, `git add ../out.txt .cfg`, ""},
		{hidden, `git add ''`, ""},
		// A negated range leaves out only the case it's written in.
		{mixed, `git add sub/[!A-Z]*`, "sub/key.pem"},
		{mixed, `git add sub/[!K]*`, "sub/key.pem"},
		{mixed, `git add sub/[!A-Z.k]*`, ""},
		// What's quoted in a bracket or a list is text, not its syntax.
		{mixed, `git add sub/[!a"-"z]*`, "sub/key.pem"},
		{mixed, `git add sub/[!a\-z]*`, "sub/key.pem"},
		{mixed, `git add {a","b,c}/*`, "a,b/key.pem"},
		{mixed, `git add "sr-c"/[a"b"]*`, ""},
		{mixed, `git add {"c","sr-c"}/*`, ""},
		// The shell expands it where the command runs, and git -C reads the
		// names it gives from the other folder.
		{k.home, `git -C loose add .e*`, ".env"},
		{k.home, `git -C dotted add *`, ""},
		{filepath.Join(loose, "src"), `git -C .. add *`, ""},
		{filepath.Join(loose, "sub"), `git -C "` + loose + `" add ` + loose + `/.e*`, ".env"},
		{loose, `git -C sub add k*`, "sub/key.pem"},

		{dotted, `git add *`, ""},
		{dotted, `git add ./*`, ""},
		{dotted, `git add -A *`, ""},
		{dotted, `git add [!.]*`, ""},
		{dotted, `git add ?env`, ".env"},
		{dotted, `set -euo pipefail; git add *`, ""},
		{dotted, `git add */*`, ""},
		{dotted, `git add src/**/*.go`, ""},
		{dotted, `git add *.txt src/*.go`, ""},
		{dotted, `git add {notes.txt,src}`, ""},
		{dotted, `git add {notes.txt,}`, ""},
		{dotted, `git add C#/a.go`, ""},
		{dotted, `grep -f p notes.txt; bash -c 'grep -f p notes.txt'; git add *`, ""},
		{dotted, `git add src/{a,b}.go`, ""},
		{dotted, `git add . ':!.env'`, ""},
		{dotted, `git add . :^.env`, ""},
		{loose, `git add src/*`, ""},
		{loose, `git add *.go`, ""},
		{loose, `git add */a.go`, ""},
		{loose, `git add nosuch/*`, ""},
		{loose, `git add -u *`, ""},
		{loose, `git add -n .e*`, ""},
		{loose, `git add -p .e*`, ""},
		{ignored, `git add .e*`, ""},
		{tracked, `git add .e*`, ""},
		{loose, `cd "$X"; git add *`, ""},
	} {
		k.wantStaged(tc.cwd, tc.cmd, tc.names)
	}

	k.shell = "/bin/zsh"
	for _, tc := range []struct{ cwd, cmd, names string }{
		{dotted, `git add .e*(N)`, ".env"},
		{dotted, `setopt extendedglob; git add ^src`, ".env"},
		{dotted, `git add *`, ""},
	} {
		k.wantStaged(tc.cwd, tc.cmd, tc.names)
	}
}

// git add --pathspec-from-file asks when a path in the list is a credential,
// or takes one in, as the same path on the command line would.
func TestGitAddAsksWhenAListStagesACredential(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	loose, dotted, _, _ := credentialRepos(k)
	for name, body := range map[string]string{
		"env": ".env\n", "crlf": "src\r\n.env\r\n", "sub": "src\n\nsub\n", "star": "*\n", "code": "src/a.go\n",
		"quoted": `"\056env"` + "\n", "nul": "src\x00.env\x00", "quoted-nul": `"\056env\000x"` + "\n", "empty": "", "top": ":/\n",
	} {
		testutil.Put(t, k.home, "lists/"+name, body)
	}
	testutil.Put(t, loose, "src/up", "../sub\n")
	testutil.Put(t, loose, "src/$id.go", "x\n")

	for _, tc := range []struct{ cwd, cmd, names string }{
		{loose, `git add --pathspec-from-file=../lists/env`, ".env"},
		{loose, `git add --pathspec-from-file ../lists/env`, ".env"},
		{loose, `git add --pathspec-from=../lists/env`, ".env"},
		{loose, `git add --pathspec-from-file=~/lists/env`, ".env"},
		{loose, `git add --pathspec-from-file="$HOME/lists/env"`, ".env"},
		{loose, `stage() { git add --pathspec-from-file="$1"; }; stage ../lists/env`, ".env"},
		{loose, `git stage --pathspec-from-file=../lists/env`, ".env"},
		{loose, `git add --pathspec-from-file=../lists/code --pathspec-from-file=../lists/env`, ".env"},
		{loose, `git add --pathspec-from-file=../lists/crlf`, ".env"},
		{loose, `git add --pathspec-from-file=../lists/sub`, "sub/key.pem"},
		{loose, `git add --pathspec-from-file=../lists/quoted`, ".env"},
		{loose, `git add --pathspec-from-file=../lists/nul --pathspec-file-nul`, ".env"},
		{loose, `git add --pathspec-from-file=../lists/quoted-nul`, ".env"},
		{loose, `git add --pathspec-file --pathspec-from-file=../lists/nul`, ".env"},
		{loose, `git add --pathspec-from-file=../lists/star`, ".env"},
		{loose, `git add -A --pathspec-from-file=../lists/empty`, ".env"},
		{loose, `git add -A --pathspec-from-file ../lists/empty`, ".env"},
		{loose, `cd src && git add --pathspec-from-file=../../lists/top`, ".env"},
		{loose, `git -C src add --pathspec-from-file=up`, "sub/key.pem"},
		{loose, "git add --pathspec-from-file=- <<'EOF'\nsrc\n.env\nEOF", ".env"},
		{loose, "git add --pathspec-from-file=- <<-EOF\n\tsrc\n\tsub\n\tEOF", "sub/key.pem"},
		{loose, `git add --pathspec-from-file=- <<< sub`, "sub/key.pem"},
		{loose, `git add --pathspec-from-file - < ../lists/env`, ".env"},
		{loose, `git add --pathspec-from-file=/dev/stdin < ../lists/env`, ".env"},
		{loose, `git -C src add --pathspec-from-file=- < src/up`, "sub/key.pem"},

		{loose, `git add --pathspec-from-file=../lists/code`, ""},
		{loose, `git add --pathspec-from-file ../lists/code`, ""},
		{loose, `stage() { git add --pathspec-from-file="$1"; }; stage ../lists/code`, ""},
		{loose, `git add --pathspec-from-file=../lists/code && rm ../lists/code`, ""},
		{loose, "git add --pathspec-from-file=- <<'EOF'\nsrc/$id.go\nEOF", ""},
		{loose, `git add --pathspec-from-file=../lists/empty`, ""},
		{loose, `git add --pathspec-from-file=/dev/null`, ""},
		{loose, `git add --chmod +x src/a.go`, ""},
		{dotted, `git add --pathspec-from-file=../lists/sub`, ""},
		{loose, `git add -u --pathspec-from-file=../lists/env`, ""},
		{loose, `git add -n --pathspec-from-file=../lists/env`, ""},
		{loose, `git add --dry-run --pathspec-from-file=nosuch`, ""},
	} {
		k.wantStaged(tc.cwd, tc.cmd, tc.names)
	}
}

// A list the guard can't read asks, since it may hold a credential.
func TestGitAddAsksAboutAListItCannotRead(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	loose, _, _, _ := credentialRepos(k)
	testutil.Put(t, k.home, "list", "src\n")
	testutil.Put(t, k.home, "badly-quoted", "\"src\n")
	testutil.Put(t, k.home, "long", strings.Repeat("src/a.go\n", 40_000))
	testutil.Put(t, k.home, "many", strings.Repeat("a\n", 120_000)+"sub\n")
	for _, cmd := range []string{
		`git add --pathspec-from-file=../long`,
		`git add --pathspec-from-file=../many`,
		`L=../list; git add --pathspec-from-file="$L"`,
		`git add --pathspec-from-file=nosuch`,
		`git add --pathspec-from-file=`,
		`git add --pathspec-from-file`,
		`git add --pathspec-from-file="$LIST"`,
		`git add --pathspec-from-file=$(mktemp)`,
		`git add --pathspec-from-file=<(git ls-files -o)`,
		`git add --pathspec-from-file ../lis*`,
		`git add --pathspec-from-file=../badly-quoted`,
		`git ls-files -o | git add --pathspec-from-file=-`,
		`git add --pathspec-from-file=-`,
		`git ls-files -o > ../list && git add --pathspec-from-file=../list`,
		`git ls-files -o | tee ../list | git add --pathspec-from-file=../list`,
		`git ls-files -o > ../list; bash -c 'git add --pathspec-from-file=../list'`,
		`git ls-files -o > ../list; env -S 'git add --pathspec-from-file=../list'`,
		`git ls-files -o > ../list; echo x | xargs -I{} git add --pathspec-from-file=../list`,
		`stage() { git add --pathspec-from-file="$1"; }; git ls-files -o > ../list; stage ../list`,
		`for i in 1 2; do git add --pathspec-from-file=../list; git ls-files -o > ../list; done`,
		`cd "$X"; git add --pathspec-from-file=list`,
		`git -C "$X" add --pathspec-from-file=list`,
	} {
		r := k.hook("", loose, cmd)
		if r.verdict() != "ask" || !strings.Contains(r.Output, "from a list guard-bash can't read (") {
			t.Errorf("%s: got %s, want an ask that says the list can't be read\n%s", cmd, r.verdict(), r.Output)
		}
	}
}

// The guard can't list what a repo the command makes would take with nowhere to
// make its stand-in, so it asks.
func TestGitAddAsksWhenGitCannotListTheFiles(t *testing.T) {
	k := newSandbox(t)
	fresh := filepath.Join(k.home, "fresh")
	testutil.Put(t, fresh, ".env", "x\n")
	t.Setenv("TMPDIR", filepath.Join(k.home, "nosuch"))
	r := k.hook("", fresh, `git init && git add -A`)
	if r.verdict() != "ask" || !strings.Contains(r.Output, "can't list what this git add takes") {
		t.Errorf("got %s, want an ask that says the files can't be listed\n%s", r.verdict(), r.Output)
	}
}
