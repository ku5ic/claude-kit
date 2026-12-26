package bashguard

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"mvdan.cc/sh/v3/expand"
	"mvdan.cc/sh/v3/syntax"
)

const (
	// maxCallText is how much text the guard reads for all the calls to functions
	// in one command, each counted as callText at least, and maxBody how much
	// for one, past what the call feeds it. Functions that hand their arguments on
	// twice double them at each call. Past either, Check asks.
	maxCallText = 1 << 18
	callText    = 128
	maxBody     = 1 << 13
	// maxSelfCalls is how deep a function that calls itself is followed. One
	// whose calls all read the same ends sooner. Past it, Check asks.
	maxSelfCalls = 8
)

// seesThrough are the words before a command's name that leave it a function's:
// in zsh, exec too. command and env, among others, run a program of that name
// instead.
var seesThrough = nameSet("time", "noglob", "nocorrect", "-", "coproc", "exec")

// doubt is why the guard can't tell what a call of a function does, and the rule
// that asks about it. It has no reason when the guard can.
type doubt struct{ reason, rule string }

// callsFunction checks the body of the function name, if the command defines
// it, with c's words as its arguments and what call feeds it as its input.
func (c *command) callsFunction(name string, call Call) error {
	if len(c.st.bodiesOf(name)) == 0 {
		return nil
	}
	in := c.st.inputOf(call, c.st.h.Shell)
	texts, why := c.st.bodyTexts(name, c.args, in, c.st.h.Shell)
	if why.reason != "" {
		c.st.ask(why.reason, why.rule)
	}
	for _, text := range texts {
		if child := c.st.inBody(name, text, in, c.passesOn); child != nil {
			if err := c.st.checkChild(child); err != nil {
				return err
			}
		}
	}
	return nil
}

// bodyTexts is each body of the function name that the command defines, as
// shell reads it, with args in place of its parameters. With nothing in to
// read, one that takes no parameter is left out, since it was checked where it's
// defined, and so is one that a call around this one already gave.
func (st *state) bodyTexts(name string, args []Word, in piped, shell string) (texts []string, why doubt) {
	if st.inFunction() && slices.ContainsFunc(args, func(w Word) bool { return st.readsParams(w, shell) }) {
		return nil, doubt{} // the call of that function gives these, and is checked then
	}
	for _, body := range st.bodiesOf(name) {
		filled, uses, sure := st.withArgs(body, shell, args)
		if uses || in.any() || st.isCopy(name, body) {
			texts = append(texts, filled...)
		}
		if !sure {
			why = doubt{"guard-bash can't tell which arguments this call gives the function " + name + ", so it went unchecked; confirm it", "computed-command"}
		}
	}
	depth := 0
	for o := st; o != nil; o = o.outer {
		if o.called == name {
			depth++
			texts = slices.DeleteFunc(texts, func(text string) bool { return in.around(text) == o.body })
		}
	}
	if len(texts) > 0 && depth >= maxSelfCalls {
		return nil, doubt{"the function " + name + " calls itself more deeply than guard-bash follows; confirm it", "oversized-command"}
	}
	return texts, why
}

// mayName is each name that word, a command's in a function's body, may have by
// a value the command gives one of its variables anywhere.
func (st *state) mayName(word Word) []string {
	var out []string
	for o := st; o != nil; o = o.outer {
		for _, m := range valueRef.FindAllStringSubmatch(word.Value, -1) {
			for _, set := range o.names().sets[m[1]+m[2]] {
				out = append(out, strings.Fields(strings.Replace(word.Value, m[0], set.value, 1))...)
			}
		}
	}
	return out
}

// inFunction is whether the segment being checked is in a function's body as
// it's defined, before any call gives it arguments.
func (st *state) inFunction() bool { return st.segs[st.at].fn != 0 }

// bodiesOf is the source of each body the command, or one that runs it, gives
// the function name.
func (st *state) bodiesOf(name string) []string {
	var out []string
	for o := st; o != nil; o = o.outer {
		out = slices.Concat(out, o.calls.sources[name], o.copied()[name])
	}
	return unique(out)
}

