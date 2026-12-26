package gitbase

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

var gitID = testutil.GitID

// repo makes a git repo with main and a feature branch, and chdirs into it.
func repo(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	gitID(t, dir, "init", "-q", "-b", "main")
	gitID(t, dir, "commit", "-q", "--allow-empty", "-m", "init")
	gitID(t, dir, "checkout", "-q", "-b", "feature")
	t.Chdir(dir)
}

// local makes a repo on branch with one empty commit and returns it.
func local(t *testing.T, branch string) string {
	t.Helper()
	dir := t.TempDir()
	gitID(t, dir, "init", "-q", "-b", branch)
	gitID(t, dir, "commit", "-q", "--allow-empty", "-m", "init")
	return dir
}

// clone makes a bare origin with one commit on main and returns a clone
// of it, which has origin/HEAD set.
func clone(t *testing.T) string {
	t.Helper()
	tmp := t.TempDir()
	seed, origin, work := local(t, "main"), filepath.Join(tmp, "origin.git"), filepath.Join(tmp, "work")
	gitID(t, tmp, "clone", "-q", "--bare", seed, origin)
	gitID(t, tmp, "clone", "-q", origin, work)
	return work
}

// branched is a local main with one commit and feat, checked out, two
// commits ahead: "add a" (a.txt) then "empty".
func branched(t *testing.T) string {
	t.Helper()
	dir := local(t, "main")
	gitID(t, dir, "switch", "-q", "-c", "feat")
	testutil.Put(t, dir, "a.txt", "one\n")
	gitID(t, dir, "add", "a.txt")
	gitID(t, dir, "commit", "-q", "-m", "add a")
	gitID(t, dir, "commit", "-q", "--allow-empty", "-m", "empty")
	return dir
}

// run is kit git-base with args, from dir.
func run(t *testing.T, dir string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	t.Chdir(dir)
	var out, errOut strings.Builder
	code = Run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

// subjects drops the hashes from --log output.
func subjects(log string) string {
	var out []string
	for line := range strings.Lines(log) {
		_, subject, _ := strings.Cut(strings.TrimSuffix(line, "\n"), " ")
		out = append(out, subject)
	}
	return strings.Join(out, "\n")
}

func TestParseModesFlagsAndPaths(t *testing.T) {
	repo(t)
	a, err := parse([]string{"--diff", "main", "--stat", "-n", "5", "--", "a.go", "-weird"})
	if err != nil {
		t.Fatal(err)
	}
	if a.Mode != Diff || a.Explicit != "main" {
		t.Errorf("mode=%v explicit=%q", a.Mode, a.Explicit)
	}
	if !slices.Equal(a.Extra, []string{"--stat", "-n", "5"}) || !slices.Equal(a.Paths, []string{"a.go", "-weird"}) {
		t.Errorf("extra=%q paths=%q", a.Extra, a.Paths)
	}
}

func TestParseRejectsAWordThatIsNotARef(t *testing.T) {
	repo(t)
	_, err := parse([]string{"no-such-branch"})
	if err == nil || !strings.Contains(err.Error(), "'no-such-branch' is not a ref") {
		t.Errorf("err = %v", err)
	}
}

func TestParseBranchNamedDiffIsABase(t *testing.T) {
	repo(t)
	testutil.Git(t, ".", "branch", "diff")
	a, err := parse([]string{"diff"})
	if err != nil || a.Mode != Base || a.Explicit != "diff" {
		t.Errorf("a=%+v err=%v", a, err)
	}
}

// Run resolves from the working directory, so none of these is parallel.

func TestRunPrintsTheBase(t *testing.T) {
	tests := []struct {
		name  string
		setup func(t *testing.T) string
		args  []string
		want  string
	}{
		{
			name: "an upstream other than this branch's own name wins",
			setup: func(t *testing.T) string {
				dir := clone(t)
				gitID(t, dir, "push", "-q", "origin", "main:release")
				gitID(t, dir, "switch", "-q", "-c", "feat", "--track", "origin/release")
				return dir
			},
			want: "origin/release\n",
		},
		{
			name: "with no upstream, origin/HEAD is used",
			setup: func(t *testing.T) string {
				dir := clone(t)
				gitID(t, dir, "switch", "-q", "-c", "feat", "--no-track")
				return dir
			},
			want: "origin/main\n",
		},
		{
			name: "with no remote, a local main is used",
			setup: func(t *testing.T) string {
				dir := local(t, "main")
				gitID(t, dir, "switch", "-q", "-c", "feat")
				return dir
			},
			want: "main\n",
		},
		{
			name: "an explicit ref that resolves wins over everything",
			setup: func(t *testing.T) string {
				dir := clone(t)
				gitID(t, dir, "switch", "-q", "-c", "feat", "--track", "origin/main")
				gitID(t, dir, "branch", "-q", "other")
				return dir
			},
			args: []string{"other"},
			want: "other\n",
		},
		{
			name: "a branch named log is still usable as the base",
			setup: func(t *testing.T) string {
				dir := branched(t)
				gitID(t, dir, "branch", "-q", "log", "main")
				return dir
			},
			args: []string{"log"},
			want: "log\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, stdout, stderr := run(t, tt.setup(t), tt.args...)
			if code != 0 || stdout != tt.want {
				t.Errorf("exit %d, stdout %q, want %q; stderr %q", code, stdout, tt.want, stderr)
			}
		})
	}
}

