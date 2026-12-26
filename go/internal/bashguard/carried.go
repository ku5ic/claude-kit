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

// staging is a git add to run on a copy of the index: in dir, with args,
// from the command's segment seg. unstage marks a reset or restore replayed
// there, which the scan drops unless it surely runs before the commit. retry
// is whether the commit still runs when git refuses the call here: a path
// that matches nothing yet is then one the command makes first.
type staging struct {
	dir     string
	args    []string
	unstage bool
	seg     int
	retry   bool
}

// carry is what one commit takes from the command itself: adds, each git
// add since the commit before it and its own -a and paths. unsure is true
// when one of adds may not have run by then, so the commit may carry the
// index as it was. unread is true when it may take something adds leaves out,
// since the guard can't tell what it is before the command runs.
type carry struct {
	adds   []staging
	unsure bool
	unread bool
}

// carried is a carry for each commit cmd makes in the repo at top, in
// order; none when the guard can't tell which repo the command's git calls
// reach.
func carried(h *hook.Hook, cmd string, segs []Segment, pin pinnedGit, top string) []carry {
	if !pin.homeKnown || setsRepo(segs) || gitEnvSet() {
		return nil
	}
	changes := append(writtenFiles(cmd, h.Home, h.Payload.Cwd(), h.Shell), operandsRemoved(h, segs)...)
	var out []carry
	var adds []staging
	var rewrites []int // segments after which the files on disk now may not be the ones an add stages
	var undos []indexUndo
	unread := false
	for _, c := range pin.calls {
		if !c.in(top) {
			continue
		}
		unread = unread || c.fillsIndex()
		if args, ok := c.unstages(); ok {
			if args != nil {
				adds = append(adds, staging{dir: c.repo, args: args, unstage: true, seg: c.seg})
			}
			continue
		}
		switch c.undoes() {
		case undoesFiles:
			rewrites = append(rewrites, c.seg)
			fallthrough
		case undoesIndex:
			undos = append(undos, indexUndo{len(adds), c.seg})
			continue
		}
		rewritten := slices.ContainsFunc(rewrites, func(seg int) bool { return surelyRan(segs, seg, c.seg) })
		own, missed := c.staging(changes, segs, top, rewritten)
		adds, unread = append(adds, own...), unread || missed
		if c.sub == "commit" {
			next := carryAt(segs, c.seg, adds, undos)
			next.unread = unread
			out = append(out, next)
			adds, undos, unread = nil, nil, false
		}
	}
	return out
}

// staging is what c stages as the scan can replay it, none when it stages
// nothing or the files on disk aren't the ones it takes: one of changes may
// change them first, or a call already has when rewritten. unread is whether
// c may take something that leaves out.
func (c commit) staging(changes []fileChange, segs []Segment, top string, rewritten bool) (adds []staging, unread bool) {
	args, known := c.stages()
	if args == nil {
		return nil, !known
	}
	left, covered, ok := leaveOut(changes, segs, c, args, top)
	if !ok || rewritten {
		return nil, true
	}
	return []staging{{dir: c.repo, args: append(args, left...), seg: c.seg, retry: len(left) > 0}}, covered
}

// indexUndo is a call that undoes the whole index: how many of the adds
// carried has gathered came before it, and its segment.
type indexUndo struct{ at, seg int }

// carryAt is what the commit in segment seg takes from adds and undos, the
// calls before it. An undo or unstage that may not run would hide what it
// names, so the scan keeps the larger staged set.
func carryAt(segs []Segment, seg int, adds []staging, undos []indexUndo) carry {
	mayNotRun := func(before int) bool { return !surelyRan(segs, before, seg) }
	for _, u := range slices.Backward(undos) {
		if !mayNotRun(u.seg) {
			adds = adds[u.at:]
			break
		}
	}
	adds = slices.DeleteFunc(adds, func(a staging) bool { return a.unstage && mayNotRun(a.seg) })
	for i, a := range adds {
		adds[i].retry = a.retry || andChain(segs, a.seg, seg)
	}
	return carry{adds: adds, unsure: slices.ContainsFunc(adds, func(a staging) bool { return mayNotRun(a.seg) })}
}

