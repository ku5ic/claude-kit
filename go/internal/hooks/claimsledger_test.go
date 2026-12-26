package hooks

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/hook"
	"github.com/ku5ic/claude-kit/go/internal/kitlog"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// ledgerLines is session s's claims.jsonl, "" when nothing was logged.
func (k *sandbox) ledgerLines() string {
	data, _ := os.ReadFile(k.paths.LogFile(kitlog.Claims))
	return string(data)
}

// With claims in shadow_rules, a flagged report goes out as it was, so its
// flags are logged as kept then, never scored against a later report.
func TestAShadowedClaimsFlagIsKept(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	k.verifier("shadow_rules: [claims]\n", claim)
	k.run("verify-claims", handback("a1", claim)).Allowed(t)
	k.run("verify-claims", handback("a1", "## Findings\n\nThe cache lives in the session directory.")).Allowed(t)
	if got := k.ledgerLines(); strings.Count(got, "\n") != 1 || !strings.Contains(got, `"outcome":"kept"`) {
		t.Errorf("claims.jsonl =\n%s\nwant one kept flag", got)
	}
}

// The hook's own run on a subagent's report is scored against the report
// handed back after it.
func TestAFlagFromTheHooksRunIsScoredOnTheNextReport(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ next, outcome string }{
		"cut":    {"## Findings\n\nThe cache lives in the session directory.", "dropped"},
		"resent": {claim, "kept"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			k := newSandbox(t)
			k.verifier("", claim)
			k.run("verify-claims", handback("a1", claim)).Denied(t)
			if got := k.ledgerLines(); got != "" {
				t.Fatalf("logged before the next report:\n%s", got)
			}
			k.run("verify-claims", handback("a1", tc.next)).Allowed(t)
			if got := k.ledgerLines(); !strings.Contains(got, `"source":"hook"`) || !strings.Contains(got, `"outcome":"`+tc.outcome+`"`) {
				t.Errorf("claims.jsonl =\n%s\nwant a %s hook flag", got, tc.outcome)
			}
		})
	}
}

// A confirmed statement citing a file keeps its verdict in a new session,
// as after /clear, while HEAD and the file are unchanged; one citing no
// file is checked again in each session.
func TestAConfirmedVerdictSurvivesANewSession(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	calls := k.verifier("")
	dir := repo(t, filepath.Join(k.home, "proj"))
	testutil.Put(t, dir, "x.go", "package x\n")
	runs := func() int { return len(testutil.Calls(t, calls)) }
	write := func(session, text string) {
		t.Helper()
		p := toolCall("Write", map[string]any{"file_path": filepath.Join(dir, ".claude", "scratch", "explore-"+session+".md"), "content": text})
		p["session_id"], p["cwd"] = session, dir
		k.run("verify-claims", p).Allowed(t)
	}
	const cited = "The loader in `x.go` returns early when the cache is warm."
	for _, step := range []struct {
		session, text, change string
		want                  int
	}{
		{"s1", cited, "", 1},
		{"s2", cited, "", 1},
		{"s3", cited, "edit", 2},
		{"s4", cited, "", 2},
		{"s5", cited, "commit", 3},
		{"s6", "Deploys run at noon because the cron says 12.", "", 4},
		{"s7", "Deploys run at noon because the cron says 12.", "", 5},
	} {
		switch step.change {
		case "edit":
			testutil.Put(t, dir, "x.go", "package x\n\nvar warm bool\n")
		case "commit":
			testutil.Git(t, dir, "commit", "-q", "--allow-empty", "-m", "next")
		}
		write(step.session, step.text)
		if got := runs(); got != step.want {
			t.Fatalf("%s: verifier ran %d times, want %d", step.session, got, step.want)
		}
	}
}

// A flag never leaves its session: the statement is checked again in the
// next one, so an unchecked claim can't pass on an old verdict.
func TestAFlaggedVerdictStaysInItsSession(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	const cited = "The loader in `x.go` returns early when the cache is warm."
	calls := k.verifier("", cited)
	dir := repo(t, filepath.Join(k.home, "proj"))
	testutil.Put(t, dir, "x.go", "package x\n")
	for _, session := range []string{"s1", "s2"} {
		p := toolCall("Write", map[string]any{"file_path": filepath.Join(dir, ".claude", "scratch", "explore-"+session+".md"), "content": cited})
		p["session_id"], p["cwd"] = session, dir
		k.run("verify-claims", p).Denied(t)
	}
	if got := len(testutil.Calls(t, calls)); got != 2 {
		t.Errorf("verifier ran %d times, want once per session", got)
	}
}