// isCopy is whether body is one that zsh's functions gives name.
func (st *state) isCopy(name, body string) bool {
	return slices.Contains(st.copied()[name], body) || st.outer != nil && st.outer.isCopy(name, body)
}

// definesAny is whether the command, or one that runs it, defines a function.
func (st *state) definesAny() bool {
	for o := st; o != nil; o = o.outer {
		if len(o.calls.sources)+len(o.copied()) > 0 {
			return true
		}
	}
	return false
}

// copied is st's copies: the bodies that functions -c from to, and
// functions[to]=text, give a name.
func (st *state) copied() map[string][]string {
	if st.copies != nil {
		return st.copies
	}
	st.copies = map[string][]string{}
	add := func(name string, bodies ...string) { st.copies[name] = unique(append(st.copies[name], bodies...)) }
	for _, seg := range st.segs {
		for _, call := range seg.Calls {
			for _, c := range st.copiesIn(seg, call) {
				if c.from != "" {
					add(c.to, st.bodiesOf(c.from)...)
				} else if c.body != "" {
					add(c.to, "{ "+c.body+"\n}")
				}
			}
		}
	}
	return st.copies
}

// bodyCopy is a body that zsh's functions gives the name to: that of the
// function from, or body. unread is whether an expansion gives one of them.
type bodyCopy struct {
	to, from, body string
	unread         bool
}

// functionBody is a value that is one function's body, $functions[f].
var functionBody = regexp.MustCompile(`^\$\{?functions\[([^]$` + "`" + `]+)\]\}?$`)

// copiesIn is each bodyCopy that call, one of seg's, makes.
func (st *state) copiesIn(seg Segment, call Call) []bodyCopy {
	if !st.mayBeZsh() {
		return nil
	}
	if c := (staged{Call: call}).command(); c.name == "functions" {
		ops := c.operands()
		if len(ops) != 2 || !slices.ContainsFunc(c.values(), func(v string) bool { return shortCluster(v, "c") }) {
			return nil
		}
		return []bodyCopy{{to: ops[1], from: ops[0], unread: slices.ContainsFunc(c.args, func(w Word) bool { return !w.literal })}}
	}
	if !slices.ContainsFunc(call.Assigns, func(a string) bool { return strings.HasPrefix(a, "functions=") }) || call.end > len(seg.src) {
		return nil
	}
	return copiesSet(seg.src[call.start:call.end])
}

// copiesSet is each bodyCopy that src, assignments alone, makes.
func copiesSet(src string) []bodyCopy {
	file, err := parseIn(syntax.LangZsh, src)
	if err != nil {
		return nil
	}
	var out []bodyCopy
	syntax.Walk(file, func(n syntax.Node) bool {
		a, ok := n.(*syntax.Assign)
		switch {
		case !ok || a.Name == nil || a.Name.Value != "functions":
		case a.Index != nil && a.Value != nil:
			out = append(out, copyOf(strings.Trim(src[a.Index.Pos().Offset():a.Index.End().Offset()], `"'`), wordOf(src, a.Value)))
		case a.Array != nil: // functions=(name body name body)
			for pair := range slices.Chunk(a.Array.Elems, 2) {
				if len(pair) == 2 && pair[0].Value != nil && pair[1].Value != nil {
					out = append(out, copyOf(wordValue(src, pair[0].Value), wordOf(src, pair[1].Value)))
				}
			}
		}
		return true
	})
	return out
}

// copyOf is the bodyCopy that gives value, a body or one of functions' own, to
// the name to.
func copyOf(to string, value Word) bodyCopy {
	c := bodyCopy{to: to, body: value.Value}
	if m := functionBody.FindStringSubmatch(value.Value); m != nil {
		c.from, c.body = m[1], ""
	}
	c.unread = strings.ContainsAny(to, "$`") || c.from == "" && !value.literal
	return c
}

// askUnreadCopy asks when call, one of seg's, gives a function a body or a name
// that the guard can't read.
func (st *state) askUnreadCopy(seg Segment, call Call) {
	if slices.ContainsFunc(st.copiesIn(seg, call), func(c bodyCopy) bool { return c.unread }) {
		st.ask("this gives a function a body guard-bash can't read, so its calls would go unchecked; confirm it", "computed-command")
	}
}

