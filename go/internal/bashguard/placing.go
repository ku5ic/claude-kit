package bashguard

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"mvdan.cc/sh/v3/expand"
	"mvdan.cc/sh/v3/syntax"
)

// place is where a body reads a parameter: a word of its own, which the shell
// splits; one it doesn't, such as an assignment's value; in double quotes; in a
// heredoc, which keeps a quote as text; or alone in double quotes, where "$@"
// gives each argument as it is.
type place int

const (
	splits place = iota
	whole
	quoted
	heredoc
	alone
)

// plainParam is whether p gives its parameter's own value: $1, not ${1#x}. zsh's
// = and (z) only split it, and its (@) keeps each argument apart.
func plainParam(p *syntax.ParamExp) bool {
	return (p.Flags == nil || strings.Trim(p.Flags.Value, "(@z)") == "") && !p.Excl && !p.Length && !p.Width && !p.IsSet && p.GlobSubst == 0 && p.RcExpand == 0 &&
		p.NestedParam == nil && len(p.Subscripts) == 0 && len(p.Modifiers) == 0 && p.Repl == nil && p.Names == 0
}

// splitsQuoted is whether p, one of zsh's, splits its value in quotes too.
func splitsQuoted(p *syntax.ParamExp) bool {
	return p.Split == syntax.OptOn || p.Flags != nil && strings.Contains(p.Flags.Value, "z")
}

// expand is what p gives in the place at, args being the arguments it names,
// every one when list is true. ok is false for a form the guard can't tell.
func (b *binder) expand(p *syntax.ParamExp, args []Word, list bool, at place) (text string, ok bool) {
	if !plainParam(p) {
		return "", false
	}
	if p.Slice != nil {
		if args, ok = sliced(p.Slice, args, list); !ok {
			return "", false
		}
	}
	if at == whole && !list {
		at = alone
	}
	if p.Exp == nil {
		return b.placed(args, at, list)
	}
	return b.tested(p, args, list, at)
}

// tested is expand for an operator that gives args or a text of its own, by
// whether they're there.
func (b *binder) tested(p *syntax.ParamExp, args []Word, list bool, at place) (text string, ok bool) {
	null := len(args) == 0 || (p.Exp.Op == syntax.DefaultUnsetOrNull || p.Exp.Op == syntax.AlternateUnsetOrNull) && allNull(args)
	switch p.Exp.Op {
	case syntax.ErrorUnset, syntax.ErrorUnsetOrNull:
	case syntax.DefaultUnset, syntax.DefaultUnsetOrNull:
		if null && p.Exp.Word != nil {
			return b.fallback(p.Exp.Word, at)
		}
	case syntax.AlternateUnset, syntax.AlternateUnsetOrNull:
		if !null && p.Exp.Word != nil {
			return b.fallback(p.Exp.Word, at)
		}
		args = nil
	default:
		return "", false
	}
	return b.placed(args, at, list)
}

// compared visits n, a [[ ]] or a case, whose own operand the shell doesn't
// split.
func (b *binder) compared(n syntax.Node) {
	at := func(node syntax.Node, at place) {
		syntax.Walk(node, func(n syntax.Node) bool { return b.visit(n, at) })
	}
	switch v := n.(type) {
	case *syntax.TestClause:
		at(v.X, whole)
	case *syntax.CaseClause:
		at(v.Word, whole)
		for _, item := range v.Items {
			at(item, splits)
		}
	}
}

// quotedAlone adds the edit for q when it holds one parameter and nothing else,
// in the place at. "$*" and "$argv" are one word, and so is "$@" where nothing
// splits, so those are read as any other text in quotes.
func (b *binder) quotedAlone(q *syntax.DblQuoted, at place) bool {
	if len(q.Parts) != 1 {
		return false
	}
	p, ok := q.Parts[0].(*syntax.ParamExp)
	if !ok || p.Param == nil {
		return false
	}
	if _, list := b.parameter(p); list {
		index := ""
		if p.Index != nil {
			index = b.source(p.Index)
		}
		if at == whole && (index == "" || index == "@") || index == "*" || index == "" && p.Param.Value != "@" && p.Flags == nil && p.Slice == nil {
			return false
		}
	}
	at = alone
	if splitsQuoted(p) {
		at = splits
	}
	return b.param(p, int(q.Pos().Offset()), int(q.End().Offset()), at)
}

// inQuotes visits parts, which stand in the place at, double quotes or a
// heredoc.
func (b *binder) inQuotes(parts []syntax.WordPart, at place) {
	for _, part := range parts {
		switch p := part.(type) {
		case *syntax.ParamExp:
			if b.param(p, int(p.Pos().Offset()), int(p.End().Offset()), at) {
				continue
			}
		case *syntax.DblQuoted: // in a default: "${1:-"$2"}"
			b.inQuotes(p.Parts, at)
			continue
		}
		syntax.Walk(part, func(n syntax.Node) bool { return n == syntax.Node(part) || b.visit(n, splits) })
	}
}

