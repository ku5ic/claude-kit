package run

import (
	"fmt"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/enforce"
	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/proc"
)

// Checked is one Stop run: a line per gate for kit explain stop, the short
// failure lines a block shows and the full detail behind them, the counts,
// and the receipt for the user.
type Checked struct {
	Failures, Detail string
	Result           Result
	Receipt          Receipt
	lines, summary   string
}

// Failed is true when a gate failed.
func (c Checked) Failed() bool { return c.Result.Fail > 0 }

// Report is every gate's line, then the summary, then each failure's and
// skip's full detail.
func (c Checked) Report() string { return c.lines + c.summary + c.Detail }

// Verdicts is a Report's summary, then its gates' lines, with nothing a
// check printed; none when the report has no summary.
func Verdicts(report string) []string {
	lines := strings.Split(report, "\n")
	end := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, summaryPrefix) })
	if end < 0 {
		return nil
	}
	return append([]string{lines[end]}, lines[:end]...)
}

// Files runs p's gates, the Stop hook's checks of the turn's edits, one per
// CPU at a time so they don't starve each other into timeouts, each killed
// with its children once timeout passes or the batch's deadline does,
// whichever is first. A gate of a lint-like kind fails only on findings on
// lines changed since HEAD in the files it checked; any other on any
// failure, unless the Base base returns, nil for none, shows the same
// failure lines. A snapshot around the
// batch catches a gate that changed files:
// the block names them, and the gates that checked them are marked so they
// never run again.
func Files(p enforce.Plan, base func() *Base, cacheDir string, timeout time.Duration, deadline time.Time) Checked {
	before, _ := git.RawSnapshot(p.Root)
	results := make([]outcome, len(p.Gates))
	var wg sync.WaitGroup
	slots := make(chan struct{}, runtime.NumCPU())
	for i, g := range p.Gates {
		if g.Skip == "" {
			wg.Go(func() {
				slots <- struct{}{}
				defer func() { <-slots }()
				defer proc.Recover(func(any) { results[i] = outcome{crashed: true} })
				left, ok := limit(timeout, deadline)
				if !ok {
					results[i] = outcome{outOfTime: true}
					return
				}
				results[i] = execute(command(g, g.Command(), left))
				results[i].limit = left
			})
		}
	}
	wg.Wait()
	var suspects map[int]error
	var changed []string
	if before != "" {
		if after, err := git.RawSnapshot(p.Root); err == nil && after != before {
			suspects, changed = mutators(p, before, after, cacheDir)
		}
	}
	var report, failures, detail strings.Builder
	t := tally{reporter: reporter{plan: p, report: &report, failures: &failures, detail: &detail}, lines: sync.OnceValue(func() git.ChangedLines { return git.LinesChanged(p.Root, "HEAD", edited(p.Gates)) }), base: base, timeout: timeout, deadline: deadline}
	for i, g := range p.Gates {
		markErr, suspect := suspects[i]
		if !suspect {
			t.record(g, results[i])
			continue
		}
		// A gate that changed files fails as that.
		detail := changedLine(changed, markErr)
		if results[i].err != nil {
			detail += tail(results[i].out)
		}
		t.fail(g, detail)
	}
	return Checked{Failures: failures.String(), Detail: detail.String(), Result: t.res, Receipt: t.receipt("stop"), lines: report.String(), summary: t.res.String() + "\n"}
}

// tally builds a Stop run's report and block message.
type tally struct {
	reporter
	lines func() git.ChangedLines
	// base, when set, gives the git base a failed gate reruns on.
	base     func() *Base
	timeout  time.Duration
	deadline time.Time
}

func (t *tally) record(g enforce.Gate, o outcome) {
	switch {
	case g.Settled():
		t.skipped(g.Label, g.Skip)
	case g.Skip != "":
		t.skip(g.Label, g.Skip)
	case o.crashed:
		t.skip(g.Label, "crashed; failing open")
	case o.outOfTime:
		t.cut(g.Label)
	case o.timedOut:
		t.skip(g.Label, fmt.Sprintf("timed out after %s", o.limit.Round(100*time.Millisecond)))
	case o.notFound():
		t.skip(g.Label, "not installed: "+lastLine(o.out))
	case o.err == nil:
		t.pass(g.Label, "")
	case g.LintLike():
		t.findings(g, o)
	case t.onBase(g, o):
		t.pass(g.Label, "fails on the git base too")
	default:
		t.fail(g, tail(o.out))
	}
}

// onBase is whether a failed gate's failure lines all show in its run on
// the git base, in the time the batch has left.
func (t *tally) onBase(g enforce.Gate, o outcome) bool {
	left, ok := limit(t.timeout, t.deadline)
	if t.base == nil || !ok {
		return false
	}
	b := t.base()
	return b != nil && b.hasAll(g, o.out, left)
}

// findings judges a failed lint-like gate by what it found: a finding on a
// changed line of a file it checked fails it, the rest are old; output with
// no finding in it fails it whole.
func (t *tally) findings(g enforce.Gate, o outcome) {
	found := Findings(o.out, g.Dir)
	if len(found) == 0 {
		t.fail(g, tail(o.out))
		return
	}
	blocked := blocking(found, func(f Finding) bool { return slices.Contains(g.Files, f.File) && t.lines().Touches(f.File, f.Line) })
	old := len(found) - len(blocked)
	switch {
	case len(blocked) == 0:
		t.pass(g.Label, unchanged(old))
	case old > 0:
		t.fail(g, head(strings.Join(blocked, "\n"))+fmt.Sprintf("(%d more on unchanged lines don't block)\n", old))
	default:
		t.fail(g, head(strings.Join(blocked, "\n")))
	}
}

// mutators are the gates of a batch that changed files, by index: those
// that checked a changed file, or, when none did, every gate that ran. Each
// is marked, the snapshot before the batch its restore point, and holds the
// error its mark couldn't be saved with, else nil; changed is the files.
func mutators(p enforce.Plan, before, after, cacheDir string) (suspects map[int]error, changed []string) {
	changed, _ = git.TreeDiff(p.Root, before, after)
	if len(changed) == 0 {
		return nil, nil
	}
	suspects, ran := map[int]error{}, map[int]error{}
	for i, g := range p.Gates {
		if g.Skip != "" {
			continue
		}
		ran[i] = nil
		if slices.ContainsFunc(changed, func(path string) bool { return slices.Contains(g.Files, p.Root+"/"+path) }) {
			suspects[i] = nil
		}
	}
	if len(suspects) == 0 {
		suspects = ran
	}
	ref := keep(p.Root, before, time.Now())
	for i := range suspects {
		g := p.Gates[i]
		suspects[i] = enforce.AddMark(cacheDir, p.Root, g, enforce.Mark{Label: g.Label, Paths: changed, Ref: ref})
	}
	return suspects, changed
}

// edited is every file p's gates check.
func edited(gates []enforce.Gate) []string {
	var files []string
	for _, g := range gates {
		for _, f := range g.Files {
			if !slices.Contains(files, f) {
				files = append(files, f)
			}
		}
	}
	return files
}

// tail is out's last maxOutputLines lines: linters print findings and the
// summary last, after preambles.
func tail(out string) string {
	if out = strings.TrimRight(out, "\n"); out == "" {
		return ""
	}
	lines := strings.Split(out, "\n")
	return strings.Join(lines[max(0, len(lines)-maxOutputLines):], "\n") + "\n"
}
