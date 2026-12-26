// Package sessions is kit sessions: the records of past Claude Code sessions
// that match a pattern, each cut short, since one record can hold megabytes.
package sessions

import (
	"bytes"
	"cmp"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/layout"
)

// maxRows is how many matches Run prints, the newest.
const maxRows = 20

const usage = "usage: kit sessions <pattern> [--since days] [--tool name] [--all]"

// query is what a search asks for.
type query struct {
	pattern *regexp.Regexp
	literal []byte    // what every matching record's line holds, nil for unknown
	since   time.Time // zero for any time
	tool    string    // "" for any record
	all     bool      // every project's sessions
}

// Run is `kit sessions`, for the project at root, "" for none, with Claude
// Code's config in claudeDir.
func Run(claudeDir, root string, now time.Time, args []string, stdout, stderr io.Writer) int {
	q, err := parseArgs(args, now)
	if err != nil {
		fmt.Fprintln(stderr, "kit sessions:", err)
		return 2
	}
	found := sessionsOf(claudeDir, root, q.all)
	if len(found) == 0 {
		why := "no sessions for " + root + "; --all searches every project's"
		if q.all {
			why = "no sessions under " + filepath.Join(claudeDir, "projects")
		} else if root == "" {
			why = "no project here; --all searches every project's sessions"
		}
		fmt.Fprintln(stderr, "kit sessions:", why)
		return 1
	}
	matches, failed := searchAll(found, q)
	for _, err := range failed {
		fmt.Fprintln(stderr, "kit sessions: not read:", err)
	}
	report(stdout, matches, len(found))
	return 0
}

func parseArgs(args []string, now time.Time) (query, error) {
	var q query
	var patterns []string
	misused := fmt.Errorf("%s", usage)
	for i := 0; i < len(args); i++ {
		switch arg := args[i]; {
		case arg == "--":
			patterns = append(patterns, args[i+1:]...)
			i = len(args)
		case arg == "--all":
			q.all = true
		case arg == "--tool" && i+1 < len(args):
			i++
			q.tool = args[i]
		case arg == "--since" && i+1 < len(args):
			i++
			days, err := strconv.Atoi(args[i])
			if err != nil || days <= 0 {
				return q, fmt.Errorf("--since takes a number of days, got %q", args[i])
			}
			q.since = now.AddDate(0, 0, -days)
		case strings.HasPrefix(arg, "--"):
			return q, misused
		default:
			patterns = append(patterns, arg)
		}
	}
	if len(patterns) != 1 || patterns[0] == "" {
		return q, misused
	}
	pattern, err := regexp.Compile(patterns[0])
	if err != nil {
		return q, err
	}
	q.pattern, q.literal = pattern, []byte(literalOf(patterns[0]))
	return q, nil
}

// session is one session's transcripts, its own first, then its subagents'.
type session []string

// sessionsOf is each session of the project at root, or of every project.
func sessionsOf(claudeDir, root string, all bool) []session {
	projects := filepath.Join(claudeDir, "projects")
	folders, _ := os.ReadDir(projects)
	name := folderName(root)
	var out []session
	for _, folder := range folders {
		// A session started below root has a longer name, as has another
		// project's beside it, so ofProject settles it.
		if !folder.IsDir() || !all && folder.Name() != name && !strings.HasPrefix(folder.Name(), name[:min(len(name), maxName)]+"-") {
			continue
		}
		dir := filepath.Join(projects, folder.Name())
		files, _ := os.ReadDir(dir)
		for _, file := range files {
			main := filepath.Join(dir, file.Name())
			if filepath.Ext(main) == ".jsonl" && file.Type().IsRegular() && (all || ofProject(main, root)) {
				out = append(out, append(session{main}, agentsOf(main)...))
			}
		}
	}
	return out
}

// maxName is where Claude Code cuts a project folder's name, ending it in a
// hash of the path instead.
const maxName = 200

var notAlphanumeric = regexp.MustCompile(`[^A-Za-z0-9]`)