// What the verifier never read stays unchecked: the end of a report past
// its size limit goes to it on the next write.
func TestOnlyWhatTheVerifierReadIsRecorded(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	calls := k.verifier("")
	stdin := filepath.Join(filepath.Dir(calls), "stdin")
	testutil.FakeTool(t, filepath.Join(filepath.Dir(calls), "verifier"), calls, fmt.Sprintf("cat >%q\ncat %q", stdin, filepath.Join(filepath.Dir(calls), "answer")))
	var report strings.Builder
	for i := range 1500 {
		fmt.Fprintf(&report, "The page number %d says hello to its reader.\n\n", i)
	}
	const last = "The cache lives in the session directory."
	write := func(text string) result {
		return k.run("verify-claims", toolCall("Write", map[string]any{"file_path": filepath.Join(k.home, "proj", ".claude", "scratch", "explore-x.md"), "content": text}))
	}
	r := write(report.String() + last)
	r.Allowed(t)
	r.Has(t, "left for its next check")
	if strings.Contains(testutil.Read(t, stdin), last) {
		t.Fatal("the whole report was sent, so nothing was cut")
	}
	write(last).Allowed(t)
	if got := testutil.Read(t, stdin); len(testutil.Calls(t, calls)) != 2 || !strings.Contains(got, last) || strings.Contains(got, "number 1 says") {
		t.Errorf("after %d runs, the verifier got:\n%.300s", len(testutil.Calls(t, calls)), got)
	}
}

// The project's ledger keeps only lines the current commit can use.
func TestTheProjectLedgerDropsOldCommits(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	k.verifier("")
	dir := repo(t, filepath.Join(k.home, "proj"))
	testutil.Put(t, dir, "x.go", "package x\n")
	write := func(text string) {
		p := toolCall("Write", map[string]any{"file_path": filepath.Join(dir, ".claude", "scratch", "explore-x.md"), "content": text})
		p["cwd"] = dir
		k.run("verify-claims", p).Allowed(t)
	}
	lines := func() int {
		files, _ := filepath.Glob(filepath.Join(k.paths.CacheDir(), "claims", "*.ledger"))
		if len(files) != 1 {
			t.Fatalf("project ledgers: %q", files)
		}
		return strings.Count(testutil.Read(t, files[0]), "\n")
	}
	write("The loader in `x.go` returns early when the cache is warm.")
	write("The loader in `x.go` reads the file once per run.")
	if got := lines(); got != 2 {
		t.Fatalf("%d lines for one commit, want 2", got)
	}
	testutil.Git(t, dir, "commit", "-q", "--allow-empty", "-m", "next")
	write("The loader in `x.go` closes the file when it ends.")
	if got := lines(); got != 1 {
		t.Errorf("%d lines after a commit, want the new one alone", got)
	}
}

// Hooks that finish together each keep their lines in the project's ledger.
func TestConcurrentRecordsKeepEveryLine(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	testutil.Put(t, root, "x.go", "package x\n")
	l := ledgers{session: filepath.Join(root, "s.ledger"), project: filepath.Join(root, "p.ledger"), root: root, head: "abc"}
	// Enough lines that the writers overlap while each rewrites them.
	testutil.Write(t, l.project, strings.Repeat("old\tconfirmed\tabc\tx.go=0\n", 5000))
	const writers = 8
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range writers {
		wg.Go(func() {
			<-start
			key := fmt.Sprintf("k%d", i)
			l.record(&hook.Hook{}, map[string]string{key: statementConfirmed}, map[string]string{key: "The loader in `x.go` returns early."})
		})
	}
	close(start)
	wg.Wait()
	data := testutil.Read(t, l.project)
	for i := range writers {
		if !strings.Contains(data, fmt.Sprintf("k%d\t", i)) {
			t.Errorf("writer %d's line is lost", i)
		}
	}
}
