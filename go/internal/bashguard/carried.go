package bashguard

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/guard"
	"github.com/ku5ic/claude-kit/go/internal/hook"
)

// staging is a git add to run on a copy of the index: in dir, with args.
type staging struct {
	dir  string
	args []string
}

// carry is what one commit takes from the command itself: adds, each git
// add since the commit before it and its own -a and paths. unsure is true
// when one of adds may not have run by then, so the commit may carry the
// index as it was.
type carry struct {
	adds   []staging
	unsure bool
}

// carried is a carry for each commit cmd makes in the repo at top, in
// order; none when the guard can't tell which repo the command's git calls
// reach.
func carried(h *hook.Hook, cmd string, segs []Segment, pin pinnedGit, top string) []carry {
	if !pin.homeKnown || setsRepo(segs) || gitEnvSet() {
		return nil
	}
	changes := append(writtenFiles(cmd, h.Home, h.Payload.Cwd(), h.Shell), operandsChanged(h, segs)...)
	var out []carry
	var next carry
	var stagedIn []int // the segment of each of next.adds
	unknown := false   // the files on disk now aren't the ones a later add stages
	for _, c := range pin.calls {
		if !c.in(top) {
			continue
		}
		switch c.undoes() {
		case undoesFiles:
			unknown = true
			fallthrough
		case undoesIndex:
			next.adds, stagedIn = nil, nil
			continue
		}
		if args := c.stages(); args != nil && !unknown {
			if left, ok := leaveOut(changes, segs, c, top); ok {
				next.adds, stagedIn = append(next.adds, staging{c.repo, append(args, left...)}), append(stagedIn, c.seg)
			}
		}
		if c.sub == "commit" {
			next.unsure = slices.ContainsFunc(stagedIn, func(i int) bool { return !surelyRan(segs, i, c.seg) })
			out = append(out, next)
			next, stagedIn = carry{}, nil
		}
	}
	return out
}

// stage runs each of adds on the index at path. An add git refuses stages
// nothing there, as it would for real.
func stage(path string, adds []staging) {
	for _, a := range adds {
		_ = git.OnIndex(git.Command(a.dir, a.args...), path).Run()
	}
}

// setsRepo is whether a call in segs sets one of repoVars, for itself or
// for the calls after it.
func setsRepo(segs []Segment) bool {
	sets := func(a string) bool {
		name, _, _ := strings.Cut(a, "=")
		return slices.Contains(repoVars, name)
	}
	return slices.ContainsFunc(segs, func(seg Segment) bool {
		return slices.ContainsFunc(seg.Calls, func(c Call) bool {
			return slices.ContainsFunc(slices.Concat(c.Assigns, c.Exports, values(c.Words[:min(lead(c.Words), len(c.Words))])), sets)
		})
	})
}

// in is whether c surely runs in the repo at top.
func (c commit) in(top string) bool {
	return c.sure && !c.otherRepo && c.repo != "" && git.Toplevel(c.repo) == top
}

// undoing is what a git call takes back: nothing, staged changes, or the
// files in the work tree too.
type undoing int

const (
	undoesNothing undoing = iota
	undoesIndex
	undoesFiles
)

// undoes is what c takes back. A checkout or switch to a new branch keeps
// both the index and the files.
func (c commit) undoes() undoing {
	has := optionTest(c.words)
	keeps := false
	switch c.sub {
	case "rm", "mv", "apply", "clean":
	case "reset":
		if !has("", "--hard", "--merge", "--keep") {
			return undoesIndex
		}
	case "restore":
		if has("S", "--staged") && !has("W", "--worktree") {
			return undoesIndex
		}
	case "stash":
		keeps = len(c.args) > 0 && (c.args[0] == "list" || c.args[0] == "show")
	case "checkout":
		keeps = has("bB", "--orphan")
	case "switch":
		keeps = has("cC", "--create", "--force-create", "--orphan")
	default:
		keeps = true
	}
	if keeps {
		return undoesNothing
	}
	return undoesFiles
}

// stages is the git add that stages what c does, nil when c stages nothing
// or the guard can't tell what: an interactive one, or a path the shell
// still has to expand.
func (c commit) stages() []string {
	switch c.sub {
	case "add", "stage":
		return c.addStages()
	case "commit":
		return c.commitStages()
	}
	return nil
}

