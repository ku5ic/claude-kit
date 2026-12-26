package run

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/enforce"
	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/resolve"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// check is a Stop gate of kind running body on files, relative to the root.
func (r *repo) check(label, kind, body string, files ...string) enforce.Gate {
	g := enforce.Gate{Label: label, Kinds: []string{kind}, Dir: r.root, Body: body}
	for _, f := range files {
		g.Files = append(g.Files, filepath.Join(r.root, f))
	}
	return g
}

func (r *repo) stop(gates ...enforce.Gate) Checked {
	return Files(enforce.Plan{Root: r.root, Gates: gates}, nil, r.cache, 5*time.Second, time.Now().Add(time.Minute))
}

func TestAStopPassIsReportedOnly(t *testing.T) {
	t.Parallel()
	r := newRepo(t, "repo")
	out := r.stop(r.check("test", "test", "true"))
	if out.Failed() || !strings.Contains(out.Report(), "PASS test\n") || !strings.HasSuffix(out.Report(), "checks: 1 passed, 0 failed, 0 skipped\n") {
		t.Errorf("%+v", out)
	}
}

// What a compaction may repeat holds no word a check printed, a skip's
// reason included, and stops where the failures' detail starts.
func TestVerdictsHoldNoCheckOutput(t *testing.T) {
	t.Parallel()
	r := newRepo(t, "repo")
	out := r.stop(
		r.check("lint", "lint", "true"),
		r.check("test", "test", "echo 'PASS marker'; echo 'checks: marker'; exit 1"),
		r.check("typecheck", "typecheck", "echo marker; exit 127"),
	)
	has(t, out.Report(), "PASS marker\n", "checks: marker\n", "SKIP typecheck (not installed: marker)\n")
	want := []string{"checks: 1 passed, 1 failed, 1 skipped", "PASS lint", "FAIL test", "SKIP typecheck"}
	if got := Verdicts(out.Report()); !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := Verdicts("no summary\n"); got != nil {
		t.Errorf("a report with no summary gives %q, want none", got)
	}
}

