package bashguard

import (
	"maps"
	"regexp"
	"slices"
	"strings"
	"sync"

	"mvdan.cc/sh/v3/syntax"
)

// varRef is a word that is one variable and nothing else: $R or ${R}.
var varRef = regexp.MustCompile(`^` + nameRef + `$`)

// varFields is the fields w, a command's name, may expand to in seg once each
// variable in it that the command assigned itself is read: the value set
// before seg, and in a loop every value the loop sets. Nil for a word that
// holds none, $EDITOR included.
func (st *shellVars) varFields(seg Segment, w Word) [][]string {
	fields := st.fieldsOf(st.varValues(seg, w), varRef.MatchString(w.Value) || !wholeQuoted(w.Raw))
	return slices.DeleteFunc(fields, func(words []string) bool { return len(words) == 0 })
}

// fieldsOf is the words the shell makes of each of values, one of each unless
// it splits them.
func (st *shellVars) fieldsOf(values []string, splits bool) [][]string {
	var out [][]string
	for _, v := range values {
		if splits {
			out = append(out, st.splits(v)...)
		} else {
			out = append(out, []string{v})
		}
	}
	return out
}

// varValues is each value w may have once its variables are read, nil for a
// word that holds none.
func (st *shellVars) varValues(seg Segment, w Word) []string {
	m := varRef.FindStringSubmatch(w.Value)
	switch {
	case w.literal:
		return nil
	case m == nil:
		text := bracedRefs(w.Value)
		if out := st.readWord(seg, text); len(out) != 1 || out[0] != text {
			return unique(out)
		}
		return nil
	}
	set := st.valuesOf(seg, m[1]+m[2])
	return unique(slices.Concat(set, st.readAll(seg, set)))
}

// valuesOf is each value name may have at seg, the segment being checked: the
// latest the command gave it, what it held before when that assignment may not
// have reached seg, and what code after seg may give it. One the command set to
// nothing has an empty value, and one that may only be unset has none: a script
// that sets OUT in an if would otherwise name /x with "$OUT/x". A call that
// finds a program reads as the program it names.
func (st *shellVars) valuesOf(seg Segment, name string) []string {
	var out []string
	if value, ok := st.vars[name]; ok {
		out = append(out, value)
	}
	if h, ok := st.holding(name, seg); ok {
		may, blank := h.any, h.anyBlank
		if st.surely(name, h, st.at) {
			may, blank = h.last, h.lastBlank
		}
		*st.refsCut = *st.refsCut || len(may) > maxRefValues
		for _, value := range may {
			if (value != "" || blank) && !strings.Contains(value, tooLong) {
				out = append(out, value)
			}
		}
	}
	out = slices.Concat(out, st.later(seg, name))
	for i, value := range out {
		out[i] = programsNamed(value)
	}
	return unique(out)
}

// as is c with its name expanded to fields, one value of a variable: the
// shell splits an unquoted $R into the name and leading args. The parser
// never saw that name, so it read no -c string. With no fields c keeps its
// name.
func (c command) as(fields []string) command {
	if len(fields) > 0 {
		if len(fields) > 1 {
			c.rest = " " + strings.Join(fields[1:], " ") + c.rest
		}
		c.name, c.args, c.shellString = commandName(fields[0]), append(givenWords(fields[1:]), c.args...), false
	}
	c.text = c.name + c.rest
	return c
}

// givenWords is fields, words a variable gave, as the shell passes them.
func givenWords(fields []string) []Word {
	out := make([]Word, 0, len(fields))
	for _, f := range fields {
		out = append(out, Word{Value: f, Raw: f, literal: true})
	}
	return out
}

// expandedArgs is args as written, then once for each set of values their
// variables may hold, as the words shell makes of them. A word the guard can't
// read all of stays as written in some. Past maxRefValues the rest are left out,
// which refsCut says.
func (st *state) expandedArgs(args []Word, shell string) [][]Word {
	seg := st.segs[st.at]
	asWritten := make([]func() (unread, splits bool), len(args))
	for i, w := range args {
		asWritten[i] = sync.OnceValues(func() (bool, bool) { return st.unreadArg(w), st.givesSeveral(w, shell) })
	}
	var texts []string
	for _, w := range args {
		if !w.literal {
			texts = append(texts, bracedRefs(w.Value))
		}
	}
	out := [][]Word{args}
	for _, shared := range st.valueSets(seg, repeatedNames(texts...)) {
		choices := make([][][]Word, len(args))
		total, held := 1, false
		for i, w := range args {
			read, ok := st.valuesGiven(seg, w, shared)
			if !ok {
				return out
			}
			values := slices.DeleteFunc(read, substituted)
			unread, splits := true, false
			if len(values) > 0 {
				unread, splits = asWritten[i]()
			}
			if unread {
				choices[i] = [][]Word{{w}}
			}
			for _, fields := range st.fieldsOf(values, splits) {
				if !splits && fields[0] == "" && !strings.ContainsAny(w.Raw, `"'`) {
					fields = nil // unquoted, an empty value is no word
				}
				choices[i], held = append(choices[i], givenWords(fields)), true
			}
			total = min(total*len(choices[i]), maxRefValues+1)
		}
		if !held {
			continue
		}
		left := maxRefValues + 1 - len(out)
		*st.refsCut = *st.refsCut || total > left
		out = append(out, combined(choices, min(total, left))...)
	}
	return out
}

