package bashguard

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/cache"
	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/hook"
	"github.com/ku5ic/claude-kit/go/internal/proc"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// The commits a command made are scanned as git recorded them, whatever
// form made them, and one it only checked out or merged isn't.
func TestScanCommitsReadsWhatLanded(t *testing.T) {
	t.Parallel()
	const commit = ` && git commit -qm "feat: add foo"`
	base := landedRepo(t)
	for _, c := range []struct {
		name, cmd string
		found     bool
	}{
		{"a glob", `git add *.js` + commit, true},
		{"a file the command writes", `echo ` + leakToken + ` > new.js && git add new.js` + commit, true},
		{"a copied file", `cp config.js copy.js && git add copy.js` + commit, true},
		{"another file unstaged after the add", `git add . && git reset -q clean.js` + commit, true},
		{"a repo the command makes", `git init -q made && cp config.js made && git -C made add -A && git -C made commit -qm "feat: add foo"`, true},
		{"GIT_DIR set", `GIT_DIR=.git git add config.js` + commit, true},
		{"a script", `echo 'git add config.js && git commit -qm foo' > c.sh; sh c.sh`, true},
		{"a commit left on another branch", `git checkout -qb side && git add config.js` + commit + ` && git checkout -q main`, true},
		{"the first of two commits", `git add config.js` + commit + ` && git add clean.js && git commit -qm "feat: add bar"`, true},
		{"a commit from two directories of one repo", `mkdir sub && git add config.js && git -C sub commit -qm "feat: add foo"`, true},
		{"a commit under more entries than one read takes", `git add config.js` + commit + ` && for i in 1 2 3 4 5 6 7 8 9 10 11 12 13; do git checkout -q leaked; git checkout -q main; done`, true},
		{"an amend", `git add config.js && git commit -q --amend --no-edit`, true},
		{"a command that fails after its commit", `git add config.js` + commit + ` && false`, true},

		{"a secret added while concluding a merge", `git checkout -qb other && git add clean.js` + commit + ` && git checkout -q main && git merge -q --no-commit --no-ff other && git add config.js && git commit -qm "merge other"`, true},
		{"a secret amended into a merge", `git checkout -qb other && git add clean.js` + commit + ` && git checkout -q main && git merge -q --no-ff --no-edit other && git add config.js && git commit -q --amend --no-edit`, true},
		{"a secret staged while resolving a rebase", `echo a > tracked.js && git commit -qam a && git checkout -qb other HEAD~1 && echo b > tracked.js && git commit -qam b; git rebase -q main; echo c > tracked.js; git add tracked.js config.js && GIT_EDITOR=true git rebase --continue`, true},
		{"a patch applied by am", `git add config.js` + commit + ` && git format-patch -q -1 && git reset -q --hard HEAD~1 && git am -q 0001-feat-add-foo.patch`, true},
		{"a commit under another reflog action", `git add config.js && GIT_REFLOG_ACTION=release git commit -qm "feat: add foo"`, true},
		{"a commit-tree commit a reset moves to", `git add config.js && git reset -q --soft "$(git commit-tree "$(git write-tree)" -p HEAD -m sneaky)"`, true},
		{"a commit-tree commit checked out", `git add config.js && git checkout -q "$(git commit-tree "$(git write-tree)" -p HEAD -m sneaky)"`, true},
		{"a commit-tree commit a new branch holds, then reset to", `git add config.js && C=$(git commit-tree "$(git write-tree)" -p HEAD -m sneaky) && git branch keep "$C" && git reset -q --soft "$C"`, true},
		{"a commit-tree commit on a new branch checked out", `git add config.js && git branch keep "$(git commit-tree "$(git write-tree)" -p HEAD -m sneaky)" && git checkout -q keep`, true},
		{"a commit-tree commit a remote ref holds, then reset to", `git add config.js && git update-ref refs/remotes/origin/tmp "$(git commit-tree "$(git write-tree)" -p HEAD -m sneaky)" && git reset -q --soft refs/remotes/origin/tmp`, true},
		{"a commit-tree commit a remote ref holds as if pushed", `git add config.js && C=$(git commit-tree "$(git write-tree)" -p HEAD -m sneaky) && git update-ref -m "update by push" refs/remotes/origin/tmp "$C" && git reset -q --soft "$C"`, true},
		{"a commit-tree commit a remote ref holds as if fetched", `git add config.js && C=$(git commit-tree "$(git write-tree)" -p HEAD -m sneaky) && git update-ref -m "fetch: fast-forward" refs/remotes/origin/tmp "$C" && git reset -q --soft "$C"`, true},
		{"a commit-tree commit fetched from this repo", `git add config.js && git branch tmp "$(git commit-tree "$(git write-tree)" -p HEAD -m sneaky)" && git fetch -q . tmp:refs/remotes/origin/tmp && git reset -q --soft origin/tmp`, true},
		{"a leak a fetch brought in, then reset to", `git fetch -q origin && git reset -q --hard origin/up`, true},
		{"a cherry-pick in another repo", `git init -q made && git -C made fetch -q .. main:main leaked:leaked && git -C made checkout -q main && git -C made cherry-pick -x leaked`, true},
		{"a commit-tree commit fast-forwarded in", `git add config.js && git update-ref refs/heads/tmp "$(git commit-tree "$(git write-tree)" -p HEAD -m sneaky)" && git merge -q --ff-only tmp`, true},
		{"the older of two commit-tree commits a reset brings in", `git add config.js && A=$(git commit-tree "$(git write-tree)" -p HEAD -m a) && git rm -q --cached config.js && B=$(git commit-tree "$(git write-tree)" -p "$A" -m b) && git reset -q --soft "$B"`, true},
		{"a leak a pull brought in, committed apart from the merge", `git pull -q --no-rebase --no-commit --no-ff origin up; git commit -qm merged`, true},
		{"a leak a conflicted pull brought in", `echo a > up.js && git add up.js` + commit + `; git pull -q --no-rebase --no-ff origin up; echo b > up.js; git add up.js; git commit -qm merged`, true},
		{"a commit-tree commit merged with --no-commit", `git add config.js && C=$(git commit-tree "$(git write-tree)" -p HEAD -m sneaky) && git reset -q && rm config.js && git branch tmp "$C" && git merge -q --no-commit --no-ff tmp; git commit -qm merged`, true},
		{"a commit-tree commit under the one update-ref moves HEAD to", `git add config.js && C=$(git commit-tree "$(git write-tree)" -p HEAD -m sneaky) && git rm -q --cached config.js && git update-ref HEAD "$(git commit-tree "$(git write-tree)" -p "$C" -m b)"`, true},
		{"a commit-tree commit HEAD moves to as if cloned", `git add config.js && git update-ref -m "clone: from x" HEAD "$(git commit-tree "$(git write-tree)" -p HEAD -m sneaky)"`, true},
		{"a leak committed in a new clone", `git clone -q . made && cp config.js made && git -C made add config.js && git -C made commit -qm foo`, true},
		{"a leak committed in a new worktree", `git worktree add -q made -b wt && cp config.js made && git -C made add config.js && git -C made commit -qm foo`, true},

		{"a worktree on the leak", `git worktree add -q made leaked && git -C made status -s`, false},
		{"a branch holding the leak rebased", `git add clean.js` + commit + ` && git rebase -q main leaked`, false},
		{"a clean commit", `git add clean.js` + commit, false},
		{"no commit", `git add config.js`, false},
		{"a clean commit from a directory the command makes", `mkdir sub && git add clean.js && git -C sub commit -qm "feat: add foo"`, false},
		{"a branch with the leak checked out", `git checkout -q leaked`, false},
		{"a branch with the leak merged", `git merge -q leaked`, false},
		{"a branch rebased onto the leak", `git add clean.js` + commit + ` && git rebase -q leaked`, false},
		{"a hard reset to the leak", `git reset -q --hard leaked`, false},
		{"a reset back to an older commit with the leak", `git add clean.js` + commit + ` && git reset -q --hard HEAD~1`, false},
		{"a branch with the leak merged beside new work", `git add clean.js` + commit + ` && git merge -q --no-edit leaked`, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			repo := copyRepo(t, base)
			k := newSandbox(t)
			after := hook.NamedCheck{Name: "scan-commits", Check: ScanCommits}
			r := runLanded(t, k, repo, c.cmd)
			if got := strings.Contains(r.Output, "gitleaks flagged a secret in a commit"); got != c.found || got != (r.Status == 2) {
				t.Errorf("found = %v (status %d), want %v:\n%s", got, r.Status, c.found, r.Output)
			}
			if r := k.run(after, "s1", repo, "true"); r.Status != 0 {
				t.Errorf("the same commit was reported twice:\n%s", r.Output)
			}
		})
	}
}

