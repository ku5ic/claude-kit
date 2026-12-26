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
	out := st.valuesOf(seg, m[1]+m[2])
	for range refDepth {
		next := st.readRefs(seg, out)
		if slices.Equal(next, out) {
			break
		}
		out = unique(slices.Concat(out, next))
	}
	return out
}

// valuesOf is the value name has before seg, all it may hold once += added to
// it, and each it may have from code after seg.
func (st *shellVars) valuesOf(seg Segment, name string) []string {
	var out []string
	if value, ok := st.vars[name]; ok {
		out = append(out, value)
	}
	return slices.Concat(out, st.grown[name], st.later(seg, name))
}

// substituted is whether a command substitution builds v, so its source
// isn't what it holds.
func substituted(v string) bool { return strings.Contains(v, "$(") || strings.Contains(v, "`") }

// maxRefValues caps how many values refValues gives one word that names more
// than one variable: two loops of many words each would outrun the hook's
// timeout, which fails open. Past it, Check asks.
const maxRefValues = 4096

// maxRefBytes caps the text refValues writes for a whole command, since a
// value built on others grows at each depth: b=$a$a; c=$b$b. Past it, a
// word is checked only as written, and Check asks.
const maxRefBytes = 1 << 18

// refDepth is how many variables deep refValues reads: B=$A/x; cat "$B"
// is two.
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
	out := []string{w.Value}
	for range refDepth {
		next := st.readRefs(seg, out)
		if slices.Equal(next, out) {
			break
		}
		out = next
	}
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

// readRefs is texts with each variable the command set replaced by every
// value it has, one text per value. It takes what it writes off refBytes and
// leaves out a text it can't finish, which refsCut says.
func (st *shellVars) readRefs(seg Segment, texts []string) []string {
	var out []string
	for _, text := range texts {
		read := []string{text}
		for _, m := range pinRefs.FindAllStringSubmatch(text, -1) {
			if *st.refBytes <= 0 {
				*st.refsCut = true
				return out
			}
			held := slices.DeleteFunc(st.valuesOf(seg, m[1]+m[2]), substituted)
			if len(held) == 0 {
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