// combined is the first n ways to take one of each of choices, as one list of
// words each.
func combined(choices [][][]Word, n int) [][]Word {
	out := make([][]Word, n)
	for i := range out {
		at := i
		for _, choice := range choices {
			out[i] = append(out[i], choice[at%len(choice)]...)
			at /= len(choice)
		}
	}
	return out
}

// repeatedNames is each variable that texts, words of one command, name more than
// once. The command reads it as the same value each time.
func repeatedNames(texts ...string) []string {
	uses := map[string]int{}
	var repeated []string
	for _, text := range texts {
		for _, name := range varsIn(text) {
			if uses[name]++; uses[name] == 2 {
				repeated = append(repeated, name)
			}
		}
	}
	return repeated
}

// bracedRefs is text with each variable's value in it, ${NAME?text} too, as
// ${NAME}.
func bracedRefs(text string) string { return valueRef.ReplaceAllString(text, "$${$1$2}") }

// varsIn is the variable each reference in text names.
func varsIn(text string) []string {
	names := pinRefs.FindAllString(text, -1)
	for i, ref := range names {
		names[i] = strings.Trim(ref, "${}")
	}
	return names
}

// replaceVars is text with the value set gives each variable it names. Any other
// stays as written.
func replaceVars(text string, set map[string]string) string {
	return pinRefs.ReplaceAllStringFunc(text, func(ref string) string {
		if value, ok := set[strings.Trim(ref, "${}")]; ok {
			return value
		}
		return ref
	})
}

// valueSets is each set of values that names may hold together at seg, by name.
// One the guard reads no value of is in none. When there are more than
// maxRefValues, one empty set stands for them all, which refsCut says. Each value
// in a set takes a byte off refBytes.
func (st *shellVars) valueSets(seg Segment, names []string) []map[string]string {
	sets := []map[string]string{{}}
	for _, name := range names {
		held := slices.DeleteFunc(st.valuesOf(seg, name), substituted)
		if len(held) == 0 {
			continue
		}
		n := len(sets) * len(held)
		if n > max(maxRefValues, len(held)) || *st.refBytes < n {
			*st.refsCut = true
			return []map[string]string{{}}
		}
		*st.refBytes -= n
		next := make([]map[string]string, n)
		for i := range next {
			next[i] = sets[i/len(held)]
			if len(held) > 1 {
				next[i] = maps.Clone(next[i])
			}
			next[i][name] = held[i%len(held)]
		}
		sets = next
	}
	return sets
}

// withValues is replaceVars, with what it writes taken off refBytes. ok is false
// when it would write more than is left, which refsCut says.
func (st *shellVars) withValues(text string, set map[string]string) (read string, ok bool) {
	size := len(text)
	for _, name := range varsIn(text) {
		size += len(set[name])
	}
	if *st.refBytes < size {
		*st.refsCut = true
		return "", false
	}
	*st.refBytes -= size
	return replaceVars(text, set), true
}

// valuesGiven is varValues for w while the variables in set hold what it says. A
// value that names one of them is read as any other, since it may be from before
// that one changed. ok is withValues's.
func (st *shellVars) valuesGiven(seg Segment, w Word, set map[string]string) (values []string, ok bool) {
	text := bracedRefs(w.Value)
	if w.literal || !slices.ContainsFunc(varsIn(text), func(name string) bool { _, held := set[name]; return held }) {
		return st.varValues(seg, w), true
	}
	read, ok := st.withValues(text, set)
	if !ok {
		return nil, false
	}
	return unique(st.readAll(seg, []string{read})), true
}

// unreadArg is unread for w, an argument. What a function takes from its call is
// read there.
func (st *state) unreadArg(w Word) bool {
	st.defers = st.inFunction()
	defer func() { st.defers = false }()
	return st.unread(w)
}

// givesSeveral is whether the shell may make more than one word of w: it splits
// what an expansion outside quotes gives, and "$@" or "${a[@]}" is a list in
// them too.
func (st *state) givesSeveral(w Word, shell string) bool {
	const before = ": "
	src := before + w.Raw
	file, err := syntax.NewParser(syntax.Variant(shellLang(shell))).Parse(strings.NewReader(src), "")
	if err != nil || len(file.Stmts) != 1 {
		return true
	}
	call, ok := file.Stmts[0].Cmd.(*syntax.CallExpr)
	if !ok || len(call.Args) != 2 {
		return true
	}
	oneWord := st.keepsWords(shell)
	return slices.ContainsFunc(call.Args[1].Parts, func(part syntax.WordPart) bool {
		switch p := part.(type) {
		case *syntax.CmdSubst:
			return true
		case *syntax.ParamExp:
			ref := partValue(src, p, false)
			return !oneWord || valueRef.FindString(ref) != ref
		case *syntax.DblQuoted:
			return slices.ContainsFunc(p.Parts, func(inner syntax.WordPart) bool {
				param, ok := inner.(*syntax.ParamExp)
				return ok && strings.Contains(partValue(src, param, true), "@")
			})
		}
		return false
	})
}