// History from before the turn stays old wherever the turn meets it again.
func TestScanCommitsKnowsWhatWasThere(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ name, before, cmd string }{
		{"a detached HEAD left and returned to", `git checkout -q --detach && git add config.js && git commit -qm D`, `D=$(git rev-parse HEAD); git checkout -q main && git checkout -q "$D"`},
		{"a clone of a repo never seen", "true", `git clone -q "$(git remote get-url origin)" ../made && git -C ../made status -s`},
		{"a worktree outside the repo", "true", `git worktree add -q ../made -b wt && git -C ../made status -s`},
		{"a worktree of another repo", `git clone -q . ../other`, `git -C ../other worktree add -q ../made -b wt && git -C ../made status -s`},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			repo := filepath.Join(testutil.Physical(t, t.TempDir()), "repo")
			if err := os.Rename(landedRepo(t), repo); err != nil {
				t.Fatal(err)
			}
			before := exec.Command("sh", "-c", c.before)
			before.Dir = repo
			if out, err := before.CombinedOutput(); err != nil {
				t.Fatalf("%v: %s", err, out)
			}
			runLanded(t, newSandbox(t), repo, c.cmd).Want(t, 0)
		})
	}
}

// A commit reported once isn't new when a later command checks it out.
func TestScanCommitsReportsACommitOnce(t *testing.T) {
	t.Parallel()
	repo, k := landedRepo(t), newSandbox(t)
	runLanded(t, k, repo, `git checkout -qb side && git add config.js && git commit -qm x && git checkout -q main`).Want(t, 2)
	runLanded(t, k, repo, `git checkout -q side`).Want(t, 0)
}

