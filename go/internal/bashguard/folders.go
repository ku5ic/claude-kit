package bashguard

import (
	"maps"
	"slices"
	"strings"
)

// varHolds is what each variable the command sets may hold, by name.
type varHolds map[string]holding

// holding is what one variable may hold: last is what its latest assignment, in
// segment at, gave it, and any is every value it may have when that one may
// not have run, "" for unset. lastBlank and anyBlank are whether an assignment
// gave it an "" in each, as D= does. outer is what it held before a subshell set
// it, and holds again after.
type holding struct {
	at                  int
	last, any           []string
	lastBlank, anyBlank bool
	outer               *holding
}

// maxFolder is the longest text read as a folder, since a value built on
// itself doubles at each step. Past it, folders gives too many.
const maxFolder = 1 << 16

// maxHolds caps the text readings writes for a whole command, since loops of
// variables set from each other multiply. Past it, folders gives too many.
const maxHolds = 1 << 20

// trackHolds records what vars, set by the i-th segment, may hold after it,
// and what that segment unsets or exports. Each value is read as the shell
// reads it then, so D=$D/x keeps the old D.
func (st *shellVars) trackHolds(i int, vars map[string]string, unset []string) {
	last := make(map[string][]string, len(vars))
	blank := make(map[string]bool, len(vars))
	for name, value := range vars {
		last[name], blank[name] = st.readings(i, value), st.emptied(i, value)
	}
	for _, call := range st.segs[i].Calls {
		for _, name := range call.appends {
			if values, ok := last[name]; ok {
				last[name] = appended(st.mayBe(i, name, "", refDepth), values)
				blank[name] = blank[name] && st.addsToNothing(i, name)
			}
		}
	}
	for _, name := range unset {
		last[name], blank[name] = []string{""}, false
		st.exports[name] = append(st.exports[name], exporting{i, false})
	}
	for name, values := range last {
		if st.grows(st.segs[i], name) {
			values = append(values, tooLong)
		}
		st.hold(i, name, values, blank[name])
	}
	for _, call := range st.segs[i].Calls {
		for _, name := range call.Exports {
			st.exports[name] = append(st.exports[name], exporting{i, true})
		}
		for _, name := range call.unexports {
			st.exports[name] = append(st.exports[name], exporting{i, false})
		}
		if call.takes != nil {
			st.takeWords(i, *call.takes)
		}
		if call.env != nil {
			now := func(name string) []string { return st.mayBe(i, name, "$"+name, refDepth) }
			st.changeEnv(i, *call.env, now, st, i)
		}
	}
}

// takeWords records that a for loop, from the i-th segment on, gives v each of
// its words. With none the guard can read, or one that may split into none, it
// may keep what it held.
func (st *shellVars) takeWords(i int, v loopVar) {
	var last []string
	unread := len(v.words) == 0
	blank := slices.ContainsFunc(v.words, func(w Word) bool { return st.emptied(i, w.Value) })
	for _, w := range v.words {
		texts := st.wordReadings(i, w)
		unread = unread || slices.ContainsFunc(texts, func(text string) bool { return strings.ContainsAny(text, "$`*?[") || st.mayVanish(text) })
		last = append(last, texts...)
	}
	if was, ok := st.holds[v.name]; unread && ok {
		last, blank = append(last, was.any...), blank || was.anyBlank
	}
	st.hold(i, v.name, distinct(last), blank)
}

// hold records that the i-th segment, or the command that runs this one, gives
// name one of last. blank is whether an assignment gave it an "" there.
func (st *shellVars) hold(i int, name string, last []string, blank bool) {
	was, ok := st.holds[name]
	h := holding{at: i, last: last, any: last, lastBlank: blank, anyBlank: blank}
	if i == inherited {
		// The words of the command itself hold what the outer shell gave them.
		h.any, h.anyBlank = distinct(slices.Concat(was.any, last)), blank || was.anyBlank
		h.last, h.lastBlank = h.any, h.anyBlank
		st.holds[name] = h
		return
	}
	if seg := st.segs[i]; seg.subshell || seg.piped() || seg.conditional {
		before := []string{""}
		if ok {
			// was.any has what another branch set, which i itself can't see.
			before = slices.Concat(was.any, st.mayBe(i, name, "", refDepth))
		}
		h.any, h.anyBlank = distinct(slices.Concat(before, last)), blank || was.anyBlank
		if h.outer = &was; !ok {
			h.outer = &holding{at: inherited, last: before, any: before}
		}
	}
	st.holds[name] = h
}

