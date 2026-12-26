package bashguard

import (
	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/guard"
	"github.com/ku5ic/claude-kit/go/internal/project"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// looseWrite asks before a write (op is > or tee) that lands loose in the
// current directory, unless git tracks the target: that file is the
// project's already. Where the shell may be elsewhere, it asks unless the
// write lands in scratch (afterScratchCd).
func (st *state) looseWrite(op, target string) {
	if strings.Contains(target, "/") && !strings.HasPrefix(target, "./") || !looseWriteTarget(target) {
		return
	}
	var loose bool
	if st.lost {
		loose = !st.afterScratchCd(target)
	} else {
		loose = st.inWorktree() && !st.tracked(target)
	}
	if loose {
		st.ask("'"+op+" "+target+"' writes into the current directory; skills/kit-rules/reference/tooling.md wants "+op+" \"$(kit scratch-dir)/"+baseName(target)+"\". Confirm only if this file belongs in the project tree.", "loose-write")
	}
}

// afterScratchCd is whether a write to target follows a cd to scratch and,
// should that cd fail, adds at most a stray file: it's skipped then, or no
// file is there to overwrite, now or once the command made one.
func (st *state) afterScratchCd(target string) bool {
	m, ok := st.lastMove(st.segs[st.at])
	if !ok || !m.scratch {
		return false
	}
	if andChain(st.segs, m.at, st.at) {
		return true
	}
	// What's made after the failed cd is the command's own, unless an mv
	// made it from a file of the project's.
	until := st.segs[m.at]
	if slices.ContainsFunc(st.segs[m.at:st.at], func(seg Segment) bool { return mvMakes(seg, target) }) {
		until = st.segs[st.at]
	}
	if m.from == "" || writtenBefore(until.src[:until.Calls[0].start], target) {
		return false
	}
	_, err := os.Lstat(filepath.Join(m.from, target))
	return err != nil
}

// mvMakes is whether an mv in seg may make target: any but a plain mv or git
// mv, with no options, whose destination is another path below the current
// directory, spelled out.
func mvMakes(seg Segment, target string) bool {
	return slices.ContainsFunc(seg.Calls, func(call Call) bool {
		words := values(call.Words)
		at := slices.IndexFunc(words, func(w string) bool { return baseName(w) == "mv" })
		if at < 0 {
			return false
		}
		operands := words[at+1:]
		if at > 0 && (at != 1 || words[0] != "git") || len(operands) < 2 ||
			slices.ContainsFunc(operands, func(w string) bool { return strings.HasPrefix(w, "-") }) {
			return true
		}
		dest := filepath.Clean(operands[len(operands)-1])
		return !filepath.IsLocal(dest) || strings.ContainsAny(dest, "~$`*?[{") || dest == "." || dest == filepath.Clean(target)
	})
}

// move is one cd, pushd, or popd: its segment, the subshell whose directory
// it moves, 0 for the command line's own shell, the cwd before it, where a
// failed one leaves the shell, "" when that's lost, where it leads (leads),
// and whether it goes to scratch.
type move struct {
	at, scope int
	from, to  string
	scratch   bool
}

// moved records name, the cd, pushd, or popd in the current segment, before
// it moves st. One that may be skipped doesn't count as going to scratch,
// but a fallback does: where it's skipped, the cd before it went there.
func (st *state) moved(name string, args []Word) {
	defer func(was dirs) { st.dirs = was }(st.dirs)
	seg := st.segs[st.at]
	to := st.leads(name, args)
	runs := !seg.skippable
	if first, ok := st.fallbackFor(seg); ok {
		st.cwd, st.lost, runs = first.from, false, true
	}
	m := move{at: st.at, scope: seg.scope(), to: to}
	if !st.lost {
		m.from = st.cwd
	}
	m.scratch = runs && name == "cd" && len(args) == 1 && st.scratchDir(args[0])
	st.moves = append(st.moves, m)
}

// leads is the directory the current segment's cd, with args, leaves its
// shell in; "" for any other command, one that may be skipped, or where the
// guard can't tell.
func (st *state) leads(name string, args []Word) string {
	seg := st.segs[st.at]
	d := dirs{home: st.home, cwd: st.here()}
	args = st.repoTop(st.pinWords(args))
	if name != "cd" || seg.skippable || len(seg.Calls) > 1 || !d.tracks(args) {
		return ""
	}
	d.cd(args)
	if !filepath.IsAbs(d.cwd) || !fsx.IsDir(d.cwd) {
		return ""
	}
	return d.cwd
}

// here is the directory the current segment runs in, "" when the guard
// can't tell. It follows a cd in a subshell, where cwd is lost, on the guess
// that the cd ran, so only a check that asks may read it.
func (st *state) here() string {
	if !st.lost {
		return st.cwd
	}
	m, _ := st.lastMove(st.segs[st.at])
	return m.to
}

// fallbackFor is the cd to scratch whose failure alone runs seg, as in
// cd a || cd b, so seg starts where that cd did.
func (st *state) fallbackFor(seg Segment) (first move, ok bool) {
	m, ok := st.lastMove(seg)
	if !ok || !m.scratch || m.from == "" || m.at != st.at-1 || m.scope != seg.scope() {
		return move{}, false
	}
	prev := st.segs[m.at]
	return m, !inverted(prev) && joint(prev, seg) == "||"
}

// lastMove is the last move that reaches seg; ok is false for none.
func (st *state) lastMove(seg Segment) (last move, ok bool) {
	for _, m := range slices.Backward(st.moves) {
		if m.scope == 0 || slices.Contains(seg.scopes, m.scope) {
			return m, true
		}
	}
	return move{}, false
}

// inWorktree is true when the tracked cwd (after any cd) is in a git work
// tree and not under a scratch directory: cd /tmp or cd .claude/scratch
// makes a bare > name harmless.
func (st *state) inWorktree() bool { return st.worktreeTop() != "" }

// worktreeTop is the toplevel of the work tree cwd is in, "" outside one
// or in scratch.
func (st *state) worktreeTop() string {
	if st.cwd == "" || st.h.Paths.IsScratch(st.cwd) {
		return ""
	}
	return git.Toplevel(st.cwd)
}

// tracked is true when git tracks target, a path relative to the tracked
// cwd; a failed lookup reads as untracked, so the ask stays.
func (st *state) tracked(target string) bool {
	// literal: a glob in target ('main*') would match other tracked files.
	paths, err := git.Paths(st.cwd, "ls-files", "-z", "--cached", "--", ":(literal)"+target)
	return err == nil && len(paths) > 0
}

// looseWriteTarget is true for a relative target that would land loose in
// the repo instead of scratch. Unresolvable targets (variables,
// substitutions, fd duplications) are false: $(kit scratch-dir) is the
// sanctioned form.
func looseWriteTarget(p string) bool {
	switch {
	case p == "", p == "-", strings.HasPrefix(p, "$"), strings.Contains(p, "$("),
		strings.HasPrefix(p, `"`), strings.HasPrefix(p, "'"), strings.HasPrefix(p, "&"), strings.HasPrefix(p, "("):
		return false
	case p == "scratch", strings.HasPrefix(p, "scratch/"), strings.HasSuffix(p, "/scratch"), strings.Contains(p, "/scratch/"):
		return false
	case strings.HasPrefix(p, "/"), strings.HasPrefix(p, "~"):
		return false
	}
	return true
}

// scratchTarget is true when a download target is stdout, /dev/null, an fd,
// or inside a .claude/scratch directory. $(kit scratch-dir), the kit's own
// bin/kit by any path included, and $PWD count; any other unexpanded
// variable, and any "..", doesn't, since it can't be checked. A path whose
// symlinks lead out of scratch doesn't either; followLast says whether a
// final link counts, as it does for a write, and not for rm, which removes
// the link itself.
func (st *state) scratchTarget(p string, followLast bool) bool {
	p = unquote(p)
	switch {
	case p == "-", p == "/dev/null", len(p) == 2 && p[0] == '&' && p[1] >= '0' && p[1] <= '9':
		return true
	}
	path, ok := st.scratchPath(p)
	return ok && st.onDisk(path, followLast)
}

// scratchPath is p, unquoted, as an absolute path, with $(kit scratch-dir)
// read as the directory it prints and $PWD, $(pwd), ~, and $HOME expanded. False
// with a "..", or any other expansion left in it.
func (st *state) scratchPath(p string) (string, bool) {
	if strings.Contains(p, "..") {
		return "", false
	}
	if runsIn, rest, ok := st.kitScratchDir(p); ok {
		dir, err := project.ScratchDir(st.h.Paths, runsIn, false)
		return dir + rest, err == nil && !strings.ContainsAny(rest, "$`")
	}
	p = st.expandPwd(p)
	ok := st.placed(p)
	p = st.abs(p)
	return p, ok && !strings.ContainsAny(p, "$`")
}

// expandPwd is p with a leading $PWD, in any of its spellings, read as the
// cwd; as written where the shell may be elsewhere.
func (st *state) expandPwd(p string) string {
	if st.lost || st.cwd == "" {
		return p
	}
	for _, pwd := range []string{"$PWD", "${PWD}", "$(pwd)", "`pwd`"} {
		if fsx.Within(pwd, p) {
			return st.cwd + p[len(pwd):]
		}
	}
	return p
}

// onDisk is true when p, absolute, is in scratch as written and on disk:
// resolving its symlinks keeps it under its scratch root, resolved too. A
// trailing slash follows a final link, as rm -r link/ does. A project's
// scratch that is itself behind a link is none; the home scratch may be
// behind one, since that link is the user's own.
func (st *state) onDisk(p string, followLast bool) bool {
	root, ok := st.h.Paths.ScratchRoot(p)
	if !ok {
		return false
	}
	if root != st.h.Paths.ScratchHome() && config.ScratchLinked(root) {
		return false
	}
	if root == filepath.Clean(p) && !followLast {
		return true
	}
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil {
		// No root, so nothing under it to follow.
		return true
	}
	if followLast || strings.HasSuffix(p, "/") {
		p = fsx.PhysicalPath(filepath.Clean(p))
	}
	return fsx.Within(resolved, fsx.ResolvedParent(filepath.Clean(p)))
}

// kitScratchSub matches a path that starts with a kit scratch-dir call,
// $(K scratch-dir) or `K scratch-dir`, past a leading `cd DIR &&` and a
// KIT_DEV=1, which picks how bin/kit builds, not what it prints. Its groups
// are DIR and K, once per form.
var kitScratchSub = regexp.MustCompile("^(?:\\$\\((?:cd ([^\\s$`()&;|]+) && )?(?:KIT_DEV=1 )?([^\\s$`()=]+) scratch-dir\\)" +
	"|`(?:cd ([^\\s$`()&;|]+) && )?(?:KIT_DEV=1 )?([^\\s$`()=]+) scratch-dir`)(?:/|$)")

// kitScratchDir reads p's leading scratch-dir call to kit on PATH, or to
// this kit's bin/kit by any path: the directory the call runs in, past its
// cd, and the rest of p. ok is false for any other call, since a kit
// anywhere else could print any directory.
func (st *state) kitScratchDir(p string) (runsIn, rest string, ok bool) {
	m := kitScratchSub.FindStringSubmatch(p)
	if m == nil {
		return "", "", false
	}
	runsIn, kit, cd := st.cwd, m[2]+m[4], m[1]+m[3]
	if cd != "" {
		if !st.placed(cd) {
			return "", "", false
		}
		runsIn = resolveDir(st.pinnedHome(), st.cwd, st.expandPins(cd))
	}
	rest = p[len(strings.TrimSuffix(m[0], "/")):]
	if kit == "kit" {
		return runsIn, rest, true
	}
	path := st.expand(kit)
	if !filepath.IsAbs(path) {
		if cd == "" && !st.placed(kit) {
			return "", "", false
		}
		path = filepath.Join(runsIn, path)
	}
	return runsIn, rest, st.h.Paths.Root != "" && filepath.Clean(path) == filepath.Join(st.h.Paths.Root, "bin", "kit")
}

// unquote strips one pair of surrounding quotes, single or double.
func unquote(p string) string {
	p = strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(p, `"`), `'`), `"`)
	return strings.TrimSuffix(p, `'`)
}