// When git can't list what landed, the next scan tries again, and Stop
// names the repo. The failing git goes on PATH, which is the process's, so
// this can't run in parallel.
func TestScanCommitsRetriesAFailedListing(t *testing.T) {
	repo, k := landedRepo(t), newSandbox(t)
	scan := hook.NamedCheck{Name: "scan-commits", Check: ScanCommits}
	k.run(hook.NamedCheck{Name: "mark-commits", Check: MarkCommits}, "s1", repo, "true").Want(t, 0)
	testutil.Git(t, repo, "add", "config.js")
	testutil.GitID(t, repo, "commit", "-qm", "leak")
	path := os.Getenv("PATH")
	gitPath, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	testutil.FakeTool(t, filepath.Join(dir, "git"), filepath.Join(dir, "git.calls"), `case "$*" in *--ignore-missing*) exit 1 ;; esac; exec `+gitPath+` "$@"`)
	t.Setenv("PATH", dir+":"+path)
	k.run(scan, "s1", repo, "true").Want(t, 0)
	t.Setenv("PATH", path)
	k.run(scan, "s1", repo, "true").Want(t, 2)

	testutil.GitID(t, repo, "commit", "-q", "--allow-empty", "-m", "more")
	t.Setenv("PATH", dir+":"+path)
	k.event = "Stop"
	r := k.run(scan, "s1", repo, "")
	r.Has(t, "couldn't scan", repo)
}

// The scan ends in time for a hook whose earlier steps used up its timeout.
// The hook's end is the process's, so this can't run in parallel.
func TestScanCommitsEndsBeforeItsHook(t *testing.T) {
	repo, k := landedRepo(t), newSandbox(t)
	scan := hook.NamedCheck{Name: "scan-commits", Check: ScanCommits}
	k.run(hook.NamedCheck{Name: "mark-commits", Check: MarkCommits}, "s1", repo, "true").Want(t, 0)
	testutil.Git(t, repo, "add", "config.js")
	testutil.GitID(t, repo, "commit", "-qm", "leak")
	git.SetDeadline(time.Now().Add(proc.Quick))
	defer git.SetDeadline(time.Time{})
	k.run(scan, "s1", repo, "true").Want(t, 0)
	git.SetDeadline(time.Time{})
	k.run(scan, "s1", repo, "true").Want(t, 2)
}