// mayBeZsh is whether the shell that runs the command may be zsh. The state of a
// write walk, which has no hook, doesn't say.
func (st *state) mayBeZsh() bool {
	return st.h == nil || shellLang(st.h.Shell) == syntax.LangZsh
}

// inBody is a state to check text in, the body of the function name with a call's
// arguments in place, once it's fed in. passes gives it the variables it starts
// with. It's nil when the guard has read too much, and then Check asks.
func (st *state) inBody(name, text string, in piped, passes func(st *shellVars, cmd string, segs []Segment)) *state {
	whole := in.around(text)
	if *st.callsLeft -= callText + len(whole); *st.callsLeft < 0 || len(text) > maxBody {
		st.ask("the functions here call each other too often, or with too much, for guard-bash to check every call; confirm it", "oversized-command")
		return nil
	}
	p := parseInner(whole, st.h.Shell, false, passes)
	if p.unparsed {
		st.ask("guard-bash could not read the function "+name+" with these arguments, so it went unchecked; confirm it", "unparsed")
	}
	child := st.child(false)
	child.called, child.body = name, whole
	child.script, child.marks = st.script, st.marks
	passes(&child.shellVars, whole, p.segs)
	return child
}

// functions adds what the function that call's i-th word names, if any, writes.
func (w *writeWalk) functions(call Call, i int, ds []dirs) {
	word := call.Words[i]
	for _, fields := range append(w.st.varFields(w.st.segs[w.st.at], word), []string{word.Value}) {
		if len(w.st.bodiesOf(fields[0])) == 0 {
			continue
		}
		in := w.st.inputOf(call, w.shell)
		texts, _ := w.st.bodyTexts(fields[0], call.Words[i+1:], in, w.shell)
		for _, text := range texts {
			w.runBody(fields[0], text, in, ds, call.envFor(len(call.Words)))
		}
	}
}

// runBody adds what text, the body of the function name with a call's arguments
// in place, writes when it's fed in and called in one of ds with env.
func (w *writeWalk) runBody(name, text string, in piped, ds []dirs, env []envChange) {
	whole := in.around(text)
	if w.limits.runs -= len(ds) + len(whole)/callText; w.limits.runs < 0 || len(text) > maxBody {
		w.full = true
		return
	}
	inherit := func(st *shellVars, cmd string, segs []Segment) { st.inherit(&w.st.shellVars, cmd, segs, env) }
	p := parseInner(whole, w.shell, false, inherit)
	st := &state{dirs: w.st.dirs, h: w.st.h, outer: w.st, called: name, body: whole}
	inherit(&st.shellVars, whole, p.segs)
	w.child(st, ds, p.unparsed)
}

// counts is how many arguments the body file tells apart by their place, from
// the first on: the most it names by number or drops, or all of them when it
// counts from the end.
func (b *binder) counts(file *syntax.File) int {
	most := 0
	reads := func(at syntax.Pos, n int) {
		if n < 0 {
			n = len(b.args)
		}
		for _, c := range b.changes {
			if int(at.Offset()) >= c.after {
				n += c.n
			}
		}
		most = max(most, n)
	}
	syntax.Walk(file, func(n syntax.Node) bool {
		p, ok := n.(*syntax.ParamExp)
		if !ok {
			return true
		}
		name, list := b.parameter(p)
		if !list {
			if number, err := strconv.Atoi(name); err == nil {
				reads(p.Pos(), number)
			}
			return true
		}
		from, to := 0, 0
		if p.Slice != nil {
			from, _ = plainNumber(p.Slice.Offset)
		}
		if p.Index != nil {
			from, to, _ = indexEnds(b.source(p.Index))
		}
		reads(p.Pos(), from)
		reads(p.Pos(), to)
		return true
	})
	return most
}

// maxArgReadings caps how many ways the guard counts one call's arguments. Past
// it, Check asks.
const maxArgReadings = 64

