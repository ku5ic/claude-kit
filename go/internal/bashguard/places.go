package bashguard

import (
	"regexp"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/guard"
)

// places is every directory the shell may be in at one segment, where dirs
// follows one guess. A rule that blocks by where a path lands reads it, so
// a cd that may not have run can't hide the path. saved holds what a
// subshell started with, for when it ends, stack what each pushd left, and
// unsure the moves that may not have run. visited is each directory it was
// in, which zsh's auto_pushd puts on the stack. popUnsure is true once a pushd or
// popd was one of them, and full once the directories pass maxPlaces. fn is the
// function whose body it's in, 0 for none, and outside where it was before that.
type places struct {
	ds        []dirs
	visited   []dirs
	stack     [][]dirs
	saved     []scopePlaces
	unsure    []unsureMove
	popUnsure bool
	full      bool
	fn        int
	outside   []dirs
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
// can double them. Check asks past it, and fullPlaces are still followed, for a
// write there that blocks.
const (
	maxPlaces  = 256
	fullPlaces = 32
)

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

// enterBody readies p for a segment in the body of function fn, 0 for none. Past
// a body, it drops each folder a parameter named there, since a call of that
// function reads it with its own arguments (followCalled).
func (p *places) enterBody(fn int) {
	if fn == p.fn {
		return
	}
	if p.fn != 0 {
		p.ds = slices.DeleteFunc(p.ds, func(d dirs) bool {
			return paramRef.MatchString(d.cwd) && !slices.ContainsFunc(p.outside, func(o dirs) bool { return o.cwd == d.cwd })
		})
	}
	if len(p.ds) == 0 {
		p.ds = p.outside
	}
	p.fn, p.outside = fn, slices.Clone(p.ds)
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

// add adds ds, each directory once, up to maxPlaces. Two with the same cwd differ
// by the one before it, until there are too many to keep them apart.
func (p *places) add(ds []dirs) {
	seen := map[[2]string]bool{}
	p.ds = slices.DeleteFunc(slices.Concat(ds, p.ds), func(d dirs) bool {
		key := [2]string{d.cwd, d.prev}
		was := seen[key]
		seen[key] = true
		return was
	})
	if len(p.ds) > maxPlaces {
		p.ds = oncePerFolder(p.ds)
	}
	if p.full = p.full || len(p.ds) > maxPlaces; p.full && len(p.ds) > fullPlaces {
		// Each folder below another costs more to look up than that one.
		slices.SortStableFunc(p.ds, func(a, b dirs) int { return len(a.cwd) - len(b.cwd) })
		p.ds = p.ds[:fullPlaces]
	}
}

// oncePerFolder is ds with one for each cwd. Where several led there, a cd - from
// it goes to a folder the guard can't read.
func oncePerFolder(ds []dirs) []dirs {
	const unread = "/$OLDPWD"
	at := map[string]int{}
	var out []dirs
	for _, d := range ds {
		if i, ok := at[d.cwd]; ok {
			out[i].prev = unread
			continue
		}
		at[d.cwd] = len(out)
		out = append(out, d)
	}
	return out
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
		from := ds[i/len(folders)]
		folder := pwdRead(folders[i%len(folders)], from.cwd)
		out[i] = from
		out[i].cd([]Word{{Value: folder}})
		if hidesUnread(from, folder, out[i].cwd) {
			out[i].cwd += "/$()"
		}
	}
	return out, n > maxPlaces
}

// hidesUnread is whether to, where a cd from from to folder leads, lost the part
// of either that the guard can't read, as a .. after it does.
func hidesUnread(from dirs, folder, to string) bool {
	at := guard.ExpandHome(from.home, folder)
	if folder != "-" && !strings.HasPrefix(at, "/") {
		at = from.cwd + "/" + at
	}
	return expands(at) && !expands(to) && !topCommand.MatchString(folder)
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
		if path := d.cwd + "/" + p; !slices.Contains(out, path) {
			out = append(out, path)
		}
	}
	return out
}

// follow moves p by segment k of segs, when a cd, pushd, or popd ends it, or a
// function that runs one.
func (p *places) follow(segs []Segment, k int, st *state) {
	words := mover(segs[k])
	if len(words) == 0 {
		return
	}
	if name := commandName(words[0].Value); movesDir(name) {
		args := words[1:]
		// A pin doesn't ask whether another process has the variable.
		if segs[k].shell == 0 {
			args = st.pinWords(args)
		}
		p.move(segs, k, name, args, inChild(lastCall(segs[k]).Words), st.folders)
	}
	if !inChild(lastCall(segs[k]).Words) {
		p.followCalled(segs, k, st)
	}
}

// lastCall is the last command of seg, which has one.
func lastCall(seg Segment) Call { return seg.Calls[len(seg.Calls)-1] }