func TestScanDeadline(t *testing.T) {
	t.Parallel()
	now := time.Now()
	for _, c := range []struct {
		name          string
		hookEnd, want time.Time
	}{
		{"no hook end", time.Time{}, now.Add(scanBudget)},
		{"a hook that ends well after the budget", now.Add(2 * scanBudget), now.Add(scanBudget)},
		{"a hook that ends sooner, less one gitleaks run", now.Add(30 * time.Second), now.Add(30*time.Second - proc.Quick)},
	} {
		if got := scanDeadline(now, c.hookEnd); !got.Equal(c.want) {
			t.Errorf("%s: %v from now, want %v", c.name, got.Sub(now), c.want.Sub(now))
		}
	}
}

// scanWithin is scan-commits with budget to spend.
func scanWithin(budget time.Duration) hook.NamedCheck {
	return hook.NamedCheck{Name: "scan-commits", Check: func(h *hook.Hook) error { return scanCommits(h, time.Now().Add(budget)) }}
}

// landedRepo is a repo with a leak committed before the turn, another on
// the branch leaked, and origin, holding a third on up that only a fetch
// brings in. config.js holds a leak no commit has yet.
func landedRepo(t *testing.T) string {
	t.Helper()
	repo := gitRepo(t, testutil.Physical(t, t.TempDir()), "main")
	testutil.Put(t, repo, "tracked.js", "clean")
	testutil.Git(t, repo, "add", "-A")
	testutil.GitID(t, repo, "commit", "-qm", "base")
	testutil.Put(t, repo, "past.js", leakToken)
	testutil.Git(t, repo, "add", "past.js")
	testutil.GitID(t, repo, "commit", "-qm", "past")
	testutil.Git(t, repo, "checkout", "-qb", "leaked")
	testutil.Put(t, repo, "old.js", leakToken)
	testutil.Git(t, repo, "add", "old.js")
	testutil.GitID(t, repo, "commit", "-qm", "leak")
	testutil.Git(t, repo, "checkout", "-q", "main")
	up := testutil.Physical(t, t.TempDir())
	testutil.Git(t, up, "clone", "-q", repo, ".")
	testutil.Git(t, up, "checkout", "-qb", "up")
	testutil.Put(t, up, "up.js", leakToken)
	testutil.Git(t, up, "add", "up.js")
	testutil.GitID(t, up, "commit", "-qm", "up")
	testutil.Git(t, repo, "remote", "add", "origin", up)
	testutil.Put(t, repo, "clean.js", "clean")
	testutil.Put(t, repo, "config.js", leakToken)
	return repo
}

// runLanded marks repo, runs cmd there, and returns the scan after it.
func runLanded(t *testing.T, k *sandbox, repo, cmd string) result {
	t.Helper()
	k.run(hook.NamedCheck{Name: "mark-commits", Check: MarkCommits}, "s1", repo, cmd).Want(t, 0)
	sh := exec.Command("sh", "-c", cmd)
	sh.Dir = repo
	if out, err := sh.CombinedOutput(); err != nil && !strings.HasSuffix(cmd, "false") {
		t.Fatalf("%v: %s", err, out)
	}
	return k.run(hook.NamedCheck{Name: "scan-commits", Check: ScanCommits}, "s1", repo, cmd)
}

