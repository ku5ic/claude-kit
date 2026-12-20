package bashguard

import (
	"regexp"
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
	name := m[1] + m[2]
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
		case strings.Contains(v, "$(") || strings.Contains(v, "`"):
		case strings.HasPrefix(w.Raw, `"`):
			out = append(out, v)
		default:
			out = append(out, strings.Fields(v)...)
		}
	}
	return out
}