func (c commit) addStages() []string {
	has := optionTest(c.words)
	if has("pienN", "--patch", "--interactive", "--edit", "--dry-run", "--intent-to-add", "--refresh", "--pathspec-from-file") {
		return nil
	}
	specs, ok := passedAll(nonOptionsOf(c.words, func(w Word) string { return w.Value }))
	tracked := has("u", "--update")
	switch {
	case !ok:
		return nil
	case len(specs) > 0:
	case tracked || has("A", "--all"):
		specs = []string{":/"}
	default:
		return nil
	}
	args := []string{"add"}
	if tracked {
		args = append(args, "-u")
	}
	if has("f", "--force") {
		args = append(args, "-f")
	}
	return append(append(args, "--"), specs...)
}

func (c commit) commitStages() []string {
	all, skip := false, false
	var paths []Word
	commitOptions(c.args, func(opt, value string) {
		switch opt {
		case "-a", "--all":
			all = true
		case "-p", "--patch", "--interactive", "--dry-run", "--pathspec-from-file":
			skip = true
		case "":
			if i := slices.IndexFunc(c.words, func(w Word) bool { return w.Value == value }); i >= 0 {
				paths = append(paths, c.words[i])
			}
		}
	})
	specs, ok := passedAll(paths)
	switch {
	case skip || !ok:
		return nil
	case all:
		return []string{"add", "-u", "--", ":/"}
	case len(specs) > 0:
		return append([]string{"add", "--"}, specs...)
	}
	return nil
}

// passedAll is each of words as git gets it; ok is false when the shell
// still has to expand one.
func passedAll(words []Word) (specs []string, ok bool) {
	for _, w := range words {
		if !passed(w, w.Value) {
			return nil, false
		}
		specs = append(specs, w.Value)
	}
	return specs, true
}

// fileChangers are the commands that remove or rewrite their operands and
// that WriteTargets doesn't read, perl -i and ruby -i apart.
var fileChangers = nameSet("rm", "mv", "unlink", "truncate", "patch", "ed", "ex", "sponge")

// fileChange is an absolute path a call changes: a glob when it isn't
// literal, and unnamed when the shell still has to expand it. start and
// loop are the call's offset in the command and its segment's loop.
type fileChange struct {
	path             string
	literal, unnamed bool
	start, loop      int
}

// leaveOut is a pathspec for each file under top that one of changes may
// have changed by the time c runs, since c won't stage what's on disk now.
// ok is false when the guard can't name them all, or when one is top itself
// or a .gitignore or .gitattributes, which changes what git stages.
func leaveOut(changes []fileChange, segs []Segment, c commit, top string) (specs []string, ok bool) {
	loop := segs[c.seg].loop
	for _, f := range changes {
		if f.start >= c.start && (loop == 0 || f.loop != loop) {
			continue
		}
		if f.unnamed {
			return nil, false
		}
		if !fsx.Within(top, f.path) {
			continue
		}
		base := filepath.Base(f.path)
		if f.path == top || base == ".gitignore" || base == ".gitattributes" {
			return nil, false
		}
		magic := ":(top,exclude)"
		if f.literal {
			magic = ":(top,exclude,literal)"
		}
		specs = append(specs, magic+fsx.Rel(top, f.path))
	}
	return specs, true
}

// operandsChanged is each operand of a fileChangers command, or of a perl or
// ruby -i, in segs.
func operandsChanged(h *hook.Hook, segs []Segment) []fileChange {
	var out []fileChange
	for w := range walk(segs, h.Home, resolveDir(h.Home, "/", h.Payload.Cwd())) {
		args := w.call.Words[w.i+1:]
		script := (w.name == "perl" || w.name == "ruby") && inPlace(values(args))
		if !fileChangers[w.name] && !script {
			continue
		}
		for _, op := range nonOptionsOf(args, func(w Word) string { return w.Value }) {
			out = append(out, fileChange{
				path:    fsx.ResolvedParent(fsx.Abs(w.cwd, guard.ExpandHome(h.Home, op.Value))),
				literal: op.literal,
				unnamed: !op.literal && strings.ContainsAny(op.Value, "$`{"),
				start:   w.call.start,
				loop:    w.seg.loop,
			})
		}
	}
	return out
}