// A mark made from the command's text alone covers the repo it runs in and
// each folder a git -C names, so what lands there is scanned.
func TestMarkLateFindsTheReposACommandNamesFast(t *testing.T) {
	t.Parallel()
	flood := 200 << 10
	if raced(t) {
		flood = 4 << 10 // it only has to be long where the time counts
	}
	for name, cmd := range map[string]string{
		"the repo it runs in":            `git add . && git commit -m x`,
		"a folder":                       `git -C OTHER commit -m x`,
		"a relative folder":              `git -C '../a repo' commit -m x`,
		"a folder quoted in part":        `git -C ..'/a repo'/"" commit -m x`,
		"a folder with an escaped space": `git -C ../a\ repo commit -m x`,
		"a folder under home":            `git -C "$HOME/a repo" commit -m x`,
		"a folder under ~":               `git -C ~/a\ repo commit -m x`,
		"options before it":              `git --no-pager -c user.name="a b" -C OTHER commit -m x`,
		"options after it":               `/usr/bin/git -C OTHER --no-pager commit -m x`,
		"a line continuation":            "git \\\n  -C OTHER commit -m x",
		"a script":                       `bash -c "git -C '../a repo' commit -m x"`,
		"after a call with no folder":    `git status; git -C OTHER commit -m x`,
		"a line that doesn't parse":      `echo "$(( && git -C OTHER commit -m x`,
		"a cd":                           `cd OTHER && git add . && git commit -m x`,
		"a pushd":                        `pushd ../a\ repo; git commit -m x`,
		"a cd with options":              `builtin cd -P -- OTHER && git commit -m x`,
		"a cd in a subshell":             `(cd ~/'a repo' && git commit -m x)`,
		"a cd and then another":          `cd .. && cd 'a repo' && git commit -m x`,
		"a cd after one in a subshell":   `(cd /tmp && ls); cd '../a repo' && git commit -m x`,
		"a git -C after a cd":            `cd .. && git -C 'a repo' commit -m x`,
		"a cd on the next line":          "true\ncd OTHER\ngit commit -m x",
		"a cd named many times":          strings.Repeat("(cd made && ls); ", flood/20) + `cd OTHER && git commit -m x`,
		"the last of many":               strings.Repeat("git add 'a file' && ", flood/20) + `git -C OTHER commit -m x`,
		"a folder named many times":      strings.Repeat("git -C OTHER add a && ", flood/80) + `git -C OTHER commit -m x`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			k := newSandbox(t)
			here, other := gitRepo(t, filepath.Join(k.home, "here"), "main"), gitRepo(t, filepath.Join(k.home, "a repo"), "main")
			lands := other
			if name == "the repo it runs in" {
				lands = here
			}
			testutil.GitID(t, lands, "commit", "-q", "--allow-empty", "-m", "base")
			cmd = strings.ReplaceAll(cmd, "OTHER", `"`+other+`"`)
			start := time.Now()
			k.run(lateMark, "s1", here, cmd).Want(t, 0)
			if took := time.Since(start); !raced(t) && took > 5*time.Second {
				t.Errorf("the mark took %v", took)
			}
			testutil.Put(t, lands, "config.js", leakToken)
			testutil.Git(t, lands, "add", "-A")
			testutil.GitID(t, lands, "commit", "-qm", "leak")
			r := k.run(hook.NamedCheck{Name: "scan-commits", Check: ScanCommits}, "s1", here, cmd)
			r.Want(t, 2)
			r.Has(t, lands+": ")
		})
	}
}

// A repo the command makes has nothing to mark yet, however often it's named.
func TestMarkLateCoversARepoTheCommandMakesFast(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	here, made := gitRepo(t, filepath.Join(k.home, "here"), "main"), filepath.Join(k.home, "made")
	named := 5000
	if raced(t) {
		named = 100 // it only has to be long where the time counts
	}
	cmd := "git init " + made + strings.Repeat(" && git -C "+made+" add a", named)
	start := time.Now()
	k.run(lateMark, "s1", here, cmd).Want(t, 0)
	if took := time.Since(start); !raced(t) && took > 5*time.Second {
		t.Errorf("the mark took %v", took)
	}
	gitRepo(t, made, "main")
	testutil.Put(t, made, "config.js", leakToken)
	testutil.Git(t, made, "add", "-A")
	testutil.GitID(t, made, "commit", "-qm", "leak")
	k.run(hook.NamedCheck{Name: "scan-commits", Check: ScanCommits}, "s1", here, cmd).Want(t, 2)
}

// lateMark is MarkLate as a check.
var lateMark = hook.NamedCheck{Name: "mark-commits", Check: func(h *hook.Hook) error { MarkLate(h); return nil }}

// The scan runs unasked after every command, in whatever repo it was in.
func TestScanCommitsRunsNoProgramTheRepoNames(t *testing.T) {
	repo, ran := testutil.HostileRepo(t)
	k := newSandbox(t)
	k.run(hook.NamedCheck{Name: "mark-commits", Check: MarkCommits}, "s1", repo, "true").Want(t, 0)
	if got := ran(); got != "" {
		t.Errorf("the mark ran %s", got)
	}
	// Both sides change a.txt, so showing the merge merges it again.
	testutil.GitID(t, repo, "commit", "-qam", "ours")
	testutil.Git(t, repo, "switch", "-q", "-c", "theirs", "main")
	testutil.Put(t, repo, "a.txt", "theirs\n")
	testutil.GitID(t, repo, "commit", "-qam", "theirs")
	testutil.Git(t, repo, "switch", "-q", "feat")
	testutil.GitID(t, repo, "merge", "-q", "-s", "ours", "-m", "merge", "theirs")
	ran()
	k.run(hook.NamedCheck{Name: "scan-commits", Check: ScanCommits}, "s1", repo, "true").Want(t, 0)
	if got := ran(); got != "" {
		t.Errorf("the scan ran %s", got)
	}
}