// The receipt leads with the counts, then a line per failure and skip, the
// passes on one line, and the caller's extra lines last, each group apart.
func TestTheReceiptLeadsWithTheCounts(t *testing.T) {
	t.Parallel()
	r := newRepo(t, "repo")
	skipped := r.check("lint (lint-staged: *.ts)", "lint", "")
	skipped.Skip = "eslint not installed"
	out := r.stop(r.check("test (lefthook.yml: test)", "test", "true"), skipped)
	want := "kit stop: 0 failed, 1 skipped, 1 passed\n\n" +
		"  skip  lint (lint-staged: *.ts)  eslint not installed\n" +
		"  pass  test\n\n" +
		"  unchecked  notes.txt"
	if got := out.Receipt.String("unchecked  notes.txt"); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// Passes collapse to their kinds by subproject, and a long skip reason is
// clipped: the report keeps it whole.
func TestTheReceiptFitsPassesOnOneLineAndClipsReasons(t *testing.T) {
	t.Parallel()
	r := newRepo(t, "repo")
	skipped := r.check("types (ci.yml: types) [web]", "types", "")
	skipped.Skip = "rejected (segment " + strings.Repeat("x", 120) + ")"
	out := r.stop(
		r.check("lint (web/package.json: lint) [web]", "lint", "true"),
		r.check("test (web/package.json: test) [web]", "test", "true"),
		r.check("test (api/Makefile: test) [api]", "test", "true"),
		r.check("test (api/Makefile: test-cov) [api]", "test", "true"),
		skipped,
	)
	got := out.Receipt.String()
	has(t, got, "\n  pass  web: lint, test; api: test x2")
	for line := range strings.Lines(got) {
		if n := len([]rune(strings.TrimRight(line, "\n"))); n > 120 {
			t.Errorf("%d-character line: %s", n, line)
		}
	}
	has(t, out.Report(), strings.Repeat("x", 120))
	// The block clips it too; the detail file it points at keeps it whole.
	if n := len([]rune(strings.TrimRight(out.Failures, "\n"))); n > 120 {
		t.Errorf("%d-character skip line in the block: %s", n, out.Failures)
	}
	has(t, out.Detail, strings.Repeat("x", 120))
}

// A block names its failures with their detail, so the receipt beside it
// keeps only the counts and the passes.
func TestAReceiptBesideABlockDropsTheFailures(t *testing.T) {
	t.Parallel()
	r := newRepo(t, "repo")
	out := r.stop(r.check("test (Makefile: test)", "test", "true"), r.check("lint (Makefile: lint)", "lint", "exit 1"))
	if got, want := out.Receipt.PassesOnly().String(), "kit stop: 1 failed, 0 skipped, 1 passed\n\n  pass  test"; got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// An error path inside node_modules keeps the package's own path, not the
// package manager's store prefix.
func TestABlockTrimsTheStorePrefixFromErrorPaths(t *testing.T) {
	t.Parallel()
	r := newRepo(t, "repo")
	out := r.stop(r.check("typecheck", "typecheck",
		"echo 'node_modules/.pnpm/next@16.4.6_react@19/node_modules/next/dist/a.d.ts(2,67): error TS2304'; echo 'web/node_modules/zod/b.d.ts(1,1): error'; exit 1"))
	has(t, out.Failures, "      next/dist/a.d.ts(2,67): error TS2304\n", "      zod/b.d.ts(1,1): error\n")
}

func TestAFailingTestBlocksWithItsBinaryThenItsOutputTail(t *testing.T) {
	t.Parallel()
	r := newRepo(t, "repo")
	bin := filepath.Join(r.root, "node_modules", ".bin", "vitest")
	testutil.FakeTool(t, bin, filepath.Join(r.aside, "calls"), "seq 1 40; exit 1")
	g := r.check("test", "test", "vitest related {files}", "a.ts")
	g.Bins = []resolve.Resolution{{Path: bin, Source: resolve.Local}}
	r.write("a.ts", "")
	out := r.stop(g)
	has(t, out.Detail, "FAIL test\n  cmd: vitest related a.ts\n  bin: "+bin+" (local)\n11\n", "\n40\n")
	lacks(t, out.Detail, "\n10\n")
	// The block shows the first lines and points at the rest.
	if want := "FAIL  test\n      11\n      12\n      13\n      +27 more lines\n"; out.Failures != want {
		t.Errorf("failures:\n%s\nwant:\n%s", out.Failures, want)
	}
	has(t, out.Report(), "checks: 0 passed, 1 failed, 0 skipped")
	if !out.Failed() {
		t.Error("didn't block")
	}
}

// a.sh is committed as three lines; the lint stub reports lines 1 and 3.
func TestALintFailsOnlyOnFindingsOnChangedLines(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, change, out string
		has, lacks        []string
		failed            bool
	}{
		{"a finding on a changed line blocks; one on an unchanged line doesn't", "one\ntwo\nTHREE\n", "a.sh:1:1: old\na.sh:3:1: new",
			[]string{"FAIL lint\n", "a.sh:3:1: new", "(1 more on unchanged lines don't block)"}, []string{"a.sh:1:1: old"}, true},
		{"findings only on unchanged lines pass, and say so", "one\ntwo\nthree\nfour\n", "a.sh:1:1: old",
			[]string{"PASS lint (1 finding on unchanged lines)"}, nil, false},
		{"a failure no finding can be read from blocks with its output", "one\ntwo\nTHREE\n", "lint crashed: config not found",
			[]string{"FAIL lint\n", "lint crashed: config not found"}, nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := newRepo(t, "repo")
			r.write("a.sh", "one\ntwo\nthree\n")
			r.commit()
			r.write("a.sh", tt.change)
			testutil.Put(t, r.aside, "out", tt.out+"\n")
			out := r.stop(r.check("lint", "lint", "cat "+filepath.Join(r.aside, "out")+"; exit 1", "a.sh"))
			has(t, out.Report()+out.Failures, tt.has...)
			lacks(t, out.Failures, tt.lacks...)
			if out.Failed() != tt.failed {
				t.Errorf("failed = %v", out.Failed())
			}
		})
	}
}

func TestEveryLineOfAFileHEADDoesntHaveCounts(t *testing.T) {
	t.Parallel()
	r := newRepo(t, "repo")
	r.commit()
	r.write("new.sh", "one\n")
	out := r.stop(r.check("lint", "lint", "echo 'new.sh:1:1: finding'; exit 1", "new.sh"))
	has(t, out.Failures, "FAIL  lint\n", "new.sh:1:1: finding")
}

