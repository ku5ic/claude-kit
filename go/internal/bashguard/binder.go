package bashguard

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

// binder puts a call's arguments in a function's body, which lang reads. changes
// are the shifts and sets that surely run, in order. From lost on, -1 for
// nowhere, more may have run, and extra is how many arguments they dropped in the
// reading at hand. unknown is whether something there may give the function other
// arguments, unplaced whether body reads one the guard can't put in its place,
// and docEnd what ends the heredoc at hand.
type binder struct {
	st       *state
	body     string
	lang     syntax.LangVariant
	args     []Word
	changes  []argChange
	lost     int
	extra    int
	unknown  bool
	unplaced bool
	docEnd   string
	edits    []parameter
	uses     bool
}

// argChange is a shift that drops n arguments, or a set that puts given in place
// of them all, for what's past offset after, up to until when it only surely ran
// in its own chain, 0 for the rest.
type argChange struct {
	after, n, until int
	sets            bool
	given           []Word
}

// withArgs is body, a function's as shell reads it, with args in place of each
// parameter the guard can tell, once for each number of them that an argument
// may turn into or that shifts it can't count may have dropped. uses is whether
// body reads any parameter, and sure whether the guard can tell each one it has
// to.
func (st *state) withArgs(body, shell string, args []Word) (texts []string, uses, sure bool) {
	lang := shellLang(shell)
	file, err := parseIn(lang, body)
	if err != nil {
		return []string{body}, true, true
	}
	b := &binder{st: st, body: body, lang: lang, args: args, lost: -1}
	b.readChanges(topStmts(file.Stmts))
	readings, sure := b.argReadings(args, b.counts(file))
	for _, b.args = range readings {
		drops := 1
		if b.lost >= 0 && !b.unknown {
			drops += len(b.args)
			for _, c := range b.changes {
				drops = max(drops, 1+len(c.given))
			}
		}
		for b.extra = range drops {
			b.edits = nil
			syntax.Walk(file, func(n syntax.Node) bool { return b.visit(n, splits) })
			text := b.edited("", 0, len(body))
			if _, err := parseIn(lang, text); err != nil {
				text = b.edited(":", 0, len(body)) // "$@" alone, with no arguments, runs nothing
			}
			texts = append(texts, text)
		}
	}
	return unique(texts), b.uses, sure && !b.unplaced
}

// source is n's text in the body, less the spaces around it.
func (b *binder) source(n syntax.Node) string {
	return strings.TrimSpace(b.body[n.Pos().Offset():n.End().Offset()])
}

// edited is b's body from one offset up to another with its edits made, and
// none in place of an empty one.
func (b *binder) edited(none string, from, to int) string {
	slices.SortFunc(b.edits, func(x, y parameter) int { return x.from - y.from })
	var out strings.Builder
	end := from
	for _, e := range b.edits {
		if e.from < end {
			continue
		}
		out.WriteString(b.body[end:e.from])
		out.WriteString(cmp.Or(e.before, none))
		end = e.to
	}
	return out.String() + b.body[end:to]
}

// readsParams is whether word, as shell reads it, expands a parameter.
func (st *state) readsParams(word Word, shell string) bool {
	if word.literal || !params.MatchString(word.Value) {
		return false
	}
	_, uses, _ := st.withArgs(": "+word.Raw, shell, nil)
	return uses
}

// topStmts is each statement of a body's { } or ( ), or the body's own.
func topStmts(stmts []*syntax.Stmt) []*syntax.Stmt {
	if len(stmts) != 1 || stmts[0].Background || stmts[0].Negated {
		return stmts
	}
	switch cmd := stmts[0].Cmd.(type) {
	case *syntax.Block:
		return cmd.Stmts
	case *syntax.Subshell:
		return cmd.Stmts
	}
	return stmts
}

// readChanges finds each shift and set in stmts, a body's top ones, up to one the
// guard can't read, in a loop or a branch or by an expansion, and whether
// anything may give the function other arguments.
func (b *binder) readChanges(stmts []*syntax.Stmt) {
	lose := func(at syntax.Pos) {
		if b.lost < 0 {
			b.lost = int(at.Offset())
		}
	}
	for _, s := range stmts {
		for i, part := range chain(s) {
			change, plain := b.plainChange(part)
			shifts, sets := b.movesIn(part)
			switch {
			case plain && b.lost < 0:
				change.after = int(part.End().Offset())
				if i > 0 {
					change.until = int(s.End().Offset())
					lose(s.End()) // past the chain, it may not have run
					b.unknown = b.unknown || change.sets
				}
				b.changes = append(b.changes, change)
			case sets:
				lose(part.Pos())
				b.unknown = true
			case shifts:
				lose(part.Pos())
			}
		}
	}
}

