package bashguard

import (
	"regexp"
	"slices"
	"strings"
)

// loopAssigned is every value each loop's bare assignments and for set, by loop
// id: a later pass sees what an earlier one assigned.
func loopAssigned(segs []Segment) map[int]map[string][]string {
	out := map[int]map[string][]string{}
	for _, seg := range segs {
		if seg.loop == 0 {
			continue
		}
		if out[seg.loop] == nil {
			out[seg.loop] = map[string][]string{}
			for name, words := range seg.loopWords {
				out[seg.loop][name] = slices.Clone(words)
			}
		}
		addAssigned(out[seg.loop], seg)
	}
	return out
}

// addAssigned adds each value seg's bare assignments give to vars. One added
// with += counts alone, and after what its variable held.
func addAssigned(vars map[string][]string, seg Segment) {
	for name, value := range assigned(seg) {
		vars[name] = append(vars[name], value)
		if slices.ContainsFunc(seg.Calls, func(c Call) bool { return slices.Contains(c.appends, name) }) {
			vars[name] = append(vars[name], "${"+name+"}"+value)
		}
	}
}

// setAt is a value that segment at gives a variable, or that it unsets it.
// adds is whether the variable keeps what it held, as += has it.
type setAt struct {
	at    int
	value string
	unset bool
	adds  bool
}

// calls is what a function's body may find set at a call, which may come after
// anything that follows it: starts is the first segment of each function's
// body, by its id, times how often it may run, and sets each value the command
// gives a name, in order.
// ids are the functions each name may call, by their ids, and bodies the
// segments of each that run in the shell that calls it. sources are the bodies
// as the command writes them, by the names each has.
type calls struct {
	starts, times map[int]int
	sets          map[string][]setAt
	ids           map[string][]int
	bodies        map[int][]int
	sources       map[string][]string
}

// callsIn reads segs for calls; none when they hold no function. A variable set
// for a single command counts, since that may be a call. A local ends with its
// function, so its unset doesn't.
func callsIn(segs []Segment) calls {
	c := calls{map[int]int{}, callTimes(segs), map[string][]setAt{}, map[string][]int{}, map[int][]int{}, map[string][]string{}}
	for i, seg := range segs {
		if _, ok := c.starts[seg.fn]; !ok && seg.fn != 0 {
			c.starts[seg.fn] = i
		}
		if seg.fn != 0 && len(seg.scopes) == len(segs[c.starts[seg.fn]].scopes) {
			c.bodies[seg.fn] = append(c.bodies[seg.fn], i)
		}
		for _, call := range seg.Calls {
			for _, name := range call.defines {
				c.ids[name] = append(c.ids[name], seg.fn)
				c.sources[name] = append(c.sources[name], call.body)
			}
		}
		if len(c.starts) == 0 {
			continue
		}
		for name, set := range setIn(seg) {
			for _, value := range set {
				c.sets[name] = append(c.sets[name], setAt{at: i, value: value})
			}
		}
		seg.fn = 0
		for _, name := range unsets(seg) {
			c.sets[name] = append(c.sets[name], setAt{at: i, unset: true})
		}
	}
	return c
}

// setIn is each value seg gives a variable, for a single command or as a loop's
// word included.
func setIn(seg Segment) map[string][]string {
	vars := map[string][]string{}
	addAssigned(vars, seg)
	for _, call := range seg.Calls {
		for _, a := range call.Assigns {
			name, value, _ := strings.Cut(a, "=")
			if len(call.Words) == 0 {
				continue
			}
			vars[name] = append(vars[name], value)
			if slices.Contains(call.appends, name) {
				vars[name] = append(vars[name], "${"+name+"}"+value)
			}
		}
		if call.takes != nil {
			vars[call.takes.name] = append(vars[call.takes.name], values(call.takes.words)...)
		}
	}
	return vars
}

