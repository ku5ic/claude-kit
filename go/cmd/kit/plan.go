package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/kitcmd"
	"github.com/ku5ic/claude-kit/go/internal/layout"
	"github.com/ku5ic/claude-kit/go/internal/planfile"
	"github.com/ku5ic/claude-kit/go/internal/project"
)

// maxOpenPlans is how many other open plans cmdPlan names.
const maxOpenPlans = 3

// cmdPlan prints the next open step of the plan args[0], else of the
// project's newest open plan, and names its other open ones.
func cmdPlan(e *env, args []string) int {
	if len(args) > 1 || len(args) == 1 && strings.HasPrefix(args[0], "-") {
		fmt.Fprint(e.stderr, "usage:\n"+kitcmd.UsageOf("plan"))
		return 2
	}
	if len(args) == 1 {
		return printPlan(e, fsx.Abs(e.cwd, args[0]))
	}
	// The folder every project shares isn't read, since its newest plan may be
	// another project's.
	dir := project.PlanDir(e.paths, e.cwd)
	if !fsx.IsDir(dir) || fsx.SameDir(dir, e.paths.PlansHome()) {
		root, _ := project.Root(e.cwd)
		fmt.Fprintf(e.stderr, "kit plan: no plans folder of its own in %s; name the plan's file\n", root)
		return 1
	}
	plans := planfile.OpenPlans(dir)
	if len(plans) == 0 {
		fmt.Fprintln(e.stdout, "no plan in", dir, "has an open step")
		return 0
	}
	code := printPlan(e, plans[0])
	if len(plans) > 1 {
		printOthers(e.stdout, plans[1:])
	}
	return code
}

// printPlan prints where the plan at file stands.
func printPlan(e *env, file string) int {
	plan, err := fsx.ReadRegular(file)
	if err != nil {
		fmt.Fprintln(e.stderr, "kit plan:", err)
		return 1
	}
	fmt.Fprintln(e.stdout, layout.Path(file))
	p, open := planfile.Next(plan)
	switch {
	case open:
		where := ""
		if p.Heading != "" {
			where = fmt.Sprintf(", under %q", p.Heading)
		}
		fmt.Fprintf(e.stdout, "step %d of %d, at line %d%s; %d left\n\n%s\n", p.N, p.Total, p.Line, where, p.Open, layout.Printable(p.Step))
	case p.Total > 0:
		fmt.Fprintf(e.stdout, "no step is open; all %d are ticked\n", p.Total)
	default:
		fmt.Fprintln(e.stdout, "no step is open; the plan has no checklist")
	}
	return 0
}

// printOthers names the first maxOpenPlans of plans.
func printOthers(w io.Writer, plans []string) {
	fmt.Fprintln(w, "\nalso open:")
	for _, plan := range plans[:min(len(plans), maxOpenPlans)] {
		fmt.Fprintln(w, " ", layout.Path(plan))
	}
	if more := len(plans) - maxOpenPlans; more > 0 {
		fmt.Fprintf(w, "  ... %d more\n", more)
	}
}