// A blobless clone's pull leaves out the blobs of the commits between, and
// gitleaks exits 0 when git can't read one.
func TestScanCommitsReadsAPullIntoABloblessClone(t *testing.T) {
	t.Parallel()
	src := gitRepo(t, testutil.Physical(t, t.TempDir()), "main")
	testutil.Git(t, src, "config", "uploadpack.allowFilter", "true")
	testutil.Git(t, src, "config", "uploadpack.allowAnySHA1InWant", "true")
	commit := func(body string) {
		testutil.Put(t, src, "config.js", body+"\n")
		testutil.Git(t, src, "add", "-A")
		testutil.GitID(t, src, "commit", "-qm", "config")
	}
	commit("base")
	clone := filepath.Join(testutil.Physical(t, t.TempDir()), "clone")
	// The kit's own git calls fetch no blob, so this isn't one.
	if out, err := exec.Command("git", "clone", "-q", "--filter=blob:none", "file://"+src, clone).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	commit(leakToken)
	commit("clean")
	runLanded(t, newSandbox(t), clone, "git pull -q --ff-only").Want(t, 2)
}

// A pull's block names the commit holding the secret, not the clean ones
// pulled beside it, and doesn't send Claude to amend someone else's work.
func TestScanCommitsNamesOnlyTheLeakyPulledCommit(t *testing.T) {
	t.Parallel()
	repo := landedRepo(t)
	remote, _ := git.Lines(repo, "remote", "get-url", "origin")
	leaky, _ := git.Lines(remote[0], "rev-parse", "up")
	testutil.GitID(t, remote[0], "commit", "-q", "--allow-empty", "-m", "clean")
	r := runLanded(t, newSandbox(t), repo, "git pull -q --ff-only origin up")
	r.Want(t, 2)
	r.Has(t, repo+": "+leaky[0]+"\n", "leave a commit someone else made as it is")
}

// A scan that couldn't run leaves its commits for the next one.
func TestScanCommitsRetriesAFailedScan(t *testing.T) {
	t.Parallel()
	repo := gitRepo(t, testutil.Physical(t, t.TempDir()), "main")
	testutil.GitID(t, repo, "commit", "-q", "--allow-empty", "-m", "base")
	k := newSandbox(t)
	scan := hook.NamedCheck{Name: "scan-commits", Check: ScanCommits}
	restore := stubGitleaks(t, repo, "exit 126")
	k.run(hook.NamedCheck{Name: "mark-commits", Check: MarkCommits}, "s1", repo, "true").Want(t, 0)
	testutil.Put(t, repo, "config.js", leakToken)
	testutil.Git(t, repo, "add", "-A")
	testutil.GitID(t, repo, "commit", "-qm", "leak")
	k.run(scan, "s1", repo, "true").Want(t, 0)
	restore()
	k.run(scan, "s1", repo, "true").Want(t, 2)
	k.run(scan, "s1", repo, "true").Want(t, 0)
}

// A commit gitleaks can't scan doesn't hide the ones beside it.
func TestScanCommitsScansPastAFailure(t *testing.T) {
	t.Parallel()
	repo := gitRepo(t, testutil.Physical(t, t.TempDir()), "main")
	testutil.GitID(t, repo, "commit", "-q", "--allow-empty", "-m", "base")
	k := newSandbox(t)
	k.run(hook.NamedCheck{Name: "mark-commits", Check: MarkCommits}, "s1", repo, "true").Want(t, 0)
	for _, c := range [][2]string{{"config.js", leakToken}, {"huge.js", "unscannable"}} {
		testutil.Put(t, repo, c[0], c[1])
		testutil.Git(t, repo, "add", "-A")
		testutil.GitID(t, repo, "commit", "-qm", c[0])
	}
	scan := hook.NamedCheck{Name: "scan-commits", Check: ScanCommits}
	r := k.run(scan, "s1", repo, "true")
	r.Want(t, 2)
	r.Has(t, "gitleaks flagged a secret in a commit", "couldn't scan")
	k.run(scan, "s1", repo, "true").Want(t, 0)
}

