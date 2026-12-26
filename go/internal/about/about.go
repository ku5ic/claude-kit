// Package about is kit about: one short answer on what a file is, who uses
// it, which tests reach it, what changes with it, and which ADRs cite it.
// The numbers are codegraph's and adr's; this package caps and prints them.
package about

import (
	"bytes"
	"fmt"
	"io"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/ku5ic/claude-kit/go/internal/adr"
	"github.com/ku5ic/claude-kit/go/internal/codegraph"
	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/layout"
	"github.com/ku5ic/claude-kit/go/internal/project"
)

// The most rows each list prints.
const (
	maxUsers    = 6
	maxTests    = 6
	maxPartners = 5
	maxADRs     = 3
)

// Run is `kit about <file>`. A part that can't be read says why in its
// place, and the rest still print.
func Run(cfg *config.Config, args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 || strings.HasPrefix(args[0], "-") {
		fmt.Fprintln(stderr, "usage: kit about <file>")
		return 2
	}
	root, rel, err := git.Locate(args[0])
	if err != nil {
		fmt.Fprintf(stderr, "kit about: %v\n", err)
		return 2
	}
	f := file{cfg: cfg, root: root, rel: rel}
	parts := []func(io.Writer){f.standing, f.users, f.partners, f.adrs}
	texts := make([]bytes.Buffer, len(parts))
	var wg sync.WaitGroup
	for i, part := range parts {
		wg.Go(func() { part(&texts[i]) })
	}
	wg.Wait()
	fmt.Fprintln(stdout, layout.Path(rel))
	for i := range texts {
		if _, err := texts[i].WriteTo(stdout); err != nil {
			return 1
		}
	}
	return 0
}

// file is the file asked about, by its path from its repo's root.
type file struct {
	cfg       *config.Config
	root, rel string
}

// standing prints the file's size, complexity, and history.
func (f file) standing(w io.Writer) {
	var notes bytes.Buffer
	s, ok, err := codegraph.StandingOf(f.root, f.rel, f.cfg.SkipDirs, f.cfg.LockfileGlobs, &notes)
	switch {
	case err != nil:
		fmt.Fprintln(w, "size: not known,", err)
		return
	case !ok:
		fmt.Fprintln(w, "size: not measured, since git ignores it, it's a link, or it's in a skipped folder")
		return
	}
	line := fmt.Sprintf("size: %s, %s", s.Kind, count(s.Lines, "line"))
	if s.Complexity >= 0 {
		line += fmt.Sprintf(", complexity %d", s.Complexity)
	}
	if s.Commits >= 0 {
		line += fmt.Sprintf("\nhistory: %s in 12 months, %d of them fixes", count(s.Commits, "commit"), s.Fixes)
	}
	if s.Rank > 0 {
		line += fmt.Sprintf(", rank %d of %d by complexity times commits", s.Rank, s.Ranked)
	}
	fmt.Fprintln(w, line)
	fmt.Fprint(w, notes.String())
}

// users prints who imports the file, and the tests that reach it.
func (f file) users(w io.Writer) {
	if !codegraph.Scans(f.rel) {
		fmt.Fprintf(w, "used by: not known, no import scanner for %s\n", path.Base(f.rel))
		return
	}
	var notes bytes.Buffer
	uses, tests, err := codegraph.Reach(f.root, f.rel, f.cfg.SkipDirs, f.cfg.IsTest, &notes)
	if err != nil {
		fmt.Fprintln(w, "used by: not known,", err)
		return
	}
	var source []string
	for _, i := range uses.Importers {
		if !f.cfg.IsTest(i.File) {
			source = append(source, strings.TrimSpace(fmt.Sprintf("%s:%d %s", layout.Path(i.File), i.Line, i.Label)))
		}
	}
	list(w, "used by", count(len(source), "file")+", tests aside", source, maxUsers)
	where, noun := tests, "test file"
	if path.Ext(f.rel) == ".go" { // go test takes packages
		where, noun = folders(tests), "package"
	}
	rows := make([]string, len(where))
	for i, at := range where {
		rows[i] = layout.Path(at)
	}
	list(w, "tests that reach it", count(len(where), noun), rows, maxTests)
	if uses.Unresolvable {
		fmt.Fprintln(w, "  some imports in this repo take a variable, so either list may lack a file")
	}
	fmt.Fprint(w, notes.String())
}

// folders is each file's folder, once, in order.
func folders(files []string) []string {
	var out []string
	for _, f := range files {
		if dir := path.Dir(f); !slices.Contains(out, dir) {
			out = append(out, dir)
		}
	}
	return out
}

// partners prints the files that change with this one.
func (f file) partners(w io.Writer) {
	partners, err := codegraph.Partners(f.root, f.rel, f.cfg.SkipDirs)
	if err != nil {
		fmt.Fprintln(w, "changes with: not known,", err)
		return
	}
	rows := make([]string, len(partners))
	for i, p := range partners {
		rows[i] = fmt.Sprintf("%s, %d commits, degree %.2f", layout.Path(p.File), p.Shared, p.Degree)
	}
	list(w, "changes with", count(len(rows), "file")+" of other folders, tests and docs not counted", rows, maxPartners)
}

// adrs prints the accepted ADRs that cite the file.
func (f file) adrs(w io.Writer) {
	full := filepath.Join(f.root, f.rel)
	root, _ := project.Root(filepath.Dir(full))
	dir := adr.Dir(root)
	if dir == "" {
		fmt.Fprintln(w, "decided in: no ADR folder")
		return
	}
	var rows []string
	for _, a := range adr.Accepted(dir) {
		if a.Cites(filepath.ToSlash(fsx.Rel(root, full))) {
			rows = append(rows, layout.Path(fsx.Rel(root, a.Path)))
		}
	}
	list(w, "decided in", count(len(rows), "accepted ADR"), rows, maxADRs)
}

// list prints a heading, how many, and the first limit rows.
func list(w io.Writer, heading, how string, rows []string, limit int) {
	fmt.Fprintf(w, "%s: %s\n", heading, how)
	for _, r := range rows[:min(len(rows), limit)] {
		fmt.Fprintln(w, " ", r)
	}
	if more := len(rows) - limit; more > 0 {
		fmt.Fprintf(w, "  ... %d more\n", more)
	}
}

// count is n and noun, plural unless n is 1.
func count(n int, noun string) string {
	if n != 1 {
		noun += "s"
	}
	return fmt.Sprintf("%d %s", n, noun)
}