func TestRunWithNothingResolvableExits1Silently(t *testing.T) {
	code, stdout, stderr := run(t, local(t, "feat"))
	if code != 1 || stdout != "" || stderr != "" {
		t.Errorf("exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func TestRunLogListsTheBranchCommits(t *testing.T) {
	tests := []struct {
		name  string
		setup func(t *testing.T, dir string)
		args  []string
		want  string
	}{
		{name: "against the base", args: []string{"--log"}, want: "empty\nadd a"},
		{name: "passing flags through to git log", args: []string{"--log", "-1"}, want: "empty"},
		{name: "taking -n 1's 1 as the flag's value, not the base", args: []string{"--log", "-n", "1"}, want: "empty"},
		{
			name:  "against a branch named log",
			setup: func(t *testing.T, dir string) { gitID(t, dir, "branch", "-q", "log", "main") },
			args:  []string{"--log", "log"},
			want:  "empty\nadd a",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := branched(t)
			if tt.setup != nil {
				tt.setup(t, dir)
			}
			code, stdout, stderr := run(t, dir, tt.args...)
			if got := subjects(stdout); code != 0 || got != tt.want {
				t.Errorf("exit %d, subjects %q, want %q; stderr %q", code, got, tt.want, stderr)
			}
		})
	}
}

func TestRunDiffIsTheThreeDotDiffAgainstTheBase(t *testing.T) {
	code, stdout, _ := run(t, branched(t), "--diff", "--stat")
	if code != 0 || !strings.Contains(stdout, "a.txt | 1 +") {
		t.Errorf("exit %d, stdout %q", code, stdout)
	}
}

func TestRunDiffPathsAfterDashDashLimitTheDiff(t *testing.T) {
	dir := branched(t)
	testutil.Put(t, dir, "b.txt", "two\n")
	gitID(t, dir, "add", "b.txt")
	gitID(t, dir, "commit", "-q", "-m", "add b")
	code, stdout, _ := run(t, dir, "--diff", "main", "--stat", "--", "a.txt")
	if code != 0 || !strings.Contains(stdout, "a.txt") || strings.Contains(stdout, "b.txt") {
		t.Errorf("exit %d, stdout %q, want a.txt only", code, stdout)
	}
}

func TestRunABaseThatDoesNotResolveExits1InEveryMode(t *testing.T) {
	for name, mode := range map[string][]string{"base": nil, "--diff": {"--diff"}, "--log": {"--log"}} {
		t.Run(name, func(t *testing.T) {
			code, _, stderr := run(t, branched(t), append(mode, "notaref")...)
			if code != 1 || !strings.Contains(stderr, "'notaref' is not a ref") {
				t.Errorf("exit %d, stderr %q", code, stderr)
			}
		})
	}
}

// kit git-base needs no permission prompt either.
func TestRunRunsNoProgramTheRepoNames(t *testing.T) {
	dir, ran := testutil.HostileRepo(t)
	for _, args := range [][]string{{"--diff"}, {"--diff", "--stat"}, {"--log"}, {"--log", "-p"}} {
		code, stdout, stderr := run(t, dir, args...)
		if code != 0 || stdout == "" {
			t.Errorf("%q: exit %d, stdout %q, stderr %q", args, code, stdout, stderr)
		}
		if got := ran(); got != "" {
			t.Errorf("%q ran %s", args, got)
		}
		// log.showSignature prints a verdict no signature program gave.
		if strings.Contains(stdout, "ignature") {
			t.Errorf("%q printed a signature check:\n%s", args, stdout)
		}
	}
}

// git's errors quote a file the repo's config includes. One about a flag shows
// as git wrote it.
func TestRunPrintsNoLineOfAFileTheRepoIncludes(t *testing.T) {
	dir := branched(t)
	_, _, stderr := run(t, dir, "--log", "--nope")
	testutil.Has(t, stderr, "--nope")
	secret := filepath.Join(t.TempDir(), "secret")
	testutil.Write(t, secret, "hunter2\n")
	testutil.Git(t, dir, "config", "include.path", secret)
	for _, args := range [][]string{nil, {"--diff"}, {"--log"}, {"--log", "--nope"}} {
		_, stdout, stderr := run(t, dir, args...)
		testutil.Lacks(t, stdout+stderr, "hunter2")
	}
}

// A branch can point at a commit a partial clone's repo lacks, which git
// fetches with the program the repo's own config names.
func TestRunFetchesNoMissingCommit(t *testing.T) {
	const missing = "1234567890123456789012345678901234567890"
	for _, args := range [][]string{nil, {"--log"}, {"--diff"}, {"parent~1"}, {missing + "^{commit}"}} {
		dir := branched(t)
		testutil.Put(t, dir, ".git/refs/heads/parent", missing+"\n")
		testutil.Git(t, dir, "config", "branch.feat.gh-merge-base", "parent")
		ran := testutil.Promisor(t, dir)
		run(t, dir, args...)
		if _, err := os.Stat(ran); err == nil {
			t.Errorf("%q ran the repo's remote.origin.uploadpack", args)
		}
	}
}

// The guard asks about such a flag only when it can read it: a shell
// variable can hide one.
func TestRunRefusesAFlagThatWritesOrRunsAProgram(t *testing.T) {
	dir := branched(t)
	out := filepath.Join(t.TempDir(), "out")
	for _, args := range [][]string{
		{"--diff", "--output=" + out},
		{"--log", "-p", "--output", out},
		{"--diff", "main", "--ext-diff"},
		{"--log", "-p", "--textconv"},
		{"--log", "--show-signature"},
		{"--log", "--format=%G?"},
		{"--diff", "-O" + out},
	} {
		code, stdout, stderr := run(t, dir, args...)
		if code != 1 || stdout != "" || !strings.HasPrefix(stderr, "kit git-base: ") {
			t.Errorf("%q: exit %d, stdout %q, stderr %q", args, code, stdout, stderr)
		}
	}
	if _, err := os.Stat(out); err == nil {
		t.Error("a refused call wrote its --output file")
	}
	// After --, the same word is a path.
	if code, _, stderr := run(t, dir, "--diff", "--", "--output="+out); code != 0 {
		t.Errorf("a path named like a flag: exit %d, stderr %q", code, stderr)
	}
}

// lazy runs git in dir as a person does, so git fetches what a clone lacks.
func lazy(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := git.Command(dir, args...)
	cmd.Env = append(cmd.Env, git.LazyFetch)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// partialClone is a clone made with filter, feat checked out, of an origin
// whose main moved past feat's fork, so the fork's d/a.txt never arrived.
func partialClone(t *testing.T, filter string) string {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	seed := local(t, "main")
	commit := func(body string) {
		testutil.Put(t, seed, "d/a.txt", body+"\n")
		gitID(t, seed, "add", "d/a.txt")
		gitID(t, seed, "commit", "-q", "-m", body)
	}
	commit("one")
	gitID(t, seed, "switch", "-q", "-c", "feat")
	commit("two")
	gitID(t, seed, "switch", "-q", "main")
	commit("three")
	tmp := t.TempDir()
	origin, work := filepath.Join(tmp, "origin.git"), filepath.Join(tmp, "work")
	gitID(t, tmp, "clone", "-q", "--bare", seed, origin)
	gitID(t, origin, "config", "uploadpack.allowFilter", "true")
	lazy(t, tmp, "clone", "-q", "--filter="+filter, "file://"+origin, work)
	lazy(t, work, "switch", "-q", "feat")
	return work
}

func TestRunNamesTheFetchAPartialCloneNeeds(t *testing.T) {
	const fetch = "git fetch --refetch --no-filter origin"
	for _, filter := range []string{"blob:none", "tree:0"} {
		for _, args := range [][]string{{"--diff"}, {"--log", "-p"}} {
			t.Run(filter+" "+args[0], func(t *testing.T) {
				dir := partialClone(t, filter)
				code, _, stderr := run(t, dir, args...)
				if code == 0 || !strings.Contains(stderr, "`"+fetch+"`") {
					t.Fatalf("exit %d, stderr %q, want it to name %q", code, stderr, fetch)
				}
				lazy(t, dir, strings.Fields(fetch)[1:]...)
				code, stdout, stderr := run(t, dir, args...)
				if code != 0 || !strings.Contains(stdout, "+two") {
					t.Errorf("after %q: exit %d, stdout %q, stderr %q", fetch, code, stdout, stderr)
				}
			})
		}
	}
}

// The name comes from the repo's own config, and the line is to be run.
func TestRunNamesNoFetchItCannotStandBehind(t *testing.T) {
	tests := []struct {
		name   string
		config [][]string
		args   []string
	}{
		{name: "a failure with no missing object", args: []string{"--diff", "--no-such-flag"}},
		{
			name:   "a remote whose name a shell would run",
			config: [][]string{{"remote.origin.promisor", "false"}, {"remote.a;touch x.promisor", "true"}},
			args:   []string{"--diff"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := partialClone(t, "blob:none")
			for _, set := range tt.config {
				gitID(t, dir, append([]string{"config"}, set...)...)
			}
			code, _, stderr := run(t, dir, tt.args...)
			if code == 0 || strings.Contains(stderr, "kit git-base:") {
				t.Errorf("exit %d, stderr %q, want git's error alone", code, stderr)
			}
		})
	}
}

func TestRunNamesNoFetchThatWouldRunTheReposProgram(t *testing.T) {
	for key, value := range map[string]string{
		"remote.origin.uploadpack": "touch ran; git-upload-pack",
		"core.sshCommand":          "touch ran",
		"credential.helper":        "!touch ran",
		"url.ext::x.insteadOf":     "file://",
	} {
		t.Run(key, func(t *testing.T) {
			dir := partialClone(t, "blob:none")
			gitID(t, dir, "config", key, value)
			code, _, stderr := run(t, dir, "--diff")
			if code == 0 || strings.Contains(stderr, "git fetch") || !strings.Contains(stderr, "names a program that a fetch would run") {
				t.Errorf("exit %d, stderr %q", code, stderr)
			}
		})
	}
}
