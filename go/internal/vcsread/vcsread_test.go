package vcsread

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// setup makes a repo with one committed file and a tag, chdirs into it, and
// puts fake gh and glab first on PATH, recording their runs in the returned
// file.
func setup(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	testutil.GitID(t, dir, "init", "-q", "-b", "main")
	testutil.Put(t, dir, "a.txt", "one\n")
	testutil.GitID(t, dir, "add", "a.txt")
	testutil.GitID(t, dir, "commit", "-q", "-m", "init")
	testutil.GitID(t, dir, "tag", "v1")
	t.Chdir(dir)
	bin, calls := t.TempDir(), filepath.Join(t.TempDir(), "calls")
	for _, tool := range []string{"gh", "glab"} {
		testutil.FakeTool(t, filepath.Join(bin, tool), calls, "")
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return calls
}

func TestRunRunsEachAllowedVerb(t *testing.T) {
	calls := setup(t)
	for _, argv := range [][]string{
		{"git", "log", "-1", "--oneline"},
		{"git", "show", "HEAD:a.txt"},
		{"git", "log", "-Sone", "--format=%h %s"},
		{"git", "blame", "a.txt"},
		{"git", "blame", "-L/ONES\\|one/,+1", "a.txt"},
		{"git", "blame", "--ignore-rev", "HEAD", "a.txt"},
		{"git", "tag", "-l"},
		{"git", "tag", "--list", "v*"},
		{"git", "rev-parse", "HEAD"},
		{"git", "ls-files"},
		{"gh", "pr", "view", "12"},
		{"gh", "pr", "list", "--state", "merged"},
		{"gh", "issue", "view", "3", "--comments"},
		{"gh", "release", "list"},
		{"gh", "repo", "view"},
		{"gh", "run", "view", "9", "--log"},
		{"gh", "api", "repos/o/r/pulls/12/comments", "--paginate"},
		{"glab", "mr", "view", "4"},
		{"glab", "issue", "list"},
		{"glab", "api", "projects/1/merge_requests"},
	} {
		var stdout, stderr bytes.Buffer
		if code := Run(argv, &stdout, &stderr); code != 0 {
			t.Errorf("%q exited %d: %s", argv, code, stderr.String())
		}
		if argv[0] == "git" && stdout.Len() == 0 {
			t.Errorf("%q printed nothing", argv)
		}
	}
	got := testutil.Calls(t, calls)
	if len(got) != 10 {
		t.Fatalf("gh and glab ran %d times, want 10: %q", len(got), got)
	}
	if _, args, _ := strings.Cut(got[0], "|"); args != "pr view 12" {
		t.Errorf("gh ran with %q, want the args as given", args)
	}
}

// A repo that arrives as an archive brings its own .git/config, and kit read
// needs no permission prompt.
func TestRunRunsNoProgramTheRepoNames(t *testing.T) {
	dir, ran := testutil.HostileRepo(t)
	t.Chdir(dir)
	for _, args := range [][]string{
		{"log", "-1"},
		{"log", "-p"},
		{"log", "-m", "-p"},
		{"log", "--alternate-refs", "-1"},
		{"log", "--stat"},
		{"log", "--pretty=sig"},
		{"log", "-S", "feat", "--oneline"},
		{"show", "HEAD"},
		{"show", "HEAD~1"},
		{"blame", "-L", "1,1", "a.txt"},
		{"ls-files", "-m"},
		{"tag", "-l"},
		{"tag", "-l", "--format=%(signature)"},
	} {
		var stdout, stderr bytes.Buffer
		if code := Run(append([]string{"git"}, args...), &stdout, &stderr); code != 0 {
			t.Errorf("%q exited %d: %s", args, code, stderr.String())
		}
		if args[0] != "tag" && stdout.Len() == 0 {
			t.Errorf("%q printed nothing", args)
		}
		if got := ran(); got != "" {
			t.Errorf("%q ran %s", args, got)
		}
	}
}

// blame.ignoreRevsFile names a file whose lines git prints as it fails on
// them.
func TestRunBlameReadsNoFileTheRepoNames(t *testing.T) {
	setup(t)
	secret := filepath.Join(t.TempDir(), "secret")
	testutil.Write(t, secret, "hunter2\n")
	testutil.Git(t, ".", "config", "blame.ignoreRevsFile", secret)
	var stdout, stderr bytes.Buffer
	if code := Run([]string{"git", "blame", "a.txt"}, &stdout, &stderr); code != 0 {
		t.Errorf("exited %d", code)
	}
	testutil.Lacks(t, stdout.String()+stderr.String(), "hunter2")
}

func TestRunRefusesAnyCallThatCouldWrite(t *testing.T) {
	calls := setup(t)
	for _, argv := range [][]string{
		nil,
		{"rm", "-rf", "x"},
		{"git"},
		{"git", "grep", "-O", "x"},
		{"git", "log", "--output=out"},
		{"git", "show", "-Ovim", "HEAD"},
		{"git", "show", "--ext-diff", "HEAD"},
		{"git", "log", "-p", "--textconv"},
		{"git", "log", "--textconv=x"},
		{"git", "log", "-1", "--show-signature"},
		{"git", "log", "-p", "--remerge-diff"},
		{"git", "log", "-p", "--diff-merges=remerge"},
		{"git", "log", "-p", "--diff-merges", "r"},
		{"git", "log", "-p", "--submodule=diff"},
		{"git", "log", "-1", "--format=%h %G?"},
		{"git", "show", "-s", "--pretty=format:%GS"},
		{"git", "log", "-1", "--format=%h%+G?"},
		{"git", "log", "-1", "--format=%h\n%G?"},
		{"git", "rev-parse", "--help"},
		{"git", "blame", "--contents=/etc/hosts", "a.txt"},
		{"git", "blame", "--contents", "/etc/hosts", "a.txt"},
		{"git", "blame", "--con=/etc/hosts", "a.txt"},
		{"git", "blame", "--ignore-revs-file=/etc/hosts", "a.txt"},
		{"git", "blame", "--ignore-revs", "/etc/hosts", "a.txt"},
		{"git", "blame", "-S", "/etc/hosts", "a.txt"},
		{"git", "blame", "-S/etc/hosts", "a.txt"},
		{"git", "blame", "-wsS/etc/hosts", "a.txt"},
		{"git", "commit", "-m", "x"},
		{"git", "-c", "core.pager=sh", "log"},
		{"git", "tag", "v2"},
		{"git", "tag", "-l", "--no-list", "-a", "v2", "-m", "x"},
		{"gh"},
		{"gh", "api", "-X", "POST", "repos/o/r/issues"},
		{"gh", "api", "-XPOST", "repos/o/r/issues"},
		{"gh", "api", "--method=DELETE", "repos/o/r"},
		{"gh", "api", "-f", "title=x", "repos/o/r/issues"},
		{"gh", "api", "-F", "n=1", "repos/o/r/issues"},
		{"gh", "api", "--raw-field", "a=b", "repos/o/r/issues"},
		{"gh", "api", "--input", "body.json", "repos/o/r/issues"},
		{"gh", "api", "-iX", "POST", "repos/o/r/issues"},
		{"gh", "pr", "merge", "12"},
		{"gh", "pr", "view", "12", "--web"},
		{"gh", "pr", "view", "12", "-w"},
		{"gh", "myext", "view"},
		{"glab", "api", "--method", "POST", "projects/1/issues"},
		{"glab", "mr", "approve", "4"},
	} {
		var stdout, stderr bytes.Buffer
		if code := Run(argv, &stdout, &stderr); code != 2 {
			t.Errorf("%q exited %d, want 2", argv, code)
		}
		if !strings.HasPrefix(stderr.String(), "kit read: ") {
			t.Errorf("%q gave no reason: %q", argv, stderr.String())
		}
	}
	if got := testutil.Calls(t, calls); got != nil {
		t.Errorf("a refused call ran gh or glab: %q", got)
	}
	if _, err := os.Stat("out"); err == nil {
		t.Error("a refused git call wrote its --output file")
	}
	if out, err := git.Output("", "tag", "-l", "v2"); err != nil || out != "" {
		t.Errorf("a refused git tag created v2: %q, %v", out, err)
	}
}