// folderName is the folder Claude Code keeps the sessions of root in, before
// any cut.
func folderName(root string) string { return notAlphanumeric.ReplaceAllString(root, "-") }

// ofProject is whether the session started in root or below it, by the
// directory its records name. One started in the project's scratch folder is
// a trial, not work on the project, and a repo below root is its own project. A
// linked worktree's .git is a file.
func ofProject(main, root string) bool {
	cwd := startedIn(main)
	if cwd == "" || root == "" || !fsx.Within(root, cwd) || fsx.Within(filepath.Join(root, ".claude", "scratch"), cwd) {
		return false
	}
	dotGit := fsx.FindUp(cwd, root, ".git")
	return filepath.Dir(dotGit) == root || !fsx.IsDir(dotGit)
}

// agentsOf is the transcripts of main's subagents, at any depth.
func agentsOf(main string) []string {
	var out []string
	_ = filepath.WalkDir(filepath.Join(strings.TrimSuffix(main, ".jsonl"), "subagents"), func(path string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() && filepath.Ext(path) == ".jsonl" && strings.HasPrefix(d.Name(), "agent-") {
			out = append(out, path)
		}
		return nil
	})
	return out
}

// result is the matches in one session, and why a transcript wasn't read.
type result struct {
	matches []match
	failed  []error
}

// searchAll is every match in found, newest first.
func searchAll(found []session, q query) (matches []match, failed []error) {
	var files []string
	for _, s := range found {
		files = append(files, s...)
	}
	results := make([]result, len(files))
	next := make(chan int)
	var wg sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		wg.Go(func() {
			for i := range next {
				m, err := searchFile(files[i], q)
				if err != nil {
					results[i].failed = []error{err}
				}
				results[i].matches = m
			}
		})
	}
	for i, file := range files {
		// A file last written before the window holds nothing in it.
		if info, err := os.Stat(file); err == nil && info.ModTime().Before(q.since) {
			continue
		}
		next <- i
	}
	close(next)
	wg.Wait()
	for _, r := range results {
		matches = append(matches, r.matches...)
		failed = append(failed, r.failed...)
	}
	slices.SortStableFunc(matches, func(a, b match) int {
		return cmp.Or(b.at.Compare(a.at), strings.Compare(a.path, b.path), cmp.Compare(b.line, a.line), cmp.Compare(b.block, a.block))
	})
	return matches, failed
}

// report prints the newest maxRows of matches under their files, whose order
// is that of each one's newest match.
func report(w io.Writer, matches []match, sessions int) {
	var paths []string
	rows := map[string][]match{}
	for _, m := range matches[:min(len(matches), maxRows)] {
		if rows[m.path] == nil {
			paths = append(paths, m.path)
		}
		rows[m.path] = append(rows[m.path], m)
	}
	for _, path := range paths {
		heading := path
		if agent := agentName(path); agent != "" {
			heading += " (" + agent + ")"
		}
		fmt.Fprintln(w, layout.PrintableLine(heading))
		for _, m := range rows[path] {
			fmt.Fprintf(w, "  %d  %s  %s: %s\n", m.line, m.at.Local().Format("2006-01-02 15:04"), layout.PrintableLine(m.kind), layout.PrintableLine(m.text))
		}
	}
	if more := len(matches) - maxRows; more > 0 {
		fmt.Fprintf(w, "... %d more\n", more)
	}
	many := func(n int, one, more string) string {
		if n == 1 {
			return "1 " + one
		}
		return strconv.Itoa(n) + " " + more
	}
	what := "no match"
	if len(matches) > 0 {
		what = many(len(matches), "match", "matches")
	}
	fmt.Fprintln(w, what, "in", many(sessions, "session", "sessions"))
}

// holds is whether line can hold a match of q in a record searchFile reads.
func (q query) holds(line []byte) bool {
	if !bytes.Contains(line, q.literal) {
		return false
	}
	for _, kind := range recordKinds {
		if bytes.Contains(line, kind) {
			return true
		}
	}
	return false
}