// calledBy is each segment, in order, of the functions that from calls, by a
// variable that holds the name too, and of those they call.
func (st *shellVars) calledBy(from Segment) []int {
	c := st.calls
	if len(c.ids) == 0 {
		return nil
	}
	var out []int
	seen := map[int]bool{from.fn: from.fn != 0}
	var add func(seg Segment)
	add = func(seg Segment) {
		for _, call := range seg.Calls {
			for _, id := range st.functionsOf(seg, call) {
				if seen[id] {
					continue
				}
				seen[id] = true
				for _, j := range c.bodies[id] {
					add(st.segs[j])
					out = append(out, j)
				}
			}
		}
	}
	add(from)
	return out
}

// functionsOf is each function that call, one of seg's, may call, by its id.
func (st *shellVars) functionsOf(seg Segment, call Call) []int {
	at := lead(call.Words)
	if at >= len(call.Words) {
		return nil
	}
	ids := slices.Clone(st.calls.ids[call.Words[at].Value])
	for _, fields := range st.varFields(seg, call.Words[at]) {
		ids = append(ids, st.calls.ids[fields[0]]...)
	}
	return ids
}

// trackCalled records what each variable may hold once the functions that the
// i-th segment calls have run: what it held, and what they set it to.
func (st *shellVars) trackCalled(i int) {
	names, sets := st.setByCall(i)
	for _, name := range names {
		held, blank := st.mayBe(i, name, "", refDepth), st.blank(name, i)
		for _, set := range sets[name] {
			if set.unset {
				held = append(held, "")
				continue
			}
			held = append(held, st.readings(i, set.value)...)
			blank = blank || st.emptied(i, set.value)
		}
		st.hold(i, name, distinct(held), blank)
		delete(st.sure, name)
	}
}

// setByCall is what the functions that the i-th segment calls set, less what
// each surely makes its own first, and the names in the order they're set.
func (st *shellVars) setByCall(i int) (names []string, sets map[string][]setAt) {
	type local struct {
		fn   int
		name string
	}
	own := map[local][]int{} // the segments that make each its function's
	sets = map[string][]setAt{}
	add := func(fn int, name string, set setAt) {
		if slices.ContainsFunc(own[local{fn, name}], func(at int) bool { return at == set.at || st.ran(at, set.at) }) {
			return
		}
		if sets[name] == nil {
			names = append(names, name)
		}
		sets[name] = append(sets[name], set)
	}
	for _, j := range st.calledBy(st.segs[i]) {
		seg := st.segs[j]
		for _, call := range seg.Calls {
			for _, name := range call.owns {
				own[local{seg.fn, name}] = append(own[local{seg.fn, name}], j)
			}
		}
		for name, values := range setIn(seg) {
			for _, value := range values {
				add(seg.fn, name, setAt{at: j, value: value})
			}
		}
		outside := seg
		outside.fn = 0 // a local ends with its function
		for _, name := range unsets(outside) {
			add(seg.fn, name, setAt{at: j, unset: true})
		}
	}
	return names, sets
}

// callTimes is how often each function in segs may run, by its id: once for each
// call, and more than refDepth for one in a loop or a function.
func callTimes(segs []Segment) map[int]int {
	ids := map[string]int{}
	for _, seg := range segs {
		for _, call := range seg.Calls {
			for _, name := range call.defines {
				ids[name] = seg.fn
			}
		}
	}
	out := map[int]int{}
	for _, seg := range segs {
		for _, call := range seg.Calls {
			i := lead(call.Words)
			if i >= len(call.Words) || len(ids) == 0 {
				continue
			}
			if id, ok := ids[call.Words[i].Value]; ok {
				out[id]++
				if seg.loop != 0 || seg.fn != 0 {
					out[id] += refDepth
				}
			}
		}
	}
	return out
}

