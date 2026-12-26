package bashguard

import (
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
)

// places is every directory the shell may be in at one segment, where dirs
// follows one guess. A rule that blocks by where a path lands reads it, so
// a cd that may not have run can't hide the path. saved holds what a
// subshell started with, for when it ends, stack what each pushd left, and
// unsure the moves that may not have run. visited is each directory it was
// in, which zsh's auto_pushd puts on the stack. popUnsure is true once a pushd or
// popd was one of them, and full once the directories pass maxPlaces.
type places struct {
	ds        []dirs
	visited   []dirs
	stack     [][]dirs
	saved     []scopePlaces
	unsure    []unsureMove
	popUnsure bool
	full      bool
}

// scopePlaces is what a subshell scope started with.
type scopePlaces struct {
	scope  int
	ds     []dirs
	stack  [][]dirs
	unsure []unsureMove
}

// unsureMove is a move at segment at that may not have run, and where the
// shell was before it.
type unsureMove struct {
	at    int
	ds    []dirs
	stack [][]dirs
}

// maxPlaces caps the directories followed: each move that may not have run
// can double them. Check asks past it.
const maxPlaces = 256

// enter readies p for segment j of segs: it's back where a subshell that
// ended began, and where j runs even if an unsure move didn't, the shell may
// still be where that move started.
func (p *places) enter(segs []Segment, j int) {
	for len(p.saved) > 0 && !slices.Contains(segs[j].scopes, p.saved[len(p.saved)-1].scope) {
		last := p.saved[len(p.saved)-1]
		p.ds, p.stack, p.unsure = last.ds, last.stack, last.unsure
		p.saved = p.saved[:len(p.saved)-1]
	}
	p.unsure = slices.DeleteFunc(p.unsure, func(m unsureMove) bool {
		if surelyMoved(segs, m.at, j) {
			return false
		}
		p.stay(m)
		return true
	})
}

// stay adds where the shell was before m, had m not run.
func (p *places) stay(m unsureMove) {
	p.add(m.ds)
	if len(m.stack) != len(p.stack) {
		p.popUnsure = true
	}
	if len(m.stack) > len(p.stack) {
		p.stack = m.stack
	}
}

// add adds ds, each directory once, up to maxPlaces.
func (p *places) add(ds []dirs) {
	seen := map[[2]string]bool{}
	p.ds = slices.DeleteFunc(slices.Concat(ds, p.ds), func(d dirs) bool {
		key := [2]string{d.cwd, d.prev}
		was := seen[key]
		seen[key] = true
		return was
	})
	if len(p.ds) > maxPlaces {
		p.ds, p.full = p.ds[len(p.ds)-maxPlaces:], true
	}
}

// surelyMoved is whether segment to runs only if the move at from worked:
// an && joins each pair between them, and no ! turns the move's failure around.
func surelyMoved(segs []Segment, from, to int) bool {
	return andChain(segs, from, to) && !inverted(segs[from])
}

// move moves p by the cd, pushd, or popd name with args, the last call of
// segment k of segs. Only a move the guard is sure of leaves the old places
// behind: child is one a wrapper runs in a process of its own, one in a
// pipeline moves zsh but not bash, and one after || or in a branch may be
// skipped. read is each folder a word may name (state.folders).
func (p *places) move(segs []Segment, k int, name string, args []Word, child bool, read func(Word) []string) {
	seg := segs[k]
	if inner := seg.scope(); inner != 0 && (len(p.saved) == 0 || p.saved[len(p.saved)-1].scope != inner) {
		p.saved = append(p.saved, scopePlaces{inner, slices.Clone(p.ds), slices.Clone(p.stack), slices.Clone(p.unsure)})
	}
	was := unsureMove{k, slices.Clone(p.ds), slices.Clone(p.stack)}
	p.visited = append(p.visited, was.ds...)
	stays := p.ran(name, args, was.ds, read)
	switch {
	case child || stays || seg.piped() || seg.skippable && seg.gated:
		p.stay(was)
	case seg.gated || inverted(seg) || slices.ContainsFunc(p.ds, func(d dirs) bool { return !fsx.IsDir(d.cwd) }):
		p.unsure = append(p.unsure, was)
	}
}