// chain is the statements that s joins with &&, or s alone.
func chain(s *syntax.Stmt) []*syntax.Stmt {
	if bin, ok := s.Cmd.(*syntax.BinaryCmd); ok && bin.Op == syntax.AndStmt && !s.Negated && !s.Background {
		return append(chain(bin.X), chain(bin.Y)...)
	}
	return []*syntax.Stmt{s}
}

// movesIn is whether any command in s may be a shift, and whether one may give
// the function other arguments: a set, or a source or eval, whose text may do
// so. In zsh, setting argv or a number does too.
func (b *binder) movesIn(s *syntax.Stmt) (shifts, sets bool) {
	syntax.Walk(s, func(n syntax.Node) bool {
		if call, ok := n.(*syntax.CallExpr); ok {
			names, rest := b.runs(call)
			shifts = shifts || slices.Contains(names, "shift")
			sets = sets || slices.ContainsFunc(names, func(name string) bool {
				return name == "eval" || isSource(name) || name == "set" && givesArgs(rest) || b.zsh() && fillsArgs(name, rest)
			})
		}
		sets = sets || slices.ContainsFunc(namesSet(n), b.argName)
		_, inner := n.(*syntax.FuncDecl)
		return !inner
	})
	return shifts, sets
}

// namesSet is each variable that n, one node of a command, sets by itself: an
// assignment, a for's or select's own, and ${1:=x}.
func namesSet(n syntax.Node) []string {
	var names []*syntax.Lit
	switch v := n.(type) {
	case *syntax.Assign:
		names = append(names, v.Name)
	case *syntax.WordIter:
		names = append(slices.Clip(v.Names), v.Name)
	case *syntax.ParamExp:
		if v.Exp != nil && (v.Exp.Op == syntax.AssignUnset || v.Exp.Op == syntax.AssignUnsetOrNull) {
			names = append(names, v.Param)
		}
	}
	var out []string
	for _, name := range names {
		if name != nil {
			out = append(out, name.Value)
		}
	}
	return out
}

// zsh is whether zsh reads the body.
func (b *binder) zsh() bool { return b.lang == syntax.LangZsh }

// argNumber is a name that zsh reads as an argument's number.
var argNumber = regexp.MustCompile(`^[0-9]+$`)

// argName is whether setting name sets the function's own arguments, as only
// zsh has it.
func (b *binder) argName(name string) bool {
	return b.zsh() && (name == "argv" || argNumber.MatchString(name))
}

// argSet is a word that sets an argument by its number in zsh, 1=x, which the
// parser reads as a command.
var argSet = regexp.MustCompile(`^[0-9]+\+?=`)

// fillsArgs is whether zsh's name, a command with words after it, may change the
// arguments of the function it's in, set and shift aside.
func fillsArgs(name string, words []Word) bool {
	_, fills := fillers[name]
	switch {
	case argSet.MatchString(name), name == "zparseopts":
		return true
	case name == "shift":
		return slices.ContainsFunc(words, func(w Word) bool { return strings.HasPrefix(w.Value, "-") }) // -p drops the last ones
	case !fills && name != "unset":
		return false
	}
	return slices.ContainsFunc(words, func(w Word) bool { return w.Value == "argv" || w.Value == "-vargv" }) || slices.ContainsFunc(namesIn(name, words), argNumber.MatchString)
}

// namesIn is each of words that zsh's name, a filler, may take as a variable's
// name: the one after a -v for a filler that has it, and for any other each that
// is no option's value, as the 1 of read -t 1 is.
func namesIn(name string, words []Word) []string {
	var out []string
	before := ""
	for _, w := range words {
		if flag := fillers[name]; flag != "" && before == "-"+flag || flag == "" && !shortCluster(before, "tnNkuCdOsc") {
			out = append(out, w.Value)
		}
		before = w.Value
	}
	return out
}