// later is each value name may get from the start of seg's function on, and
// whether something there unsets it.
func (c calls) later(seg Segment, name string) (out []string, unset bool) {
	start, ok := c.starts[seg.fn]
	if !ok {
		return nil, false
	}
	sets := c.sets[name]
	from, _ := slices.BinarySearchFunc(sets, start, func(s setAt, at int) int { return s.at - at })
	for _, s := range sets[from:] {
		if unset = unset || s.unset; !s.unset {
			out = append(out, s.value)
		}
	}
	return out, unset
}

// later is each value name may have at seg from code after it: a later part of
// its loop on the next pass, or whatever ran before its function's call.
func (st *shellVars) later(seg Segment, name string) []string {
	called, _ := st.calls.later(seg, name)
	return slices.Concat(st.loopVars[seg.loop][name], called)
}

// loopUnsets is each variable a loop unsets, by loop id.
func loopUnsets(segs []Segment) map[int][]string {
	out := map[int][]string{}
	for _, seg := range segs {
		if seg.loop != 0 {
			out[seg.loop] = append(out[seg.loop], unsets(seg)...)
		}
	}
	return out
}

// unsetInLoop is whether some pass of seg's loop, or call of its function, may
// reach seg with name unset: the first pass, when the loop itself sets it and
// set, whether anything did before, is false, or any after code that unsets it.
func (st *shellVars) unsetInLoop(seg Segment, name string, set bool) bool {
	later := len(st.loopVars[seg.loop][name]) > 0 && !slices.Contains(seg.forVars, name)
	_, unset := st.calls.later(seg, name)
	return !set && later || unset || slices.Contains(st.loopUnsets[seg.loop], name)
}

// grows is whether each pass of seg's loop builds name on what the pass before
// left it, by += or through the variables its values read: how many passes run
// decides what it holds, so the guard can't tell.
func (st *shellVars) grows(seg Segment, name string) bool {
	return st.once(rerunName{loop: seg.loop, name: name}, func(from string) []string { return st.loopVars[seg.loop][from] })
}

// growsByCall is grows for the calls of seg's function, when it or what sets
// name after it may run more often than the guard reads values into values.
func (st *shellVars) growsByCall(seg Segment, name string) bool {
	if seg.fn == 0 || max(st.calls.times[seg.fn], len(st.calls.sets[name])) <= refDepth {
		return false
	}
	return st.once(rerunName{call: true, name: name}, func(from string) []string {
		out := make([]string, 0, len(st.calls.sets[from]))
		for _, s := range st.calls.sets[from] {
			out = append(out, s.value)
		}
		return out
	})
}

// ends is whether reading name's values from code after seg, and theirs in
// turn, never leads back to name.
func (st *shellVars) ends(seg Segment, name string) bool {
	return !st.once(rerunName{loop: seg.loop, fn: seg.fn, name: name}, func(from string) []string { return st.later(seg, from) })
}

// once is buildsOn, kept by key.
func (st *shellVars) once(key rerunName, sets func(string) []string) bool {
	found, ok := st.growing[key]
	if !ok {
		found = buildsOn(key.name, sets)
		st.growing[key] = found
	}
	return found
}

// rerunName is a variable in a loop or a function, by its id, or in code calls
// may run again.
type rerunName struct {
	loop int
	fn   int
	call bool
	name string
}

// arithmetic is a value that is one $((...)), so a number whatever it reads.
var arithmetic = regexp.MustCompile(`^\$\(\([^()]*\)\)$`)

// buildsOn is whether some value sets gives name reads name again, through the
// values of other names too.
func buildsOn(name string, sets func(string) []string) bool {
	seen := map[string]bool{}
	var reaches func(from string) bool
	reaches = func(from string) bool {
		for _, value := range sets(from) {
			if arithmetic.MatchString(value) {
				continue
			}
			for _, m := range pinRefs.FindAllStringSubmatch(value, -1) {
				ref := m[1] + m[2]
				if ref == name {
					return true
				}
				if !seen[ref] {
					seen[ref] = true
					if reaches(ref) {
						return true
					}
				}
			}
		}
		return false
	}
	return reaches(name)
}