// ran is move once it ran, from was: stays is whether some reading of it
// leaves the shell where it is.
func (p *places) ran(name string, args []Word, was []dirs, read func(Word) []string) (stays bool) {
	args, rotates, stays := moveArgs(name, args)
	switch {
	case rotates || name == "popd" && len(p.stack) == 0:
		p.rotate()
		return true
	case name == "popd":
		p.popd()
		return stays
	case name == "pushd":
		p.stack = append(p.stack, was)
	}
	p.moveAll(args, read)
	return stays || len(args) > 1
}

// rotate moves p to any directory on the stack or visited before, and leaves
// any on the stack.
func (p *places) rotate() {
	p.add(slices.Concat(append(p.stack, p.visited)...))
	for i := range p.stack {
		p.stack[i] = p.ds
	}
}

// popd returns p to where the last pushd left from.
func (p *places) popd() {
	last := len(p.stack) - 1
	back := slices.Clone(p.stack[last])
	p.stack = p.stack[:last]
	if p.popUnsure {
		p.add(back)
		return
	}
	p.ds = back
}

// moveAll moves each directory of p by a cd to args, to every folder read
// gives the first. bash takes the first of two operands, and zsh reads the
// pair as text to replace in the current path, so both count.
func (p *places) moveAll(args []Word, read func(Word) []string) {
	folders := []string{"~"}
	if len(args) > 0 {
		folders = read(args[0])
	}
	to, full := cdEach(p.ds, folders)
	if len(args) == 2 {
		for _, d := range p.ds {
			d.cwd, d.prev = strings.Replace(d.cwd, args[0].Value, args[1].Value, 1), d.cwd
			to = append(to, d)
		}
	}
	p.ds, p.full = nil, p.full || full
	p.add(to)
}

// cdEach is ds after a cd to each of folders, up to maxPlaces; full is
// whether that left any out.
func cdEach(ds []dirs, folders []string) (out []dirs, full bool) {
	n := len(ds) * len(folders)
	out = make([]dirs, min(n, maxPlaces))
	for i := range out {
		out[i] = ds[i/len(folders)]
		out[i].cd([]Word{{Value: folders[i%len(folders)]}})
	}
	return out, n > maxPlaces
}

// moveArgs is args, of a cd, pushd, or popd, past its options, whether it
// swaps or rotates the directory stack (pushd alone, +N, or -N, which zsh's
// cd takes too), and whether an option may leave the shell where it is.
func moveArgs(name string, args []Word) (rest []Word, rotates, stays bool) {
	for len(args) > 0 {
		v := args[0].Value
		if v == "--" {
			args = args[1:]
			break
		}
		if len(v) > 1 && strings.ContainsAny(v[:1], "+-") && v[1] >= '0' && v[1] <= '9' {
			return nil, true, stays
		}
		if len(v) < 2 || v[0] != '-' {
			break
		}
		stays = stays || name != "cd" && strings.Contains(v, "n")
		args = args[1:]
	}
	return args, name == "pushd" && len(args) == 0, stays
}

// everywhere is p, an operand with its variables read, as an absolute path
// in each directory the shell may be in. What the shell still has to expand
// stays as written.
func (st *state) everywhere(p string) []string {
	p = st.expand(unquote(p))
	if strings.HasPrefix(p, "/") {
		return []string{p}
	}
	out := make([]string, 0, len(st.may.ds))
	for _, d := range st.may.ds {
		out = append(out, d.cwd+"/"+p)
	}
	return out
}

// follow moves p by segment k of segs, when a cd, pushd, or popd ends it.
func (p *places) follow(segs []Segment, k int, st *state) {
	calls := segs[k].Calls
	if len(calls) == 0 || !movesShell(segs[k], len(calls)-1) {
		return
	}
	words := calls[len(calls)-1].Words
	if i := lead(words); i < len(words) && movesDir(commandName(words[i].Value)) {
		args := words[i+1:]
		// A pin doesn't ask whether another process has the variable.
		if segs[k].shell == 0 {
			args = st.pinWords(args)
		}
		p.move(segs, k, commandName(words[i].Value), args, inChild(words), st.folders)
	}
}