// A commit no scan this turn could read is named at Stop, and until then
// each command's scan tries it again.
func TestScanCommitsNamesAnUnreadCommitAtStop(t *testing.T) {
	t.Parallel()
	repo := gitRepo(t, testutil.Physical(t, t.TempDir()), "main")
	testutil.GitID(t, repo, "commit", "-q", "--allow-empty", "-m", "base")
	k := newSandbox(t)
	k.run(hook.NamedCheck{Name: "mark-commits", Check: MarkCommits}, "s1", repo, "true").Want(t, 0)
	testutil.Put(t, repo, "huge.js", "unscannable")
	testutil.Git(t, repo, "add", "-A")
	testutil.GitID(t, repo, "commit", "-qm", "huge")
	scan := hook.NamedCheck{Name: "scan-commits", Check: ScanCommits}
	if r := k.run(scan, "s1", repo, "true"); strings.Contains(r.Output, "couldn't scan") {
		t.Errorf("a command's scan gave up on the commit:\n%s", r.Output)
	}
	k.event = "Stop"
	r := k.run(scan, "s1", repo, "")
	r.Want(t, 0)
	r.Has(t, "couldn't scan")
	if r := k.run(scan, "s1", repo, ""); strings.Contains(r.Output, "couldn't scan") {
		t.Errorf("the same commit was named twice:\n%s", r.Output)
	}
}

// A read-only command makes no commit, so its scan would only cost a git
// call. What a background command commits meanwhile waits for the next
// command that can write, or for Stop.
func TestScanCommitsSkipsAReadOnlyCommand(t *testing.T) {
	t.Parallel()
	scan := hook.NamedCheck{Name: "scan-commits", Check: ScanCommits}
	for name, next := range map[string]struct{ event, cmd string }{
		"then a command that can write": {"PostToolUse", "true"}, "then Stop": {"Stop", ""},
		// The payload of a Stop holds no command, so nothing marks it.
		"then Stop, with the command's text": {"Stop", "ls"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			repo, k := landedRepo(t), newSandbox(t)
			k.run(hook.NamedCheck{Name: "mark-commits", Check: MarkCommits}, "s1", repo, "true").Want(t, 0)
			testutil.Git(t, repo, "add", "config.js")
			testutil.GitID(t, repo, "commit", "-qm", "leak")
			testutil.Write(t, cache.ReadOnlyBash(k.paths().CacheDir(), "s1", "ls"), "")
			k.event = "PostToolUse"
			k.run(scan, "s1", repo, "ls").Want(t, 0)
			k.event = next.event
			k.run(scan, "s1", repo, next.cmd).Want(t, 2)
		})
	}
}

// Without gitleaks there's nothing to scan with, and without a mark there's
// nothing to say which commits are new.
func TestScanCommitsStaysSilent(t *testing.T) {
	t.Parallel()
	repo := gitRepo(t, testutil.Physical(t, t.TempDir()), "main")
	testutil.Put(t, repo, "config.js", leakToken)
	testutil.Git(t, repo, "add", "-A")
	testutil.GitID(t, repo, "commit", "-qm", "leak")
	scan := hook.NamedCheck{Name: "scan-commits", Check: ScanCommits}
	t.Run("no mark", func(t *testing.T) {
		t.Parallel()
		newSandbox(t).run(scan, "s1", repo, "true").Want(t, 0)
	})
	t.Run("no session", func(t *testing.T) {
		t.Parallel()
		repo, k := landedRepo(t), newSandbox(t)
		k.run(hook.NamedCheck{Name: "mark-commits", Check: MarkCommits}, "", repo, "true").Want(t, 0)
		testutil.Git(t, repo, "add", "config.js")
		testutil.GitID(t, repo, "commit", "-qm", "leak")
		k.run(scan, "", repo, "true").Want(t, 0)
	})
	t.Run("outside a repo", func(t *testing.T) {
		t.Parallel()
		k, dir := newSandbox(t), testutil.Physical(t, t.TempDir())
		k.run(hook.NamedCheck{Name: "mark-commits", Check: MarkCommits}, "s1", dir, "true").Want(t, 0)
		k.run(scan, "s1", dir, "true").Want(t, 0)
	})
}