// givesArgs is whether a set with words gives the shell new arguments, past its
// options and the name an -o takes.
func givesArgs(words []Word) bool {
	for i := 0; i < len(words); i++ {
		v := words[i].Value
		if !words[i].literal || v == "--" || v == "-" || !strings.HasPrefix(v, "-") && !strings.HasPrefix(v, "+") {
			return true
		}
		i += boolInt(strings.HasSuffix(v, "o"))
	}
	return false
}

// givenBy is the arguments a set with words gives. ok is false when the guard
// can't read one.
func (b *binder) givenBy(words []Word) (given []Word, ok bool) {
	i := 0
	for ; i < len(words) && len(words[i].Value) > 1 && strings.ContainsAny(words[i].Value[:1], "-+") && words[i].literal; i++ {
		switch v := words[i].Value; {
		case v == "--":
			return words[i+1:], allLiteral(words[i+1:])
		case b.zsh() && v == "-A":
			return words[min(i+2, len(words)):], i+1 < len(words) && b.argName(words[i+1].Value) && allLiteral(words)
		case strings.HasSuffix(v, "o"):
			i++
		}
	}
	return words[min(i, len(words)):], allLiteral(words)
}

// allLiteral is whether the shell passes each of words as written.
func allLiteral(words []Word) bool {
	return !slices.ContainsFunc(words, func(w Word) bool { return !w.literal })
}

// runs is each name call's command may have, past a builtin or command before
// it and their options, and the words after that.
func (b *binder) runs(call *syntax.CallExpr) (names []string, rest []Word) {
	words := wordsOf(b.body, call.Args)
	for len(words) > 0 && (words[0].Value == "builtin" || words[0].Value == "command" || seesThrough[words[0].Value]) {
		words = words[1:]
		for len(words) > 0 && strings.HasPrefix(words[0].Value, "-") {
			words = words[1:]
		}
	}
	switch {
	case len(words) == 0:
		return nil, nil
	case words[0].literal:
		names = []string{words[0].Value}
	case params.MatchString(words[0].Value):
		for _, arg := range b.args {
			names = append(names, paramRef.ReplaceAllLiteralString(words[0].Value, arg.Value))
		}
		rest = slices.Clone(b.args)
	default:
		names = b.st.mayName(words[0])
	}
	return names, append(rest, words[1:]...)
}

// plainChange is what s does to the arguments, for a shift alone or with a
// number, or a set to words the guard can read. A function by either name takes
// the builtin's place.
func (b *binder) plainChange(s *syntax.Stmt) (change argChange, ok bool) {
	call, isCall := s.Cmd.(*syntax.CallExpr)
	if !isCall || s.Negated || s.Background || len(s.Redirs) > 0 {
		return change, false // a redirect that fails keeps it from running
	}
	if len(call.Args) == 0 {
		return b.arraySet(call.Assigns)
	}
	name := call.Args[0].Lit()
	if len(call.Assigns) > 0 || name != "shift" && name != "set" || len(b.st.bodiesOf(name)) > 0 {
		return change, false
	}
	words := wordsOf(b.body, call.Args[1:])
	if name == "set" {
		if !givesArgs(words) {
			return change, false
		}
		given, ok := b.givenBy(words)
		return argChange{sets: true, given: given}, ok
	}
	if len(words) == 0 {
		return argChange{n: 1}, true
	}
	n, err := strconv.Atoi(words[0].Value)
	return argChange{n: n}, len(words) == 1 && err == nil && n >= 0
}

// arraySet is what assigns do to the arguments, for argv=(x y) in zsh.
func (b *binder) arraySet(assigns []*syntax.Assign) (change argChange, ok bool) {
	if !b.zsh() || len(assigns) != 1 || assigns[0].Name == nil || assigns[0].Name.Value != "argv" || assigns[0].Array == nil || assigns[0].Append {
		return change, false
	}
	var words []*syntax.Word
	for _, e := range assigns[0].Array.Elems {
		if e.Index != nil || e.Value == nil {
			return change, false
		}
		words = append(words, e.Value)
	}
	given := wordsOf(b.body, words)
	return argChange{sets: true, given: given}, allLiteral(given)
}