func TestASkippedCheckIsNamedInTheBlock(t *testing.T) {
	t.Parallel()
	r := newRepo(t, "repo")
	out := r.stop(r.check("typecheck", "typecheck", "no-such-tsc --noEmit"), r.check("test", "test", "echo broken; exit 1"))
	has(t, out.Failures, "skip  typecheck  not installed: ", "no-such-tsc: command not found\n", "FAIL  test\n")
	has(t, out.Report(), "checks: 0 passed, 1 failed, 1 skipped")
}

// A gate disabled_checks turned off leaves nothing unchecked, so a Stop
// pass with one is still a whole pass; one that wasn't installed isn't.
func TestASettledSkipLeavesAStopUncheckedFree(t *testing.T) {
	t.Parallel()
	r := newRepo(t, "repo")
	disabled := r.check("lint", "lint", "true")
	disabled.Skip = "disabled_checks"
	if out := r.stop(disabled, r.check("test", "test", "true")); out.Result.Skip != 1 || out.Result.Unchecked != 0 {
		t.Errorf("disabled: %+v, want 1 skip and 0 unchecked", out.Result)
	}
	if out := r.stop(r.check("typecheck", "typecheck", "no-such-tsc --noEmit")); out.Result.Unchecked != 1 {
		t.Errorf("not installed: %+v, want 1 unchecked", out.Result)
	}
}