// loop gives f, a for with no in, the arguments it takes.
func (b *binder) loop(f *syntax.ForClause) {
	list, ok := loopList(b.body, f)
	if !ok {
		return
	}
	b.uses = true
	if args, ok := b.left(list.from); ok {
		b.edits = append(b.edits, parameter{from: list.from, to: list.to, before: list.before + rawWords(args) + list.after})
	}
}

// operated is what p's operator, such as the # of ${1#x}, makes of each of args.
// ok is false for one that bash hasn't, or that reads what the guard can't tell.
func (b *binder) operated(p *syntax.ParamExp, args []Word, list bool) (out []Word, ok bool) {
	if p.Index != nil || p.Excl || len(args) == 0 || !allLiteral(args) || strings.ContainsAny(b.source(p)[1:], "$`") {
		return nil, false
	}
	if p.Slice != nil {
		_, from := plainNumber(p.Slice.Offset)
		_, length := plainNumber(p.Slice.Length)
		if list || !from || p.Slice.Length != nil && !length {
			return nil, false
		}
	}
	for _, arg := range args {
		text, ok := operatedOn(p, arg.Value)
		if !ok {
			return nil, false
		}
		out = append(out, quotedWord(text))
	}
	return out, true
}

// operatedOn is what p's operator, or zsh's :t, makes of value.
func operatedOn(p *syntax.ParamExp, value string) (text string, ok bool) {
	const name = "arg"
	one := *p
	one.Param = &syntax.Lit{Value: name}
	if len(p.Modifiers) == 1 && p.Modifiers[0].Value == "t" && !strings.HasSuffix(value, "/") {
		one.Modifiers, value = nil, lastPart(value)
	}
	env := expand.FuncEnviron(func(of string) string {
		if of == name {
			return value
		}
		return ""
	})
	text, err := expand.Literal(&expand.Config{Env: env}, &syntax.Word{Parts: []syntax.WordPart{&one}})
	return text, err == nil
}

// allNull is whether each of args is empty text.
func allNull(args []Word) bool {
	return !slices.ContainsFunc(args, func(w Word) bool { return !w.literal || w.Value != "" })
}