// inherit readies st to check segs, the source cmd that parent's command runs
// as it checks a segment, with changes that command's own to its environment.
// st gets what each variable may hold there.
func (st *shellVars) inherit(parent *shellVars, cmd string, segs []Segment, changes []envChange) {
	st.refBytes, st.refsCut, st.holdsLeft = parent.refBytes, parent.refsCut, parent.holdsLeft
	st.begin(cmd, segs)
	maps.Copy(st.vars, parent.vars)
	maps.Copy(st.exported, parent.exported)
	for name := range parent.exports {
		if parent.passes(name, parent.at) {
			st.exports[name] = []exporting{{inherited, true}}
		}
	}
	seed := func(name string, values []string) {
		blank := slices.Contains(parent.valuesOf(parent.segs[parent.at], name), "")
		st.holds[name] = holding{at: inherited, last: values, any: values, lastBlank: blank, anyBlank: blank}
	}
	names := map[string][]string{}
	maps.Copy(names, parent.loopVars[parent.segs[parent.at].loop])
	if parent.segs[parent.at].fn != 0 {
		for name := range parent.calls.sets {
			names[name] = nil
		}
	}
	for name := range parent.holds {
		names[name] = nil
	}
	for name := range names {
		seed(name, parent.mayBe(parent.at, name, "$"+name, refDepth))
	}
	now := func(name string) []string { return st.holds[name].any }
	for _, env := range changes {
		// The command inherits what it runs with, as in HUSKY=0 xargs git commit.
		for _, a := range env.set {
			name, value, _ := strings.Cut(a, "=")
			st.vars[name], st.exported[name] = value, true
		}
		st.changeEnv(inherited, env, now, parent, parent.at)
	}
}

// blank is whether an assignment may have left name empty at segment use.
func (st *shellVars) blank(name string, use int) bool {
	h, ok := st.holding(name, st.segs[use])
	if ok && st.surely(name, h, use) {
		return h.lastBlank
	}
	return h.anyBlank
}

// emptied is whether s, which segment use reads, may be empty because the
// command set each variable in it, if any, to nothing.
func (st *shellVars) emptied(use int, s string) bool {
	if pinRefs.ReplaceAllString(s, "") != "" {
		return false
	}
	return !slices.ContainsFunc(pinRefs.FindAllString(s, -1), func(ref string) bool { return !st.blank(strings.Trim(ref, "${}"), use) })
}

// addsToNothing is whether what += adds to name at segment use may be all it
// holds.
func (st *shellVars) addsToNothing(use int, name string) bool {
	_, held := st.holding(name, st.segs[use])
	return !held || st.blank(name, use)
}

// inherited is a holding's at when another command's segment set it.
const inherited = -1

// surely is whether h's latest assignment ran wherever segment use does.
func (st *shellVars) surely(name string, h holding, use int) bool {
	if h.at == inherited {
		return true
	}
	_, sure := st.sureValue(name, use)
	return sure && st.sureAt[name] == h.at || st.ran(h.at, use)
}

// readings is each text s may read as at segment use, its variables that the
// command set replaced by what they may hold, up to one past maxRefValues. A
// variable it doesn't set, and a substitution, stay as written.
func (st *shellVars) readings(use int, s string) []string {
	return st.readingsIn(use, s, refDepth)
}

func (st *shellVars) readingsIn(use int, s string, depth int) []string {
	*st.holdsLeft -= len(s) + 1
	if substituted(s) || *st.holdsLeft <= 0 {
		return []string{s}
	}
	out := []string{""}
	end := 0
	for _, m := range pinRefs.FindAllStringSubmatchIndex(s, -1) {
		ref := s[m[0]:m[1]]
		out = appendEach(out, []string{s[end:m[0]]})
		out = appendEach(out, st.mayBe(use, strings.Trim(ref, "${}"), ref, depth))
		for _, text := range out {
			*st.holdsLeft -= len(text) + 1
		}
		end = m[1]
	}
	return appendEach(out, []string{s[end:]})
}

// holding is what name holds at seg, back out of each subshell that ended. ok is
// false when nothing before set it.
func (st *shellVars) holding(name string, seg Segment) (h holding, ok bool) {
	h, ok = st.holds[name]
	for h.outer != nil && !within(st.segs[h.at].scopes, seg.scopes) {
		h = *h.outer
	}
	return h, ok
}

// mayBe is each value name may hold at segment use, and ref, its reference as
// written, when the command doesn't set it.
func (st *shellVars) mayBe(use int, name, ref string, depth int) []string {
	seg := st.segs[use]
	h, ok := st.holding(name, seg)
	out, sure := h.any, ok && st.surely(name, h, use)
	if sure {
		out = h.last
	}
	unset := st.unsetInLoop(seg, name, ok)
	// A function that sets name before it reads it starts anew at each call.
	fresh := sure && h.at >= st.calls.starts[seg.fn]
	out = slices.Concat(out, st.onRerun(use, name, depth, fresh))
	if len(out) == 0 && !unset {
		return []string{ref}
	}
	ownSet := ok && h.at != inherited && st.segs[h.at].shell == seg.shell
	if unset || seg.shell != 0 && !ownSet && !st.passes(name, use) {
		out = slices.Concat(out, []string{""})
	}
	return distinct(out)
}

// onRerun is each value name may hold at segment use once code after it has run,
// ending in tooLong when the guard can't tell every one. fresh is whether each
// call of its function sets name first.
func (st *shellVars) onRerun(use int, name string, depth int, fresh bool) []string {
	seg := st.segs[use]
	var out []string
	if depth > 0 || st.ends(seg, name) {
		for _, value := range distinct(st.later(seg, name)) {
			out = slices.Concat(out, st.readingsIn(use, value, depth-1))
		}
	}
	if st.grows(seg, name) || !fresh && st.growsByCall(seg, name) {
		out = append(out, tooLong)
	}
	return out
}