func TestAHungCheckTimesOutAsASkipWithItsChildren(t *testing.T) {
	t.Parallel()
	r := newRepo(t, "repo")
	pid := filepath.Join(r.aside, "pid")
	g := r.check("test", "test", "sleep 60 & echo $! > "+pid+"; wait")
	out := Files(enforce.Plan{Root: r.root, Gates: []enforce.Gate{g}}, nil, r.cache, time.Second, time.Now().Add(time.Minute))
	has(t, out.Report(), "SKIP test (timed out after 1s)")
	n, err := strconv.Atoi(strings.TrimSpace(testutil.Read(t, pid)))
	if err != nil {
		t.Fatal(err)
	}
	// The kill lands as the group dies; give it a moment.
	for range 50 {
		if syscall.Kill(n, 0) != nil {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Errorf("the check's child %d outlived it", n)
}

// Each check waits for the other's marker: they pass only side by side.
func TestChecksRunInParallel(t *testing.T) {
	t.Parallel()
	r := newRepo(t, "repo")
	wait := func(mine, theirs string) string {
		return fmt.Sprintf("touch %s; for i in $(seq 100); do [ -e %s ] && exit 0; sleep 0.05; done; exit 1", filepath.Join(r.aside, mine), filepath.Join(r.aside, theirs))
	}
	out := r.stop(r.check("a", "test", wait("a", "b")), r.check("b", "test", wait("b", "a")))
	has(t, out.Report(), "PASS a\n", "PASS b\n")
}

// More gates than CPUs: each counts the gates running beside it, and none
// sees more than a CPU's worth.
func TestChecksRunAtMostOnePerCPU(t *testing.T) {
	t.Parallel()
	r := newRepo(t, "repo")
	running := filepath.Join(r.aside, "running")
	testutil.Mkdir(t, running)
	var gates []enforce.Gate
	for i := range runtime.NumCPU() + 1 {
		me := filepath.Join(running, strconv.Itoa(i))
		count := filepath.Join(r.aside, "count-"+strconv.Itoa(i))
		gates = append(gates, r.check(strconv.Itoa(i), "test", fmt.Sprintf("touch %s; sleep 0.3; ls %s | wc -l > %s; rm %s", me, running, count, me)))
	}
	r.stop(gates...)
	for i := range gates {
		data, err := os.ReadFile(filepath.Join(r.aside, "count-"+strconv.Itoa(i)))
		if err != nil {
			t.Fatal(err)
		}
		if n, _ := strconv.Atoi(strings.TrimSpace(string(data))); n > runtime.NumCPU() {
			t.Errorf("gate %d saw %d running, want at most %d", i, n, runtime.NumCPU())
		}
	}
}

// The batch shares one deadline, the Stop hook's: a gate gets what's left
// of it, and one that starts past it is skipped.
func TestChecksStopAtTheBatchDeadline(t *testing.T) {
	t.Parallel()
	r := newRepo(t, "repo")
	plan := enforce.Plan{Root: r.root, Gates: []enforce.Gate{r.check("slow", "test", "sleep 30")}}
	start := time.Now()
	// Seconds to spare for the snapshot before the gate under a loaded -race
	// run, and far short of both the gate's timeout and its sleep.
	out := Files(plan, nil, r.cache, time.Minute, start.Add(5*time.Second))
	if took := time.Since(start); took > 15*time.Second {
		t.Errorf("took %s, past the deadline", took)
	}
	has(t, out.Report(), "SKIP slow (timed out after ")
	has(t, Files(plan, nil, r.cache, 5*time.Second, start).Report(), "SKIP slow (no time left in the hook's budget)")
}

func TestACheckThatChangesFilesBlocksAndIsMarked(t *testing.T) {
	t.Parallel()
	r := newRepo(t, "repo")
	r.write("a.ts", "let x\n")
	r.write("b.ts", "let y\n")
	out := r.stop(r.check("lint", "lint", "echo fixed > a.ts", "a.ts"), r.check("test", "test", "true", "b.ts"))
	// The gate that changed a file counts once, as its FAIL, as in the full
	// gate.
	has(t, out.Detail, "FAIL lint\n  cmd: echo fixed > a.ts\n  changed: a.ts; it won't run again until kit gates reset, and kit gates reset --restore puts them back\n")
	has(t, out.Failures, "FAIL  lint\n      changed: a.ts;")
	has(t, out.Report(), "PASS test\n", "checks: 1 passed, 1 failed, 0 skipped\n")
	lacks(t, out.Report(), "PASS lint")
	if !out.Failed() {
		t.Error("didn't block")
	}
	marks := enforce.Marks(r.cache, r.root)
	if len(marks) != 1 {
		t.Fatalf("marks = %+v, want only the check that checked a.ts", marks)
	}
	for _, m := range marks {
		if m.Label != "lint" || !strings.HasPrefix(m.Ref, refPrefix) {
			t.Errorf("mark = %+v", m)
		}
		if _, _, err := Restore(r.root, m); err != nil {
			t.Fatal(err)
		}
	}
	if data, _ := os.ReadFile(filepath.Join(r.root, "a.ts")); string(data) != "let x\n" {
		t.Errorf("a.ts = %q after restore", data)
	}
}

// What a repo's own filter covers may be a secret, so a restore point holds no
// copy of it: a check that changes one is still named, and a restore says it
// can't put it back. a.nb is staged, so the index holds it filtered; b.nb was
// never added.
func TestARestoreLeavesWhatAFilterCovers(t *testing.T) {
	t.Parallel()
	r := newRepo(t, "repo")
	testutil.Git(t, r.root, "config", "filter.strip.clean", "sed /output/d")
	testutil.Git(t, r.root, "config", "filter.strip.smudge", "cat")
	const body = "code\noutput\n"
	r.write(".gitattributes", "*.nb filter=strip\n")
	r.write("a.nb", body)
	r.commit()
	r.write("b.nb", body)
	past := time.Now().Add(-time.Hour)
	for _, name := range []string{"a.nb", "b.nb"} {
		if err := os.Chtimes(filepath.Join(r.root, name), past, past); err != nil {
			t.Fatal(err)
		}
	}
	testutil.Git(t, r.root, "update-index", "-q", "--refresh")
	out := r.stop(r.check("lint", "lint", "echo fixed | tee a.nb > b.nb", "a.nb", "b.nb"))
	has(t, out.Detail, "changed: a.nb, b.nb;")
	marks := enforce.Marks(r.cache, r.root)
	if len(marks) == 0 {
		t.Fatal("no mark")
	}
	for _, m := range marks {
		restored, withheld, err := Restore(r.root, m)
		if err != nil || len(restored) != 0 || !slices.Equal(withheld, []string{"a.nb", "b.nb"}) {
			t.Errorf("restored %q, withheld %q, %v", restored, withheld, err)
		}
		for _, name := range withheld {
			if got := testutil.Read(t, filepath.Join(r.root, name)); got != "fixed\n" {
				t.Errorf("%s = %q after restore, want it left as it is", name, got)
			}
			if held, _ := git.Line(r.root, "cat-file", "blob", m.Ref+":"+name); strings.Contains(held, "code") {
				t.Errorf("the restore point holds %s", name)
			}
		}
	}
}

func TestRestorePointsRunNoProgramTheRepoNames(t *testing.T) {
	dir, ran := testutil.HostileRepo(t)
	now := time.Now()
	testutil.Put(t, dir, "plain.md", "dirty\n")
	tree, err := git.RawSnapshot(dir)
	if err != nil {
		t.Fatal(err)
	}
	m := enforce.Mark{Paths: []string{"a.txt", "plain.md"}, Ref: keep(dir, tree, now)}
	if m.Ref == "" || keep(dir, tree, now.Add(-31*24*time.Hour)) == "" {
		t.Fatal("no restore point")
	}
	testutil.Put(t, dir, "a.txt", "fixed\n")
	testutil.Put(t, dir, "plain.md", "fixed\n")
	if _, _, err := Restore(dir, m); err != nil {
		t.Fatal(err)
	}
	if got := testutil.Read(t, filepath.Join(dir, "plain.md")); got != "dirty\n" {
		t.Errorf("plain.md = %q after restore", got)
	}
	PruneRestorePoints(dir, now)
	if got := ran(); got != "" {
		t.Errorf("ran %s", got)
	}
}

func TestRestoreSaysWhenThePointIsGone(t *testing.T) {
	t.Parallel()
	r := newRepo(t, "repo")
	for _, ref := range []string{"", refPrefix + "1"} {
		if _, _, err := Restore(r.root, enforce.Mark{Paths: []string{"a.ts"}, Ref: ref}); !errors.Is(err, ErrNoRestorePoint) {
			t.Errorf("ref %q: %v, want ErrNoRestorePoint", ref, err)
		}
	}
}

// As in the full gate, a Stop check whose mark can't be saved says so.
func TestACheckWhoseMarkCantBeSavedSaysSo(t *testing.T) {
	t.Parallel()
	r := newRepo(t, "repo")
	r.write("a.ts", "let x\n")
	testutil.Put(t, filepath.Dir(r.cache), filepath.Base(r.cache), "a file where the cache dir goes")
	out := r.stop(r.check("lint", "lint", "echo fixed > a.ts", "a.ts"))
	has(t, out.Detail, "  changed: a.ts; its mark couldn't be saved, so it runs again next time: ")
	lacks(t, out.Detail, "it won't run again")
}

// A gate whose every failure line it prints also shows in its run on the
// git base failed before the branch, so it doesn't block. Timings and the
// tree's path are left out of the match; any other difference blocks.
func TestAFailureTheBaseHasTooDoesntBlock(t *testing.T) {
	t.Parallel()
	const old, fresh = "echo '--- FAIL: TestOld (0.0%ss)'; exit 1\n", "echo '--- FAIL: TestNew (0.01s)'; exit 1\n"
	for _, tc := range []struct {
		name, base, branch string
		blocks             bool
	}{
		{"the same failure on base", fmt.Sprintf(old, "1"), fmt.Sprintf(old, "9"), false},
		{"a failure only the branch has", "exit 0\n", fresh, true},
		{"a different failure on base", fmt.Sprintf(old, "1"), fresh, true},
		{"output naming no failure", "echo boom; exit 1\n", "echo boom; exit 1\n", true},
		{
			"only a summary line shared",
			"echo '--- FAIL: TestOld'; echo 'make: *** [test] Error 1'; exit 1\n",
			"echo 'TestNew: want 2, got 3'; echo 'make: *** [test] Error 1'; exit 1\n",
			true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := newRepo(t, "repo")
			r.write("check.sh", tc.base)
			r.commit()
			sha, err := git.Line(r.root, "rev-parse", "HEAD")
			if err != nil {
				t.Fatal(err)
			}
			r.write("check.sh", tc.branch)
			plan := enforce.Plan{Root: r.root, Gates: []enforce.Gate{r.check("test", "test", "bash check.sh")}}
			out := Files(plan, func() *Base { return &Base{Root: r.root, SHA: sha, CacheDir: r.cache} }, r.cache, 5*time.Second, time.Now().Add(time.Minute))
			if out.Failed() != tc.blocks {
				t.Errorf("failed = %v, want %v:\n%s", out.Failed(), tc.blocks, out.Report())
			}
			if !tc.blocks {
				has(t, out.Report(), "fails on the git base too")
			}
		})
	}
}