// fallback is word, the text a parameter gives in place of its own, as it stands
// in the place at, with its own parameters read too. ok is false when it doesn't
// parse as words.
func (b *binder) fallback(word *syntax.Word, at place) (text string, ok bool) {
	inner := *b
	inner.edits = nil
	if at == splits {
		syntax.Walk(word, func(n syntax.Node) bool { return inner.visit(n, splits) })
	} else {
		inner.inQuotes(word.Parts, quoted)
	}
	b.unplaced = inner.unplaced
	from, to := int(word.Pos().Offset()), int(word.End().Offset())
	text = inner.edited("", from, to)
	switch {
	case at == splits:
		return text, true
	case strings.ContainsAny(b.body[from:to], `"'\`):
		words, ok := wordsIn(b.lang, text)
		if at == alone {
			at = whole
		}
		b.unplaced = b.unplaced || !ok
		if !ok {
			return "", false
		}
		return b.placed(words, at, true)
	case at == alone:
		return `"` + text + `"`, true
	}
	return text, true
}

// sliced is the arguments ${@:n}, ${@: -n}, or either with a length gives, for
// plain numbers.
func sliced(s *syntax.Slice, args []Word, list bool) (out []Word, ok bool) {
	from, ok := plainNumber(s.Offset)
	if !ok || !list || from == 0 || from < -len(args) {
		return nil, false
	}
	if from < 0 {
		from += len(args) + 1
	}
	args = args[min(from-1, len(args)):]
	if s.Length == nil {
		return args, true
	}
	n, ok := plainNumber(s.Length)
	if !ok || n < 0 {
		return nil, false
	}
	return args[:min(n, len(args))], true
}

// plainNumber is e as a number written out, with a minus or without.
func plainNumber(e syntax.ArithmExpr) (n int, ok bool) {
	switch v := e.(type) {
	case *syntax.Word:
		n, err := strconv.Atoi(v.Lit())
		return n, err == nil
	case *syntax.UnaryArithm:
		n, ok := plainNumber(v.X)
		return -n, ok && v.Op == syntax.Minus
	}
	return 0, false
}

// zshIndex is what's in the [ ] of an argument, or of a range of them, that zsh
// picks by number, from the end for one below 0.
var zshIndex = regexp.MustCompile(`^(-?[0-9]{1,6})(?:,(-?[0-9]{1,6}))?$`)

// indexed is the arguments index picks, and whether it may pick more than one.
// ok is false for an index the guard can't read.
func indexed(index string, args []Word) (out []Word, list, ok bool) {
	if index == "@" || index == "*" {
		return args, true, true
	}
	from, to, ok := indexEnds(index)
	if !ok {
		return nil, false, false
	}
	single := from == to
	if from < 0 {
		from += len(args) + 1
	}
	if to < 0 {
		to += len(args) + 1
	}
	from, to = max(from, 1), min(to, len(args))
	return args[min(from-1, max(to, 0)):max(to, 0)], !single, true
}

// indexEnds is the first and last argument index names.
func indexEnds(index string) (from, to int, ok bool) {
	m := zshIndex.FindStringSubmatch(index)
	if m == nil {
		return 0, 0, false
	}
	from, fromErr := strconv.Atoi(m[1])
	to = from
	var toErr error
	if m[2] != "" {
		to, toErr = strconv.Atoi(m[2])
	}
	return from, to, fromErr == nil && toErr == nil
}

var (
	// bareField is a word that reads the same with no quotes, a glob or ~ included.
	bareField = regexp.MustCompile(`^[A-Za-z0-9_./%:=+@,~*?-]+$`)
	// spacedText is each run of spaces in a text, and each run of anything else.
	spacedText = regexp.MustCompile(`[ \t\r\n]+|[^ \t\r\n]+`)
	// expandless keeps text from expanding in a heredoc, and quotable in double
	// quotes too.
	expandless = strings.NewReplacer(`\`, `\\`, "$", `\$`, "`", "\\`")
	quotable   = strings.NewReplacer(`\`, `\\`, "$", `\$`, "`", "\\`", `"`, `\"`)
)

// written is text, which the shell passes as it is, as it reads in the place at:
// each word of it on its own where the shell splits.
func written(text string, at place) string {
	switch at {
	case quoted:
		return quotable.Replace(text)
	case heredoc:
		return expandless.Replace(text)
	}
	return spacedText.ReplaceAllStringFunc(text, func(run string) string {
		switch {
		case strings.TrimSpace(run) == "":
			return " "
		case bareField.MatchString(run):
			return run
		}
		return quotedWord(run).Raw
	})
}

// placed is args as they stand in the place at. One that's missing is still a
// word alone in quotes, unless list has it. ok is false when one wouldn't read
// the same there.
func (b *binder) placed(args []Word, at place, list bool) (text string, ok bool) {
	if at == whole {
		text, ok = b.placed(args, quoted, list)
		return `"` + text + `"`, ok
	}
	if at == alone && !list && len(args) == 0 {
		return `""`, true
	}
	out := make([]string, 0, len(args))
	for _, arg := range args {
		text := arg.Raw
		if at != alone {
			if text, ok = b.stands(arg, at); !ok {
				b.unplaced = true
				return "", false
			}
		}
		out = append(out, text)
	}
	return strings.Join(out, " "), true
}

// stands is arg as it stands in the place at, its quotes aside: what the shell
// passes as written, and the source of each expansion.
func (b *binder) stands(arg Word, at place) (text string, ok bool) {
	if at == heredoc && slices.ContainsFunc(strings.Split(arg.Value, "\n"), func(line string) bool { return strings.TrimLeft(line, "\t") == b.docEnd }) {
		return "", false // that line would end the heredoc
	}
	if arg.literal {
		return written(arg.Value, at), true
	}
	src, words := parseWords(b.lang, arg.Raw)
	if len(words) != 1 {
		return "", false
	}
	return standing(src, words[0].Parts, at, false), true
}

// standing is parts, from src, as they stand in the place at. inDouble is whether
// they were in double quotes.
func standing(src string, parts []syntax.WordPart, at place, inDouble bool) string {
	var out strings.Builder
	for _, part := range parts {
		source := src[part.Pos().Offset():part.End().Offset()]
		switch p := part.(type) {
		case *syntax.DblQuoted:
			source = standing(src, p.Parts, at, true)
		case *syntax.Lit:
			// A glob in one still expands where the shell splits.
			if inDouble || at != splits || strings.Contains(source, `\`) {
				source = written(partValue(src, p, inDouble), at)
			}
		case *syntax.SglQuoted:
			source = written(partValue(src, p, inDouble), at)
		case *syntax.ParamExp:
			if p.Short && p.Index == nil && p.Split == 0 {
				source = "${" + p.Param.Value + "}" // $P beside other text would name another variable
			}
		}
		out.WriteString(source)
	}
	return out.String()
}

// parseIn is src parsed in lang.
func parseIn(lang syntax.LangVariant, src string) (*syntax.File, error) {
	return syntax.NewParser(syntax.Variant(lang)).Parse(strings.NewReader(src), "")
}

// parseWords is raw, one or more words, in the source src that they're parsed
// from; none when raw is anything else.
func parseWords(lang syntax.LangVariant, raw string) (src string, words []*syntax.Word) {
	src = ": " + raw
	file, err := parseIn(lang, src)
	if err != nil || len(file.Stmts) != 1 || len(file.Stmts[0].Redirs) > 0 {
		return src, nil
	}
	call, ok := file.Stmts[0].Cmd.(*syntax.CallExpr)
	if !ok {
		return src, nil
	}
	return src, call.Args[1:]
}

// wordsIn is each word in raw. ok is false when raw is anything else.
func wordsIn(lang syntax.LangVariant, raw string) (words []Word, ok bool) {
	src, parsed := parseWords(lang, raw)
	return wordsOf(src, parsed), len(parsed) > 0
}
