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
		if fields := strings.Fields(v); len(fields) > 0 {
			out = append(out, fields)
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
	return st.valuesOf(seg, m[1]+m[2])
}

// valuesOf is the value name has before seg, and in a loop every value the
// loop sets.
func (st *shellVars) valuesOf(seg Segment, name string) []string {
	var out []string
	if value, ok := st.vars[name]; ok {
		out = append(out, value)
	}
	return append(out, st.loopVars[seg.loop][name]...)
}

// plainFields is each word varFields finds in w, an argument: "$F" in
// quotes stays one word, and a value a substitution builds gives none,
// since its source isn't what it prints.
func (st *shellVars) plainFields(seg Segment, w Word) []string {
	var out []string
	for _, v := range st.varValues(seg, w) {
		switch {
		case substituted(v):
		case strings.HasPrefix(w.Raw, `"`):
			out = append(out, v)
		default:
			out = append(out, strings.Fields(v)...)
		}
	}
	return out
}

// substituted is whether a command substitution builds v, so its source
// isn't what it holds.
func substituted(v string) bool { return strings.Contains(v, "$(") || strings.Contains(v, "`") }

// maxRefValues caps how many values refValues gives one word: two loops of
// many words each would outrun the hook's timeout, which fails open.
const maxRefValues = 256

// refValues is each value w may have once every variable in it that the
// command set is read: unquoted, each word of that value too, and quoted,
// only a value with no space, since "$M" holding one is text more often
// than a path. Nil when w names none; one a substitution builds stays as
// written.
func (st *shellVars) refValues(seg Segment, w Word) []string {
	if w.literal || !strings.Contains(w.Value, "$") || substituted(w.Value) {
		return nil
	}
	out := []string{w.Value}
	for _, m := range pinRefs.FindAllStringSubmatch(w.Value, -1) {
		held := slices.DeleteFunc(st.valuesOf(seg, m[1]+m[2]), substituted)
		if len(held) == 0 {
			continue
		}
		var next []string
		for _, prefix := range out {
			for _, v := range held {
				next = append(next, strings.Replace(prefix, m[0], v, 1))
			}
		}
		out = next[:min(len(next), maxRefValues)]
	}
	if len(out) == 1 && out[0] == w.Value {
		return nil
	}
	if strings.HasPrefix(w.Raw, `"`) {
		return slices.DeleteFunc(out, func(v string) bool { return strings.ContainsAny(v, " \t\n") })
	}
	for _, v := range slices.Clone(out) {
		if fields := strings.Fields(v); len(fields) > 1 {
			out = append(out, fields...)
		}
	}
	return out
}
