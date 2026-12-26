package bashguard

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/hook"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// The commits a command made are scanned as git recorded them, whatever
// form made them, and one it only checked out or merged isn't.
func TestScanCommitsReadsWhatLanded(t *testing.T) {
	leakStub(t)
	const commit = ` && git commit -qm "feat: add foo"`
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

		{"a clean commit", `git add clean.js` + commit, false},
		{"no commit", `git add config.js`, false},
		{"a clean commit from a directory the command makes", `mkdir sub && git add clean.js && git -C sub commit -qm "feat: add foo"`, false},
		{"a branch with the leak checked out", `git checkout -q leaked`, false},
		{"a branch with the leak merged", `git merge -q leaked`, false},
		{"a branch rebased onto the leak", `git add clean.js` + commit + ` && git rebase -q leaked`, false},
		{"a hard reset to the leak", `git reset -q --hard leaked`, false},
		{"a branch with the leak merged beside new work", `git add clean.js` + commit + ` && git merge -q --no-edit leaked`, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			for _, who := range []string{"AUTHOR", "COMMITTER"} {
				t.Setenv("GIT_"+who+"_NAME", "t")
				t.Setenv("GIT_"+who+"_EMAIL", "t@t")
			}
			repo := gitRepo(t, testutil.Physical(t, t.TempDir()), "main")
			testutil.Put(t, repo, "tracked.js", "clean")
			testutil.Git(t, repo, "add", "-A")
			testutil.GitID(t, repo, "commit", "-qm", "base")
			// A leak from before the turn, which no command here made.
			testutil.Put(t, repo, "past.js", leakToken)
			testutil.Git(t, repo, "add", "past.js")
			testutil.GitID(t, repo, "commit", "-qm", "past")
			testutil.Git(t, repo, "checkout", "-qb", "leaked")
			testutil.Put(t, repo, "old.js", leakToken)
			testutil.Git(t, repo, "add", "old.js")
			testutil.GitID(t, repo, "commit", "-qm", "leak")
			testutil.Git(t, repo, "checkout", "-q", "main")
			testutil.Put(t, repo, "clean.js", "clean")
			testutil.Put(t, repo, "config.js", leakToken)

			k := newSandbox(t)
			before := hook.NamedCheck{Name: "mark-commits", Check: MarkCommits}
			after := hook.NamedCheck{Name: "scan-commits", Check: ScanCommits}
			k.run(before, "s1", repo, c.cmd).Want(t, 0)
			sh := exec.Command("sh", "-c", c.cmd)
			sh.Dir = repo
			if out, err := sh.CombinedOutput(); err != nil && !strings.HasSuffix(c.cmd, "false") {
				t.Fatalf("%v: %s", err, out)
			}
			r := k.run(after, "s1", repo, c.cmd)
			if got := strings.Contains(r.Output, "gitleaks flagged a secret in a commit"); got != c.found || got != (r.Status == 2) {
				t.Errorf("found = %v (status %d), want %v:\n%s", got, r.Status, c.found, r.Output)
			}
			if r := k.run(after, "s1", repo, "true"); r.Status != 0 {
				t.Errorf("the same commit was reported twice:\n%s", r.Output)
			}
		})
	}
}

// A scan that couldn't run leaves its commits for the next one.
func TestScanCommitsRetriesAFailedScan(t *testing.T) {
	repo := gitRepo(t, testutil.Physical(t, t.TempDir()), "main")
	testutil.GitID(t, repo, "commit", "-q", "--allow-empty", "-m", "base")
	k := newSandbox(t)
	scan := hook.NamedCheck{Name: "scan-commits", Check: ScanCommits}
	gitleaksStub(t, 126)
	k.run(hook.NamedCheck{Name: "mark-commits", Check: MarkCommits}, "s1", repo, "true").Want(t, 0)
	testutil.Put(t, repo, "config.js", leakToken)
	testutil.Git(t, repo, "add", "-A")
	testutil.GitID(t, repo, "commit", "-qm", "leak")
	k.run(scan, "s1", repo, "true").Want(t, 0)
	leakStub(t)
	k.run(scan, "s1", repo, "true").Want(t, 2)
	k.run(scan, "s1", repo, "true").Want(t, 0)
}

// A commit gitleaks can't scan doesn't hide the ones beside it.
func TestScanCommitsScansPastAFailure(t *testing.T) {
	repo := gitRepo(t, testutil.Physical(t, t.TempDir()), "main")
	testutil.GitID(t, repo, "commit", "-q", "--allow-empty", "-m", "base")
	k := newSandbox(t)
	leakStub(t)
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
	repo := gitRepo(t, testutil.Physical(t, t.TempDir()), "main")
	testutil.GitID(t, repo, "commit", "-q", "--allow-empty", "-m", "base")
	k := newSandbox(t)
	leakStub(t)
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

// Without gitleaks there's nothing to scan with, and without a mark there's
// nothing to say which commits are new.
func TestScanCommitsStaysSilent(t *testing.T) {
	repo := gitRepo(t, testutil.Physical(t, t.TempDir()), "main")
	testutil.Put(t, repo, "config.js", leakToken)
	testutil.Git(t, repo, "add", "-A")
	testutil.GitID(t, repo, "commit", "-qm", "leak")
	scan := hook.NamedCheck{Name: "scan-commits", Check: ScanCommits}
	t.Run("no mark", func(t *testing.T) {
		leakStub(t)
		newSandbox(t).run(scan, "s1", repo, "true").Want(t, 0)
	})
	t.Run("no session", func(t *testing.T) {
		leakStub(t)
		newSandbox(t).run(scan, "", repo, "true").Want(t, 0)
	})
	t.Run("outside a repo", func(t *testing.T) {
		leakStub(t)
		k, dir := newSandbox(t), testutil.Physical(t, t.TempDir())
		k.run(hook.NamedCheck{Name: "mark-commits", Check: MarkCommits}, "s1", dir, "true").Want(t, 0)
		k.run(scan, "s1", dir, "true").Want(t, 0)
	})
}