// zshSplits is an option or a command that has zsh split variables as sh does.
var zshSplits = regexp.MustCompile(`(?i)sh_*word_*split|\bemulate\b|\bset +-[a-z]*y`)

// keepsWords is whether shell, the one the command runs in, is a zsh that leaves
// an unquoted variable one word here: not one told to split, nor another shell
// that the command starts.
func (st *state) keepsWords(shell string) bool {
	for o := st; o != nil; o = o.outer {
		if seg := o.segs[o.at]; seg.shell != 0 || seg.adrift || o.script || zshSplits.MatchString(o.cmd) {
			return false
		}
	}
	return shellLang(shell) == syntax.LangZsh
}

// substituted is whether a command substitution builds v, so its source
// isn't what it holds.
func substituted(v string) bool { return strings.Contains(v, "$(") || strings.Contains(v, "`") }

// maxRefValues caps how many values one variable is held to have, and how many
// refValues gives a word that names more than one: two loops of many words
// each would outrun the hook's timeout, which fails open. Past it, Check asks.
const maxRefValues = 4096

// maxRefBytes caps the text refValues writes for a whole command, since a
// value built on others grows at each depth: b=$a$a; c=$b$b. Past it, a
// word is checked only as written, and Check asks.
const maxRefBytes = 1 << 18

// refDepth is how many variables deep the guard reads one that builds on
// itself, as s="$s x" does. Any other is read to its end.
const refDepth = 3

// refValues is each value w may have once every variable in it that the
// command set is read: unquoted, each word of that value too, and quoted,
// only a value with no space, since "$M" holding one is text more often
// than a path. Nil when w names none; one a substitution builds stays as
// written.
func (st *shellVars) refValues(seg Segment, w Word) []string {
	if w.literal || substituted(w.Value) {
		return nil
	}
	out := st.readWord(seg, w.Value)
	if len(out) == 1 && out[0] == w.Value {
		return nil
	}
	if wholeQuoted(w.Raw) {
		return slices.DeleteFunc(out, func(v string) bool { return strings.ContainsAny(v, " \t\n") })
	}
	for _, v := range slices.Clone(out) {
		out = append(out, st.fields(v)...)
	}
	return out
}

// readWord is readAll for text, a word as the command writes it, where a
// variable it names twice holds one value.
func (st *shellVars) readWord(seg Segment, text string) []string {
	names := repeatedNames(text)
	if len(names) == 0 {
		return st.readAll(seg, []string{text})
	}
	var out []string
	for _, set := range st.valueSets(seg, names) {
		read, ok := st.withValues(text, set)
		if !ok {
			return out
		}
		out = append(out, st.readAll(seg, []string{read})...)
	}
	return out
}

// readAll is texts once every variable in them that the command set is read,
// and every one in those values. A name repeated in them may be from before and
// after its variable changed, so each is read on its own.
func (st *shellVars) readAll(seg Segment, texts []string) []string {
	for depth := 0; ; depth++ {
		next := st.readRefs(seg, texts, depth >= refDepth)
		if slices.Equal(next, texts) {
			return texts
		}
		texts = next
	}
}

// readRefs is texts with each variable the command set replaced by every
// value it has, one text per value, and with ending, only one whose values
// never lead back to it. It takes what it writes off refBytes and leaves out a
// text it can't finish, which refsCut says.
func (st *shellVars) readRefs(seg Segment, texts []string, ending bool) []string {
	var out []string
	for _, text := range texts {
		read := []string{text}
		for _, m := range pinRefs.FindAllStringSubmatch(text, -1) {
			if *st.refBytes <= 0 {
				*st.refsCut = true
				return out
			}
			name := m[1] + m[2]
			held := slices.DeleteFunc(st.valuesOf(seg, name), substituted)
			if len(held) == 0 || ending && buildsOn(name, func(from string) []string { return st.valuesOf(seg, from) }) {
				continue
			}
			n := len(read) * len(held)
			most := max(maxRefValues, len(held))
			*st.refsCut = *st.refsCut || n > most
			next := make([]string, min(n, most))
			for i := range next {
				next[i] = strings.Replace(read[i/len(held)], m[0], held[i%len(held)], 1)
				*st.refBytes -= len(next[i])
			}
			read = next
		}
		out = append(out, read...)
	}
	return out
}

// wholeQuoted is whether raw is one double-quoted string: "$D"/* isn't,
// since the shell still expands its glob.
func wholeQuoted(raw string) bool {
	return len(raw) > 1 && raw[0] == '"' && strings.IndexByte(raw[1:], '"') == len(raw)-2
}

// held is w's value, and each it has once the variables the command set are
// read: D=/; mv $D/* names /*.
func (c *command) held(w Word) []string {
	refs := c.st.refValues(c.st.segs[c.st.at], w)
	out := make([]string, 0, len(refs)+1)
	for _, v := range refs {
		out = append(out, strings.ReplaceAll(v, "//", "/"))
	}
	return append(out, w.Value)
}
