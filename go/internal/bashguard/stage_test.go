package bashguard

import (
	"path/filepath"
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

	scratch := gitRepo(t, filepath.Join(k.home, ".claude/scratch/r"), "feat")
	testutil.Put(t, scratch, ".env", "K=1\n")

	for _, tc := range []struct{ cwd, cmd, names string }{
		{loose, `git add -A`, ".env"},
		{loose, `git add --all`, ".env"},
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
		{loose, `git add *`, ""},
		{loose, `git status`, ""},
		{ignored, `git add -A`, ""},
		{ignored, `git add .`, ""},
		{tracked, `git add -A`, ""},
		{scratch, `git add -A`, ""},
		{scratch, `git add .`, ""},
		{k.home, `git add -A`, ""},
		{loose, `cd "$X"; git add -A`, ""},
	} {
		r := k.hook("", tc.cwd, tc.cmd)
		want := "pass"
		if tc.names != "" {
			want = "ask"
		}
		if got := r.verdict(); got != want || tc.names != "" && !strings.Contains(r.Output, "stages "+tc.names+",") {
			t.Errorf("%s: %s: got %s want %s naming %q\n%s", filepath.Base(tc.cwd), tc.cmd, got, want, tc.names, r.Output)
		}
	}
}