// mover is the words, from its name on, of the command that ends seg, when it can
// move the shell; none otherwise.
func mover(seg Segment) []Word {
	if len(seg.Calls) == 0 || !movesShell(seg, len(seg.Calls)-1) {
		return nil
	}
	words := lastCall(seg).Words
	return words[lead(words):]
}

// followCalled adds each folder that the functions called by the command that
// ends segment k of segs move to, any of which may not have run.
func (p *places) followCalled(segs []Segment, k int, st *state) {
	seg := segs[k]
	seg.Calls = seg.Calls[len(seg.Calls)-1:]
	called := st.calledBy(seg)
	if len(called) == 0 {
		return
	}
	given := slices.Clone(mover(seg)[1:])
	for _, j := range called {
		if words := mover(segs[j]); len(words) > 0 && (words[0].Value == "set" || len(st.functionsOf(segs[j], lastCall(segs[j]))) > 0) {
			given = append(given, words[1:]...)
		}
	}
	defer func() { st.at = k }()
	for _, j := range called {
		words := mover(segs[j])
		if len(words) == 0 || !movesDir(commandName(words[0].Value)) {
			continue
		}
		st.at = j
		was := unsureMove{ds: slices.Clone(p.ds), stack: slices.Clone(p.stack)}
		p.ran(commandName(words[0].Value), words[1:], was.ds, func(w Word) []string { return st.foldersGiven(w, given) })
		p.stay(was)
	}
}

// plainParams is a parameter of the shell with no operator, as $1 or ${@}.
var plainParams = regexp.MustCompile(`\$(?:[0-9@*]|\{[0-9@*]\})`)

// onlyParams is a word that is the shell's parameters and nothing else.
var onlyParams = regexp.MustCompile(`^(?:` + plainParams.String() + `)$`)

// passedOn is given, the arguments of calls that run one another, with each that
// builds on a parameter, as in "$1/x", read with each of the others in its place.
// One with an operator stays unread, and one that is only a parameter adds nothing.
func passedOn(given []Word) []Word {
	var out, builds []Word
	for _, arg := range given {
		switch {
		case arg.literal || !plainParams.MatchString(arg.Value):
			out = append(out, arg)
		case !onlyParams.MatchString(arg.Value):
			builds = append(builds, arg)
		}
	}
	// Each call in a chain may build on what the one before it passed.
	last := out
	for range builds {
		last = last[:min(len(last), maxPlaces)]
		next := make([]Word, 0, len(last)*len(builds))
		for _, arg := range builds {
			for _, value := range last {
				next = append(next, withParams(arg, value))
			}
		}
		out, last = append(out, next...), next
	}
	return out
}

// withParams is w with arg in place of each parameter it reads.
func withParams(w, arg Word) Word {
	read := func(text string) string { return plainParams.ReplaceAllLiteralString(text, arg.Value) }
	return Word{Value: read(w.Value), Raw: read(w.Raw)}
}

// foldersGiven is folders for w, a word in a function's body, with each argument
// in given in place of the parameters it reads. One with an operator, as in
// ${1:-x}, stays unread.
func (st *state) foldersGiven(w Word, given []Word) []string {
	if !w.literal {
		w.Value, w.Raw = st.setInBody(w.Value, st.at), st.setInBody(w.Raw, st.at)
	}
	if w.literal || !plainParams.MatchString(w.Value) {
		return st.folders(w)
	}
	given = passedOn(given)
	if len(given) == 0 {
		given = []Word{{}}
	}
	var out []string
	for _, arg := range given {
		out = append(out, st.folders(withParams(w, arg))...)
	}
	return out
}

// setInBody is text, read at segment at of a function, with the value the function
// itself gives each variable that it surely sets first, whatever a call before
// this one left there. Any other stays as written.
func (st *state) setInBody(text string, at int) string {
	return pinRefs.ReplaceAllStringFunc(text, func(ref string) string {
		name := strings.Trim(ref, "${}")
		from, value, ok := st.lastInBody(name, at)
		if *st.holdsLeft -= len(value) + 1; !ok || *st.holdsLeft <= 0 {
			return ref
		}
		return st.setInBody(value, from)
	})
}

// lastInBody is the value that a function whose segment at reads name surely gave
// it last, and the segment that did. ok is false when something else may have.
func (st *state) lastInBody(name string, at int) (from int, value string, ok bool) {
	seg := st.segs[at]
	from = -1
	for _, set := range st.calls.sets[name] {
		switch fn := st.segs[set.at].fn; {
		case fn == seg.fn && set.at < at:
			from = set.at
		case fn != seg.fn && fn != 0:
			return 0, "", false // a function it calls may set it
		}
	}
	if seg.fn == 0 || from < 0 || !within(st.segs[from].scopes, seg.scopes) || !st.shellVars.ran(from, at) || st.filled(name, at, map[string]bool{}) {
		return 0, "", false
	}
	value, ok = assigned(st.segs[from])[name]
	return from, value, ok && !slices.ContainsFunc(st.segs[from].Calls, func(c Call) bool { return slices.Contains(c.appends, name) })
}