// tooLong ends a text over maxFolder. No folder's name holds a NUL.
const tooLong = "\x00"

// appendEach is each of heads with each of tails after it, up to one past
// maxRefValues. A text over maxFolder is cut there and ends in tooLong.
func appendEach(heads, tails []string) []string {
	out := make([]string, 0, min(len(heads)*len(tails), maxRefValues+1))
	for _, head := range heads {
		for _, tail := range tails {
			if len(out) > maxRefValues {
				return out
			}
			text := head + tail
			if len(text) > maxFolder {
				text = text[:maxFolder] + tooLong
			}
			out = append(out, text)
		}
	}
	return out
}

// distinct is texts with each kept once, up to one past maxRefValues.
func distinct(texts []string) []string {
	out := unique(texts)
	return out[:min(len(out), maxRefValues+1)]
}

// unique is texts, sorted, with each kept once.
func unique(texts []string) []string {
	return slices.Compact(slices.Sorted(slices.Values(texts)))
}

// wordReadings is each text w may read as at segment use: as written, when a
// quote keeps each of its $ as text, and when one may, that too. Each word of
// an unquoted value counts on its own as well.
func (st *shellVars) wordReadings(use int, w Word) []string {
	live := liveDollars(w.Raw)
	if w.literal || live == 0 {
		return []string{w.Value}
	}
	var out []string
	if live < strings.Count(w.Value, "$") {
		out = append(out, w.Value)
	}
	for _, text := range st.readings(use, w.Value) {
		out = append(out, text)
		if !wholeQuoted(w.Raw) && !substituted(text) {
			out = append(out, st.fields(text)...)
		}
	}
	return out
}

// texts is each text w may read as here. ok is false when the guard can't tell
// in time.
func (st *state) texts(w Word) (out []string, ok bool) {
	out = st.wordReadings(st.at, w)
	return out, *st.holdsLeft > 0 && !slices.ContainsFunc(out, func(text string) bool { return strings.Contains(text, tooLong) })
}

// folders is each folder w may name, and more than maxPlaces in all when the
// guard can't tell every one. An unset variable leaves cd $D to go home, and one with
// a quote in the word, cd "$D", to stay. A word that may hold text the guard can't
// read counts as written too, since its $ says so.
func (st *state) folders(w Word) []string {
	unset := "~"
	if strings.ContainsAny(w.Raw, `"'`) {
		unset = "."
	}
	out, ok := st.texts(w)
	if !ok {
		out = slices.DeleteFunc(out, func(text string) bool { return strings.Contains(text, tooLong) })
		out = append(out, slices.Repeat([]string{w.Value}, maxPlaces+1)...)
	}
	if slices.ContainsFunc(out, st.mayVanish) {
		out = append(slices.DeleteFunc(out, func(text string) bool { return strings.TrimSpace(text) == "" }), unset)
	}
	if st.unread(w) && !slices.Contains(out, w.Value) {
		out = append(out, w.Value)
	}
	return out
}

// splits is text as the shell may split a variable's value here: at spaces, and
// at each value the command may have set IFS to.
func (st *shellVars) splits(text string) [][]string {
	if st.ifsAt != st.at || st.ifs == nil {
		st.ifsAt, st.ifs = st.at, append(st.mayBe(st.at, "IFS", "", refDepth), " \t\n")
	}
	out := make([][]string, 0, len(st.ifs))
	for _, ifs := range st.ifs {
		if ifs != "" {
			out = append(out, strings.FieldsFunc(text, func(r rune) bool { return strings.ContainsRune(ifs, r) }))
		}
	}
	return out
}

// fields is each word splits makes of text, less text itself.
func (st *shellVars) fields(text string) []string {
	words := slices.Concat(st.splits(text)...)
	return slices.DeleteFunc(words, func(word string) bool { return word == text })
}

// mayVanish is whether text, unquoted, may split into no word at all.
func (st *shellVars) mayVanish(text string) bool {
	return slices.ContainsFunc(st.splits(text), func(words []string) bool { return len(words) == 0 })
}

// liveDollars is how many $ in raw, a word's source, the shell expands: one
// in single quotes or after a backslash is text, and $'...', which reads a
// backslash too, is a quote.
func liveDollars(raw string) int {
	const ansi = '$'
	n := 0
	var quote byte
	for i := 0; i < len(raw); i++ {
		switch ch := raw[i]; {
		case ch == '\\' && quote != '\'':
			i++
		case quote == '\'' || quote == ansi:
			if ch == '\'' {
				quote = 0
			}
		case ch == '$' && quote == 0 && strings.HasPrefix(raw[i+1:], "'"):
			quote = ansi
			i++
		case ch == '$':
			n++
		case ch == '"' && quote == '"':
			quote = 0
		case ch == '"', ch == '\'' && quote == 0:
			quote = ch
		}
	}
	return n
}
