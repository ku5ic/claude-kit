package bashguard

import (
	"regexp"
	"slices"
	"strings"
)

// varRef is a word that is one variable and nothing else: $R or ${R}.
var varRef = regexp.MustCompile(`^` + nameRef + `$`)

// varFields is the fields w may expand to in seg when it is a variable the
// command assigned itself: the value set before seg, and in a loop every
// value the loop sets. Nil for any other word, $EDITOR included.
func (st *shellVars) varFields(seg Segment, w Word) [][]string {
	var out [][]string
	for _, v := range st.varValues(seg, w) {
		for _, words := range st.splits(v) {
			if len(words) > 0 {
				out = append(out, words)
			}
		}
	}
	return out
}

// varValues is the values varFields splits.
func (st *shellVars) varValues(seg Segment, w Word) []string {
	m := varRef.FindStringSubmatch(w.Value)
	if w.literal || m == nil {
		return nil
	}
	set := st.valuesOf(seg, m[1]+m[2])
	return unique(slices.Concat(set, st.readAll(seg, set)))
}

// valuesOf is each value name may have at seg, the segment being checked: the
// latest the command gave it, what it held before when that assignment may not
// have reached seg, and what code after seg may give it. One the command set to
// nothing has an empty value, and one that may only be unset has none: a script
// that sets OUT in an if would otherwise name /x with "$OUT/x".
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
	return unique(slices.Concat(out, st.later(seg, name)))
}

// as is c with its name expanded to fields, one value of a variable: the
// shell splits an unquoted $R into the name and leading args. The parser
// never saw that name, so it read no -c string. With no fields c keeps its
// name.
func (c command) as(fields []string) command {
	if len(fields) > 0 {
		lifted := make([]Word, 0, len(fields)-1+len(c.args))
		for _, f := range fields[1:] {
			lifted = append(lifted, Word{Value: f, Raw: f, literal: true})
		}
		if len(lifted) > 0 {
			c.rest = " " + strings.Join(fields[1:], " ") + c.rest
		}
		c.name, c.args, c.shellString = commandName(fields[0]), append(lifted, c.args...), false
	}
	c.text = c.name + c.rest
	return c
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
	out := st.readAll(seg, []string{w.Value})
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

// readAll is texts once every variable in them that the command set is read,
// and every one in those values.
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