// argReadings is args as a body that tells the first n apart by their place may
// get them, once for each number of words that an argument may turn into. sure
// is false when there are too many ways.
func (b *binder) argReadings(args []Word, n int) (readings [][]Word, sure bool) {
	var each []Word
	for i, arg := range args {
		if len(each) >= n {
			each = append(each, args[i:]...)
			break
		}
		each = append(each, b.listed(arg)...)
	}
	readings = [][]Word{nil}
	// One with nothing after it but its like moves no other.
	last := len(each) - 1
	for last >= 0 && !b.oneWord(each[last]) {
		last--
	}
	for i, arg := range each {
		turns := [][]Word{{arg}}
		if i < n && !b.oneWord(arg) {
			turns = append(turns, b.turnsInto(arg, n-i, i < last)...)
		}
		if len(readings)*len(turns) > maxArgReadings {
			return [][]Word{each}, false
		}
		next := make([][]Word, 0, len(readings)*len(turns))
		for _, before := range readings {
			for _, words := range turns {
				next = append(next, slices.Concat(before, words))
			}
		}
		readings = next
	}
	return readings, true
}

// listed is each word the {a,b} lists in arg make of it, or arg alone. Past
// maxArgReadings of them, arg stands for the rest.
func (b *binder) listed(arg Word) []Word {
	if arg.literal || !strings.Contains(arg.Raw, "{") {
		return []Word{arg}
	}
	_, words := parseWords(b.lang, arg.Raw)
	if len(words) != 1 || !syntax.SplitBraces(words[0]) {
		return []Word{arg}
	}
	var out strings.Builder
	n := 0
	for word, err := range expand.BracesSeq(nil, words[0]) {
		if n++; err != nil || n > maxArgReadings {
			out.WriteString(" " + arg.Raw)
			break
		}
		out.WriteString(" ")
		if err := syntax.NewPrinter().Print(&out, word); err != nil {
			return []Word{arg}
		}
	}
	each, _ := wordsIn(b.lang, out.String())
	return each
}

// oneWord is whether the shell surely makes one word of w.
func (b *binder) oneWord(w Word) bool {
	if w.literal {
		return true
	}
	_, words := parseWords(b.lang, w.Raw)
	return len(words) == 1 && !slices.ContainsFunc(words[0].Parts, func(part syntax.WordPart) bool {
		switch p := part.(type) {
		case *syntax.Lit:
			return strings.ContainsAny(p.Value, "*?[")
		case *syntax.SglQuoted, *syntax.ArithmExp, *syntax.ProcSubst:
			return false
		case *syntax.ParamExp:
			return p.Param == nil || !knownName(p.Param.Value)
		case *syntax.DblQuoted:
			return slices.ContainsFunc(p.Parts, func(inner syntax.WordPart) bool {
				p, ok := inner.(*syntax.ParamExp)
				return ok && (splitsQuoted(p) || p.Flags != nil || p.Param != nil && p.Param.Value == "@" || p.Index != nil)
			})
		}
		return true
	})
}

// turnsInto is what else arg may turn into: each value the command gives it, as
// the shell splits that, and unless those are all it may hold, no word, and
// copies of it up to most in all. counts is whether a word after it has a place
// to lose.
func (b *binder) turnsInto(arg Word, most int, counts bool) [][]Word {
	st := b.st
	var out [][]Word
	known := false
	if varRef.MatchString(arg.Value) {
		for _, fields := range st.varFields(st.segs[st.at], arg) {
			known = !substituted(strings.Join(fields, " "))
			if !known {
				break
			}
			if len(fields) > 1 {
				words := make([]Word, 0, len(fields))
				for _, field := range fields {
					words = append(words, fileWord(field))
				}
				out = append(out, words)
			}
		}
	}
	if !counts {
		return out
	}
	if onlyVariables(arg) && st.mayBeNothing(arg) || !onlyVariables(arg) && !strings.HasPrefix(arg.Raw, `"`) {
		out = append(out, nil)
	}
	if known || b.scalar(arg) {
		return out
	}
	for n := 2; n <= most; n++ {
		out = append(out, slices.Repeat([]Word{arg}, n))
	}
	return out
}

// scalar is whether arg is one variable that zsh, which splits none, reads as
// one word at the most.
func (b *binder) scalar(arg Word) bool {
	m := varRef.FindStringSubmatch(arg.Value)
	return b.lang == syntax.LangZsh && m != nil && !b.st.names().hidden[m[1]+m[2]]
}