// abs is p with its pinned variables, ~, and $HOME expanded, ~ by a HOME
// the command pinned to an absolute path, joined to the segment's cwd when
// relative.
func (st *state) abs(p string) string {
	p = st.expand(p)
	if !strings.HasPrefix(p, "/") {
		p = st.cwd + "/" + p
	}
	return p
}

// placed is true when p, as abs reads it, lands where abs puts it: it's
// absolute, or the shell surely runs in the tracked cwd.
func (st *state) placed(p string) bool {
	return !st.lost || strings.HasPrefix(st.expand(p), "/")
}

// expand is p with its pinned variables, then ~ and $HOME, expanded, ~ by a
// HOME the command pinned to an absolute path.
func (st *state) expand(p string) string {
	return guard.ExpandHome(st.pinnedHome(), st.expandPins(p))
}

// askKitSwitch asks, and is true, when a word (quoted, ~- or
// $HOME-prefixed, or relative to the segment's cwd) names a path
// guard.KitSwitch protects, through a symlink or not. Only a writer's
// operands and a redirect's target get here, so resolving each is cheap.
func (st *state) askKitSwitch(arg string) bool {
	what := st.kitSwitch(arg)
	if what != "" {
		st.ask(guard.KitSwitchAsk(what), "kit-switch")
	}
	return what != ""
}

// kitSwitch is what guard.KitSwitch names for arg, resolved as
// askKitSwitch resolves it, or "". The checkout exemption follows the
// session's cwd, not one a command moves to.
func (st *state) kitSwitch(arg string) string {
	return guard.KitSwitch(st.h.Paths, st.h.Payload.Cwd(), st.abs(unquote(arg)))
}
