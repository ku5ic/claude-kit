package bashguard

import (
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/guard"
	"iter"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// dirs is where a command line's next command runs: cwd, which each cd
// moves as if it ran and worked, and prev, the cwd before the last cd, for
// cd -. maybe are the segments of cds that may not have; lost is true once
// a segment runs where one of them may not have, so the shell may be
// anywhere cwd passed through. A check that passes a path by where it
// lands reads cwd only while lost is false. lostIn is the subshell a cd
// moved, which the walk doesn't follow: the cwd is lost until it ends, then
// lostBefore again.
type dirs struct {
	home, cwd, prev string
	maybe           []int
	lost            bool
	lostIn          int
	lostBefore      bool
}

// enter readies d for segment j of segs: one past the subshell a cd moved
// finds the cwd again, and one that runs even when a cd in maybe didn't
// loses it.
func (d *dirs) enter(segs []Segment, j int) {
	if d.lostIn != 0 && !slices.Contains(segs[j].scopes, d.lostIn) {
		d.lost, d.lostIn = d.lostBefore, 0
	}
	if slices.ContainsFunc(d.maybe, func(k int) bool { return !andChain(segs, k, j) }) {
		d.maybe, d.lost = nil, true
	}
}

// loseIn loses the cwd for the rest of seg's innermost subshell, where a cd
// in seg moved the shell: (cd /; rm -rf x) runs rm in /. Outside any
// subshell, it's lost for good.
func (d *dirs) loseIn(seg Segment) {
	switch {
	case seg.scope() == 0:
		d.maybe, d.lost = nil, true
	case d.lostIn == 0:
		d.lostIn, d.lostBefore, d.lost = seg.scope(), d.lost, true
	}
}

// movesShell is whether a cd at call ci of seg can move the shell that runs
// the rest of seg's subshell, or the command line: alone, or last in a
// pipeline, which zsh runs in the current shell (bash too, with lastpipe).
func movesShell(seg Segment, ci int) bool { return ci == len(seg.Calls)-1 && !seg.endsNested }

// moveAt moves d as name, a cd, pushd, or popd standing alone in segment k
// of segs, with args, would. A cd surely moves the shell when it surely
// runs and set -e stops on its failure or its directory exists; one to an
// absolute directory then finds the cwd again. pushd, popd, and a cd the
// guard can't follow, or that isn't a plainMove, lose it.
func (d *dirs) moveAt(segs []Segment, k int, name string, args []Word) {
	if name != "cd" || !d.tracks(args) || !plainMove(segs[k], args) {
		d.maybe, d.lost = nil, true
		return
	}
	absolute := len(args) == 0 || filepath.IsAbs(guard.ExpandHome(d.home, d.repoTop(args[0].Value)))
	d.cd(args)
	seg := segs[k]
	switch {
	case seg.conditional || !fsx.IsDir(d.cwd) && (!standalone(seg) || !errexit(segs[:k])):
		d.maybe = append(d.maybe, k)
	case absolute:
		d.maybe, d.lost = nil, false
	}
}

// sameShell are the wrappers that run a builtin in the shell itself.
var sameShell = nameSet("command", "builtin", "noglob", "nocorrect", "-", "time")

// inChild is whether a wrapper in words, a call's, runs its command in a
// process of its own. A cd there, as in sudo cd /tmp, moves nothing after it.
func inChild(words []Word) bool {
	wraps, _ := wrappedBy(words)
	return slices.ContainsFunc(wraps, func(w wrapped) bool { return !sameShell[w.name] })
}

// plainMove is whether the cd that ends seg, with args, moves this shell to
// its one operand once it works: no child process, no ! to turn its failure
// around, and no second operand, which zsh and bash read apart.
func plainMove(seg Segment, args []Word) bool {
	return len(args) < 2 && !inverted(seg) && !inChild(seg.Calls[len(seg.Calls)-1].Words)
}

// runsFrom is ds, or where a wrapper of words with an option for it, such as
// env -C, runs the command from there; moved is whether one has it. read is
// each folder a word may name, and full is cdEach's.
func runsFrom(ds []dirs, words []Word, read func(Word) []string) (from []dirs, moved, full bool) {
	for _, folder := range wrapperFolders(words, len(words)) {
		var over bool
		ds, over = cdEach(ds, read(folder))
		moved, full = true, full || over
	}
	return ds, moved, full
}

// asWritten reads a folder as its word has it.
func asWritten(w Word) []string { return []string{w.Value} }

// wrapperFolders is the folder each env -C or sudo -D among the wrappers in
// words[:before] runs the command from, in turn. The last -C of one wins.
func wrapperFolders(words []Word, before int) []Word {
	var out []Word
	wraps, _ := wrappedBy(words)
	for _, w := range wraps {
		short := map[string]string{"env": "-C", "sudo": "-D"}[w.name]
		if short == "" || w.at >= before {
			continue
		}
		if folders := optionValues(values(words[w.at+1:w.end]), wrappers[w.name], short, "--chdir"); len(folders) > 0 {
			last := folders[len(folders)-1]
			out = append(out, Word{Value: last, Raw: last})
		}
	}
	return out
}

// movesDir is whether a call named name moves the shell's directory.
func movesDir(name string) bool { return name == "cd" || name == "pushd" || name == "popd" }

// tracks is true when cd with args moves d to a directory d can name: not
// with an option, nor cd - before any cd.
func (d *dirs) tracks(args []Word) bool {
	switch {
	case len(args) == 0:
		return true
	case args[0].Value == "-":
		return d.prev != ""
	default:
		return !strings.HasPrefix(args[0].Value, "-")
	}
}

// cd moves d as cd with args would.
func (d *dirs) cd(args []Word) {
	if !d.tracks(args) {
		return
	}
	prev := d.cwd
	switch {
	case len(args) == 0:
		d.cwd = d.home
	case args[0].Value == "-":
		d.cwd = d.prev
	default:
		d.cwd = resolveDir(d.home, d.cwd, d.repoTop(args[0].Value))
	}
	d.prev = prev
}

// topCommand is a path that opens with git's own answer for the top of the
// work tree, in $( ) or backticks, and what follows it.
var topCommand = regexp.MustCompile("^(?:\\$\\(\\s*" + topArgs + "\\s*\\)|`\\s*" + topArgs + "\\s*`)(/[^$`]*)?$")

const topArgs = `git\s+rev-parse\s+--show-toplevel(?:\s+2>\s*/dev/null)?`

// repoTop is path with a topCommand it opens with read as the work tree's
// top, or path as written where the shell may be elsewhere.
func (d *dirs) repoTop(path string) string {
	m := topCommand.FindStringSubmatch(path)
	if m == nil || d.lost || d.cwd == "" {
		return path
	}
	if top := git.Toplevel(d.cwd); top != "" {
		return top + m[1]
	}
	return path
}

// walked is one parsed call as walk yields it: its segment, the call, the
// index of its real command word, that command's base name, the directory
// it runs in, and whether it surely runs there (dirs.lost).
type walked struct {
	seg  Segment
	call Call
	i    int
	name string
	cwd  string
	sure bool
}

// gitDir is the directory a git -C dir of w runs in, w's own for no dir.
func (w walked) gitDir(home, dir string) string {
	d := dirs{cwd: w.cwd, lost: !w.sure}
	return resolveDir(home, w.cwd, d.repoTop(dir))
}

// walk yields each call of segs with a command word, run from cwd, a cd
// moving the directory for the calls after it.
func walk(segs []Segment, home, cwd string) iter.Seq[walked] {
	return walkPinned(segs, home, cwd, nil)
}

// pinFunc is words, in segment at, with each pinned variable read as its
// path (state.pinWords).
type pinFunc func(at int, words []Word) []Word

// walkPinned is walk with each call's words read through pin, when set.
func walkPinned(segs []Segment, home, cwd string, pin pinFunc) iter.Seq[walked] {
	return func(yield func(walked) bool) {
		d := dirs{home: home, cwd: cwd}
		for at, seg := range segs {
			d.enter(segs, at)
			for ci, call := range seg.Calls {
				if pin != nil {
					call.Words = pin(at, call.Words)
				}
				i := lead(call.Words)
				if i >= len(call.Words) {
					continue
				}
				name := commandName(call.Words[i].Value)
				// A cd before the last command of a pipeline moves nothing; one
				// that ends a pipeline, or sits in a subshell, moves a shell
				// the walk doesn't follow, so the cwd is lost.
				switch {
				case !movesDir(name) || !movesShell(seg, ci):
				case !seg.piped() && !seg.subshell:
					d.moveAt(segs, at, name, call.Words[i+1:])
				default:
					d.loseIn(seg)
				}
				from, moved, _ := runsFrom([]dirs{d}, call.Words, asWritten)
				if !yield(walked{seg, call, i, name, from[0].cwd, !d.lost && !moved}) {
					return
				}
			}
		}
	}
}
