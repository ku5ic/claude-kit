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

// git writes a signed commit to the program that checks its signature. One that
// quits without reading a commit past a pipe's size gets git killed.
func TestRunReadsASignedCommitPastAPipesSize(t *testing.T) {
	for _, kind := range []string{"SSH SIGNATURE", "PGP SIGNATURE", "SIGNED MESSAGE"} {
		t.Run(kind, func(t *testing.T) {
			dir, ran := testutil.HostileRepo(t)
			t.Chdir(dir)
			message := filepath.Join(t.TempDir(), "message")
			testutil.Write(t, message, "long\n\n"+strings.Repeat("words\n", 200_000))
			testutil.GitID(t, dir, "commit", "-q", "--allow-empty", "-F", message)
			testutil.Sign(t, dir, kind)
			testutil.Git(t, dir, "tag", "signed")
			ran()
			for _, args := range [][]string{{"log", "-1", "--pretty=sig"}, {"show", "-s", "--pretty=sig"}, {"tag", "-l", "--format=%(signature)"}} {
				var stdout, stderr bytes.Buffer
				if code := Run(append([]string{"git"}, args...), &stdout, &stderr); code != 0 || stdout.Len() == 0 {
					t.Errorf("%q exited %d and printed %q: %s", args, code, stdout.String(), stderr.String())
				}
				if got := ran(); got != "" {
					t.Errorf("%q ran %s", args, got)
				}
			}
		})
	}
}

// blame.ignoreRevsFile names a file whose lines git prints as it fails on
// them. blame prints the same with it as without, however it's set, and still
// says what's wrong with a call of its own.
func TestRunBlameReadsNoFileAConfigNames(t *testing.T) {
	secret := filepath.Join(t.TempDir(), "secret")
	testutil.Write(t, secret, "hunter2\n")
	include := filepath.Join(t.TempDir(), "include")
	testutil.Write(t, include, "[blame]\n\tignoreRevsFile = "+secret+"\n")
	for name, set := range map[string]func(t *testing.T){
		"by the repo":   func(t *testing.T) { testutil.Git(t, ".", "config", "blame.ignoreRevsFile", secret) },
		"in capitals":   func(t *testing.T) { testutil.Git(t, ".", "config", "BLAME.IGNOREREVSFILE", secret) },
		"by an include": func(t *testing.T) { testutil.Git(t, ".", "config", "include.path", include) },
		"by the user":   func(t *testing.T) { t.Setenv("GIT_CONFIG_GLOBAL", include) },
		"by the system": func(t *testing.T) { t.Setenv("GIT_CONFIG_SYSTEM", include) },
		"after an empty one": func(t *testing.T) {
			testutil.Git(t, ".", "config", "blame.ignoreRevsFile", "")
			testutil.Git(t, ".", "config", "--add", "blame.ignoreRevsFile", secret)
		},
		"by a link in the repo": func(t *testing.T) {
			if err := os.Symlink(secret, ".git-blame-ignore-revs"); err != nil {
				t.Fatal(err)
			}
			testutil.Git(t, ".", "config", "blame.ignoreRevsFile", ".git-blame-ignore-revs")
		},
		"by the environment": func(t *testing.T) {
			t.Setenv("GIT_CONFIG_COUNT", "1")
			t.Setenv("GIT_CONFIG_KEY_0", "blame.ignoreRevsFile")
			t.Setenv("GIT_CONFIG_VALUE_0", secret)
		},
		"to a file that's gone": func(t *testing.T) { testutil.Git(t, ".", "config", "blame.ignoreRevsFile", "gone") },
	} {
		t.Run(name, func(t *testing.T) {
			setup(t)
			blame := func(file string) (code int, stdout, stderr string) {
				var out, errs bytes.Buffer
				code = Run([]string{"git", "blame", file}, &out, &errs)
				return code, out.String(), errs.String()
			}
			_, want, _ := blame("a.txt")
			set(t)
			if code, got, errs := blame("a.txt"); code != 0 || got != want || errs != "" {
				t.Errorf("exited %d and printed %q, want %q: %s", code, got, want, errs)
			}
			code, _, errs := blame("missing.txt")
			if code == 0 {
				t.Error("a missing file passed")
			}
			testutil.Has(t, errs, "missing.txt")
			testutil.Lacks(t, errs, "hunter2")
		})
	}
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