// stage runs each of adds on the index at path. An add git refuses stages
// nothing there, as it would for real, and refused is whether it refused one,
// or a path of one: the command may make that file first.
func stage(path string, adds []staging) (refused bool) {
	for _, a := range adds {
		if git.OnIndex(git.Command(a.dir, a.args...), path).Run() == nil {
			continue
		}
		// git refuses the whole add when one pathspec matches nothing yet,
		// such as a file the command writes before it, so each goes alone.
		at := slices.Index(a.args, "--")
		if !a.retry || at < 0 {
			refused = refused || !a.unstage
			continue
		}
		var specs, excludes []string
		for _, spec := range a.args[at+1:] {
			if isExclude(spec) {
				excludes = append(excludes, spec)
			} else {
				specs = append(specs, spec)
			}
		}
		for _, spec := range specs {
			args := append(append(slices.Clone(a.args[:at+1]), spec), excludes...)
			if git.OnIndex(git.Command(a.dir, args...), path).Run() != nil {
				refused = refused || !a.unstage
			}
		}
	}
	return refused
}

// isExclude is whether spec leaves paths out: :(exclude) among other long
// magic words, or ! or ^ among the short ones after the colon.
func isExclude(spec string) bool {
	magic, ok := strings.CutPrefix(spec, ":")
	if !ok {
		return false
	}
	if long, ok := strings.CutPrefix(magic, "("); ok {
		words, _, _ := strings.Cut(long, ")")
		return slices.Contains(strings.Split(words, ","), "exclude")
	}
	short := magic[:len(magic)-len(strings.TrimLeft(magic, "/!^"))]
	return strings.ContainsAny(short, "!^")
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
	has := optionTest(values(c.words))
	keeps := false
	switch c.sub {
	case "rm", "mv", "apply", "clean":
	case "reset":
		switch {
		case has("", "--soft"):
			return undoesNothing
		case !has("", "--hard", "--merge", "--keep"):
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

// fillsIndex is whether c stages something other than files on disk, which no
// add shows the scan: a patch, a stash, or files from a tree.
func (c commit) fillsIndex() bool {
	has := optionTest(values(c.words))
	switch c.sub {
	case "apply":
		return has("3", "--index", "--cached", "--3way")
	case "stash":
		return len(c.args) > 0 && (c.args[0] == "pop" || c.args[0] == "apply")
	case "restore":
		return has("S", "--staged") && has("s", "--source")
	case "checkout":
		words := nonOptions(c.args)
		return !has("bB", "--orphan") && len(words) > 1 && c.trees(words) > 0
	}
	return false
}

// trees is how many of words, c's operands, name the tree it takes the rest
// from: those before a --, or without one, a first word that names a commit.
func (c commit) trees(words []string) int {
	if dash := slices.Index(c.args, "--"); dash >= 0 {
		return len(nonOptions(c.args[:dash]))
	}
	return boolInt(len(words) > 0 && git.Verify(c.repo, words[0]+"^{commit}"))
}

// unstages is c as a path-limited reset or restore --staged, to replay on
// the scan's index. Such a call unstages only the paths it names, and with
// them after -- the replay can't move HEAD. ok is false for any other call.
// One with an option the replay can't model, such as -p or --source, or a
// path the shell still has to expand, gives nil args: the scan keeps what's
// staged, since staging more is safe.
func (c commit) unstages() (args []string, ok bool) {
	has := optionTest(values(c.words))
	switch {
	case c.sub == "reset" && !has("", "--soft", "--hard", "--merge", "--keep"):
		if has("pN", "--patch", "--intent-to-add", "--pathspec-from-file") {
			return nil, true
		}
		return c.resetPaths()
	case c.sub == "restore" && has("S", "--staged") && !has("W", "--worktree"):
		if has("ps", "--patch", "--source", "--pathspec-from-file") {
			return nil, true
		}
		paths, expanded := passedAll(nonOptionsOf(c.words, func(w Word) string { return w.Value }))
		if !expanded {
			return nil, true
		}
		return append([]string{"restore", "--staged", "--"}, paths...), len(paths) > 0
	}
	return nil, false
}

// resetPaths is unstages for a reset. With no paths it resets the whole index,
// so ok is false.
func (c commit) resetPaths() (args []string, ok bool) {
	words, expanded := passedAll(nonOptionsOf(c.words, func(w Word) string { return w.Value }))
	if !expanded {
		return nil, true
	}
	trees := c.trees(words)
	if len(words) == trees {
		return nil, false
	}
	return slices.Concat([]string{"reset", "-q"}, words[:trees], []string{"--"}, words[trees:]), true
}

// stages is the git add that stages what c does, nil when c stages nothing
// or the guard can't tell what. known is false for the second: an interactive
// one, one that reads its paths from a file, or a path the shell still has to
// expand.
func (c commit) stages() (args []string, known bool) {
	switch c.sub {
	case "add", "stage":
		return c.addStages()
	case "commit":
		return c.commitStages()
	}
	return nil, true
}

func (c commit) addStages() (args []string, known bool) {
	has := optionTest(values(c.words))
	if has("n", "--dry-run", "--refresh") {
		return nil, true
	}
	if has("pie", "--patch", "--interactive", "--edit", "--pathspec-from-file") {
		return nil, false
	}
	specs, ok := passedAll(stagedOperands(c.words))
	tracked := has("u", "--update")
	switch {
	case !ok:
		return nil, false
	case len(specs) > 0:
	case tracked || has("A", "--all"):
		specs = []string{":/"}
	default:
		return nil, true
	}
	args = []string{"add"}
	switch {
	case tracked:
		args = append(args, "-u")
	case has("N", "--intent-to-add"):
		args = append(args, "-N") // a later commit -a takes the files it names
	}
	if has("f", "--force") {
		args = append(args, "-f")
	}
	return append(append(args, "--"), specs...), true
}

func (c commit) commitStages() (args []string, known bool) {
	all, dryRun, picks := false, false, false
	var paths []Word
	commitOpts.walk(c.args, func(opt, value string) {
		switch opt {
		case "-a", "--all":
			all = true
		case "--dry-run":
			dryRun = true
		case "-p", "--patch", "--interactive", "--pathspec-from-file":
			picks = true
		case "":
			if i := slices.IndexFunc(c.words, func(w Word) bool { return w.Value == value }); i >= 0 {
				paths = append(paths, c.words[i])
			}
		}
	})
	specs, ok := passedAll(paths)
	switch {
	case dryRun:
		return nil, true
	case picks || !ok:
		return nil, false
	case all:
		return []string{"add", "-u", "--", ":/"}, true
	case len(specs) > 0:
		return append([]string{"add", "--"}, specs...), true
	}
	return nil, true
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

// fileRemovers are the commands that remove their operands, which
// WriteTargets doesn't read.
var fileRemovers = nameSet("rm", "mv", "unlink")

// fileChange is an absolute path a call changes, symlinks resolved, and as
// the command writes it: a glob when it isn't literal, and unnamed when the
// shell still has to expand it. removed is whether the call takes the file
// away. start and loop are the call's offset in the command and its segment's
// loop.
type fileChange struct {
	path, written             string
	literal, unnamed, removed bool
	start, loop               int
}

// leaveOut is a pathspec for each file under top that one of changes may
// have changed by the time c runs, since c won't stage what's on disk now.
// ok is false when the guard can't name them all, or when one is top itself
// or a .gitignore or .gitattributes, which changes what git stages. covered
// is whether args, c's stages, take one that something writes.
func leaveOut(changes []fileChange, segs []Segment, c commit, args []string, top string) (specs []string, covered, ok bool) {
	loop := segs[c.seg].loop
	for _, f := range changes {
		if f.start >= c.start && (loop == 0 || f.loop != loop) {
			continue
		}
		if f.unnamed {
			return nil, covered, false
		}
		if !fsx.Within(top, f.path) {
			continue
		}
		base := filepath.Base(f.path)
		if f.path == top || base == ".gitignore" || base == ".gitattributes" {
			return nil, covered, false
		}
		covered = covered || !f.removed && c.takes(args, f.path)
		magic := ":(top,exclude)"
		if f.literal {
			magic = ":(top,exclude,literal)"
		}
		specs = append(specs, magic+fsx.Rel(top, f.path))
	}
	return specs, covered, true
}

// takes is whether a path of args, c's stages, may hold the file at path. A
// pathspec with magic or a glob may hold any.
func (c commit) takes(args []string, path string) bool {
	return slices.ContainsFunc(args[slices.Index(args, "--")+1:], func(spec string) bool {
		return !isExclude(spec) && (strings.HasPrefix(spec, ":") || strings.ContainsAny(spec, "*?[") || fsx.Within(fsx.PhysicalPath(fsx.Abs(c.repo, spec)), path))
	})
}

// operandsRemoved is each operand of a fileRemovers command in segs.
func operandsRemoved(h *hook.Hook, segs []Segment) []fileChange {
	var out []fileChange
	for w := range walk(segs, h.Home, resolveDir(h.Home, "/", h.Payload.Cwd())) {
		args := w.call.Words[w.i+1:]
		if !fileRemovers[w.name] {
			continue
		}
		for _, op := range nonOptionsOf(args, func(w Word) string { return w.Value }) {
			out = append(out, fileChange{
				path:    fsx.ResolvedParent(fsx.Abs(w.cwd, guard.ExpandHome(h.Home, op.Value))),
				literal: op.literal,
				unnamed: !op.literal && strings.ContainsAny(op.Value, "$`{"),
				removed: true,
				start:   w.call.start,
				loop:    w.seg.loop,
			})
		}
	}
	return out
}