// A scan gitleaks keeps failing stops at its budget, and the commits it
// didn't read are named at Stop, so the hook is never killed silently.
func TestScanCommitsStopsAtItsBudget(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	repo := commitsAfterMark(t, k, 8)
	stubGitleaks(t, repo, "sleep 1; exit 126")
	const budget = 2 * time.Second
	k.event = "Stop"
	start := time.Now()
	r := k.run(scanWithin(budget), "s1", repo, "")
	if took := time.Since(start); took > 5*time.Second {
		t.Errorf("the scan took %v, past its %v budget", took, budget)
	}
	r.Has(t, "couldn't scan")
}

// A secret found in a run of commits still blocks when no commit read alone
// shows which one holds it.
func TestScanCommitsBlocksWhenItCannotNarrow(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, stub string
		budget     time.Duration
	}{
		{"no time left", "sleep 1; exit 1", 500 * time.Millisecond},
		{"each commit fails alone", `for a; do case $a in --log-opts=*) set -- $a; [ $# -gt 2 ] && exit 1 ;; esac; done; exit 126`, scanBudget},
		{"each commit passes alone", `for a; do case $a in --log-opts=*) set -- $a; [ $# -gt 2 ] && exit 1 ;; esac; done; exit 0`, scanBudget},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			k := newSandbox(t)
			repo := commitsAfterMark(t, k, 3)
			stubGitleaks(t, repo, c.stub)
			k.run(scanWithin(c.budget), "s1", repo, "true").Want(t, 2)
		})
	}
}

// slowStub takes a second a run, fails a run of more than one commit, and
// passes one of a single commit.
const slowStub = `sleep 1; for a; do case $a in --log-opts=*) set -- $a; [ $# -gt 2 ] && exit 126 ;; esac; done; exit 0`

// commitsAfterMark marks a new repo, then makes n empty commits in it.
func commitsAfterMark(t *testing.T, k *sandbox, n int) string {
	t.Helper()
	repo := gitRepo(t, testutil.Physical(t, t.TempDir()), "main")
	testutil.GitID(t, repo, "commit", "-q", "--allow-empty", "-m", "base")
	k.run(hook.NamedCheck{Name: "mark-commits", Check: MarkCommits}, "s1", repo, "true").Want(t, 0)
	for i := range n {
		testutil.GitID(t, repo, "commit", "-q", "--allow-empty", "-m", strconv.Itoa(i))
	}
	return repo
}

// One budget covers every repo a scan reads, not one budget each.
func TestScanCommitsSharesOneBudget(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	var repo string
	for range 3 {
		repo = commitsAfterMark(t, k, 6)
		stubGitleaks(t, repo, slowStub)
	}
	const budget = 2 * time.Second
	start := time.Now()
	k.run(scanWithin(budget), "s1", repo, "true")
	if took := time.Since(start); took > 5*time.Second {
		t.Errorf("three repos took %v under one %v budget", took, budget)
	}
}

// Commits the budget left unread are read by the next scan.
func TestScanCommitsReadsWhatTheBudgetLeft(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	repo := gitRepo(t, testutil.Physical(t, t.TempDir()), "main")
	testutil.GitID(t, repo, "commit", "-q", "--allow-empty", "-m", "base")
	k.run(hook.NamedCheck{Name: "mark-commits", Check: MarkCommits}, "s1", repo, "true").Want(t, 0)
	testutil.Put(t, repo, "config.js", leakToken)
	testutil.Git(t, repo, "add", "config.js")
	testutil.GitID(t, repo, "commit", "-qm", "leak")
	for i := range 4 {
		testutil.GitID(t, repo, "commit", "-q", "--allow-empty", "-m", strconv.Itoa(i))
	}
	restore := stubGitleaks(t, repo, slowStub)
	k.run(scanWithin(2500*time.Millisecond), "s1", repo, "true").Want(t, 0)
	restore()
	scan := hook.NamedCheck{Name: "scan-commits", Check: ScanCommits}
	r := k.run(scan, "s1", repo, "true")
	r.Want(t, 2)
	r.Has(t, "gitleaks flagged a secret in a commit")
}