// visit adds an edit for each parameter in n, read in the place at, and is
// whether syntax.Walk goes on below n.
func (b *binder) visit(n syntax.Node, at place) bool {
	below := func(node syntax.Node, at place) {
		if node != nil {
			syntax.Walk(node, func(n syntax.Node) bool { return b.visit(n, at) })
		}
	}
	switch v := n.(type) {
	case *syntax.FuncDecl:
		return false // it has arguments of its own
	case *syntax.ArithmExp, *syntax.ArithmCmd, *syntax.LetClause:
		// Its parameters are numbers either way, but a command in it runs.
		syntax.Walk(n, func(inner syntax.Node) bool {
			if inner == nil || !isSubst(inner) {
				return true
			}
			below(inner, splits)
			return false
		})
		return false
	case *syntax.TestClause, *syntax.CaseClause:
		b.compared(n)
		return false
	case *syntax.ForClause:
		b.loop(v)
	case *syntax.Assign:
		if v.Value != nil {
			below(v.Value, whole)
			return false
		}
	case *syntax.Redirect:
		below(v.Word, whole)
		if v.Hdoc != nil {
			b.docEnd = wordValue(b.body, v.Word)
			b.inQuotes(v.Hdoc.Parts, heredoc)
		}
		return false
	case *syntax.DblQuoted:
		if !b.quotedAlone(v, at) {
			b.inQuotes(v.Parts, quoted)
		}
		return false
	case *syntax.ParamExp:
		return !b.param(v, int(v.Pos().Offset()), int(v.End().Offset()), at)
	}
	return true
}

// left is the arguments still there at offset at, after each change before it. ok
// is false when the guard can't tell.
func (b *binder) left(at int) (args []Word, ok bool) {
	args = b.args
	for _, c := range b.changes {
		switch {
		case at < c.after || c.until != 0 && at >= c.until:
		case c.sets:
			args = c.given
		case c.n <= len(args):
			args = args[c.n:]
		}
	}
	if b.lost < 0 || at < b.lost {
		return args, true
	}
	return args[min(b.extra, len(args)):], !b.unknown
}

// parameter is which of the function's arguments p names: its number, # for how
// many there are, "" for none, or all of them when list is true. zsh takes every
// digit of $10, which its parser reads as $1 and a 0.
func (b *binder) parameter(p *syntax.ParamExp) (name string, list bool) {
	if p.Param == nil {
		return "", false
	}
	name = p.Param.Value
	switch {
	case name == "@" || name == "*" || name == "argv" && b.zsh():
		return name, true
	case name == "#":
		return name, false
	case !argNumber.MatchString(name) || name == "0":
		return "", false
	}
	if p.Short && p.Index == nil && b.zsh() {
		after := b.body[p.End().Offset():]
		name += after[:len(after)-len(strings.TrimLeft(after, "0123456789"))]
	}
	return name, false
}

// param adds the edit for p, which stands at from up to to in the place at. It
// is false for a variable, and for a parameter the guard can't tell.
func (b *binder) param(p *syntax.ParamExp, from, to int, at place) bool {
	name, list := b.parameter(p)
	if name == "" {
		return false
	}
	b.uses = true
	args, ok := b.left(from)
	if !ok || name == "#" && !plainParam(p) {
		return false
	}
	text := strconv.Itoa(len(args))
	if name != "#" {
		if args, list, ok = b.picked(p, name, args, list); !ok {
			return false
		}
		if !list {
			to += len(name) - len(p.Param.Value)
		}
		if text, ok = b.expand(p, args, list, at); !ok {
			if args, ok = b.operated(p, args, list); ok {
				text, ok = b.placed(args, at, list)
			}
		}
	}
	if ok {
		b.edits = append(b.edits, parameter{from: from, to: to, before: text})
	}
	return ok
}

// picked is which of args p names, one by its number, or all or some of them
// when list is true, and whether that's still a list. ok is false when the guard
// can't tell which.
func (b *binder) picked(p *syntax.ParamExp, name string, args []Word, list bool) (out []Word, still, ok bool) {
	switch {
	case list && p.Index == nil:
		return args, true, true
	case list:
		out, still, ok = indexed(b.source(p.Index), args)
		b.unplaced = b.unplaced || !ok
		return out, still, ok
	}
	number, err := strconv.Atoi(name)
	if err != nil || p.Index != nil {
		return nil, false, false
	}
	return args[min(number-1, len(args)):min(number, len(args))], false, true
}
