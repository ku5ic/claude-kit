package bashguard

import (
	"slices"
	"strings"
)

// maxChecks caps the commands checked for every value their names may expand to,
// so a loop of such names can't outlast the hook. Past it, Check asks.
const maxChecks = 1 << 13

// call checks one command of seg, the ci-th, once per value its name may
// expand to; a plain name is checked once.
func (st *state) call(seg Segment, ci int, call Call) error {
	st.askUnreadCopy(seg, call)
	start := lead(call.Words)
	if start >= len(call.Words) {
		// A redirect with no command still reads its input: x=$(<.env).
		return (&command{st: st, inputs: call.Inputs}).reads()
	}
	if from, moved, _ := runsFrom([]dirs{st.dirs}, call.Words, st.folders); moved {
		was, may := st.dirs, st.may.ds
		defer func() { st.dirs, st.may.ds = was, may }()
		// Where it runs is only a guess for a check that passes a path.
		st.dirs = from[0]
		st.lost = true
		mayRun, _, full := runsFrom(may, call.Words, st.folders)
		st.may.ds, st.may.full = mayRun, st.may.full || full
	}
	word := call.Words[start]
	st.askUncheckedName(seg, word)
	expansions := st.varFields(seg, word)
	if len(expansions) == 0 {
		expansions = [][]string{nil}
	}
	plain := command{
		st: st, name: commandName(word.Value), args: call.Words[start+1:], redirs: call.Redirs, inputs: call.Inputs, heredocs: call.Heredocs,
		rest: seg.Rest(ci, start), alone: !seg.piped() && !seg.subshell, shellString: call.shellString, movesShell: movesShell(seg, ci),
		assigns: call.runsWith(), env: call.envFor(len(call.Words)),
	}
	before, _ := wrappedBy(call.Words)
	mayCall := !slices.ContainsFunc(before, func(w wrapped) bool { return !seesThrough[w.name] })
	for _, fields := range expansions {
		if len(expansions) > 1 {
			st.checked++
		}
		if st.checked > maxChecks {
			*st.refsCut = true
			break
		}
		c := plain.as(fields)
		if err := c.check(); err != nil {
			return err
		}
		if !mayCall {
			continue
		}
		if err := c.callsFunction(append(fields, word.Value)[0], call); err != nil {
			return err
		}
	}
	return nil
}

// askUncheckedName asks when the guard can't tell what program word, a command's
// name in seg, runs.
func (st *state) askUncheckedName(seg Segment, word Word) {
	var from string
	switch {
	// $(echo rm) -rf ~ names its command only at runtime, as does
	// sh <<< "$(echo rm -rf ~)" once its body is parsed.
	case strings.Contains(word.Raw, "$("), strings.Contains(word.Raw, "`"):
		from = "a substitution"
	case st.runsDownloaded(word):
		from = "a download"
	case st.unreadProgram(seg, word):
		from = "a variable guard-bash can't read"
	case st.marksProgram(word.Value):
		from = "another command's input or a file it finds"
	default:
		return
	}
	st.ask("the command name comes from "+from+", so guard-bash can't check what runs; confirm it", "computed-command")
}

// rawWords is the source of words, one space between each.
func rawWords(words []Word) string {
	raw := make([]string, 0, len(words))
	for _, w := range words {
		raw = append(raw, w.Raw)
	}
	return strings.Join(raw, " ")
}

// callAt is a call by where it stands in its source and its first word.
type callAt struct {
	start, end int
	word       string
}

func (c Call) at() callAt {
	at := callAt{start: c.start, end: c.end}
	if len(c.Words) > 0 {
		at.word = c.Words[0].Raw
	}
	return at
}

// programsOf is each program that the function call runs, if any, may run in
// turn. A write walk, whose state has no hook, only asks what's written.
func (st *state) programsOf(call Call) []string {
	i := lead(call.Words)
	if st.h == nil || i >= len(call.Words) || !st.definesAny() {
		return nil
	}
	if known, ok := st.programs[call.at()]; ok {
		return known
	}
	word, fed := call.Words[i], piped{fed: true}
	passes := func(vars *shellVars, cmd string, segs []Segment) { vars.inherit(&st.shellVars, cmd, segs, nil) }
	var out []string
	for _, fields := range append(st.varFields(st.segs[st.at], word), []string{word.Value}) {
		args := command{args: call.Words[i+1:]}.as(fields).args
		texts, _ := st.bodyTexts(fields[0], args, fed, st.h.Shell)
		for _, text := range texts {
			if child := st.inBody(fields[0], text, fed, passes); child != nil {
				out = append(out, child.runsPrograms()...)
			}
		}
	}
	out = unique(out)
	// A variable in one may hold something else the next time it's read.
	if !slices.ContainsFunc(call.Words, func(w Word) bool { return !w.literal }) {
		if st.programs == nil {
			st.programs = map[callAt][]string{}
		}
		st.programs[call.at()] = out
	}
	return out
}

// runsPrograms is each program that st's command may run, in a function it calls
// too.
func (st *state) runsPrograms() []string {
	var out []string
	for at, seg := range st.segs {
		st.reach(at)
		for _, call := range seg.Calls {
			i := lead(call.Words)
			if i >= len(call.Words) {
				continue
			}
			for _, fields := range append(st.varFields(seg, call.Words[i]), []string{call.Words[i].Value}) {
				out = append(out, commandName(fields[0]))
			}
			out = append(out, st.programsOf(call)...)
		}
	}
	return out
}

// feed is one stage of a pipeline: calls, what they and the stages before them
// print once read is true.
type feed struct {
	before *feed
	calls  []staged
	read   bool
	in     piped
}

// prints is what f and each stage before it print.
func (f *feed) prints(st *state) piped {
	if f == nil {
		return piped{}
	}
	if !f.read {
		f.read, f.in = true, f.before.prints(st)
		for _, s := range f.calls {
			f.in = f.in.add(st, s)
		}
	}
	return f.in
}

// readFeeds makes st's feeds: the stage before each call, in every pipeline that
// holds it.
func (st *state) readFeeds() {
	st.feeds = map[callAt][]*feed{}
	for _, seg := range st.segs {
		for _, flow := range seg.flows {
			var before *feed
			from := 0
			for i, s := range flow {
				if i > 0 && s.stage != flow[i-1].stage {
					before, from = &feed{before: before, calls: flow[from:i]}, i
				}
				if before != nil {
					st.feeds[s.at()] = append(st.feeds[s.at()], before)
				}
			}
		}
	}
}

// inputOf is what reaches call's input: what the pipelines and compounds holding
// it feed it, and its own heredocs and < files.
func (st *state) inputOf(call Call, shell string) piped {
	if st.feeds == nil {
		st.readFeeds()
	}
	own := staged{Call: Call{Inputs: call.Inputs, Heredocs: call.Heredocs}}
	if src := st.segs[st.at].src; st.inFunction() && call.end <= len(src) && slices.ContainsFunc(call.Heredocs, params.MatchString) {
		// The call of that function gives a here-string its parameter, and is
		// checked then. A heredoc's body isn't in what's parsed here.
		if _, err := parseIn(shellLang(shell), src[call.start:call.end]); err == nil {
			if _, uses, _ := st.withArgs(src[call.start:call.end], shell, nil); uses {
				own.Heredocs = slices.DeleteFunc(slices.Clone(own.Heredocs), params.MatchString)
			}
		}
	}
	in := piped{}.add(st, own)
	for _, f := range st.feeds[call.at()] {
		from := f.prints(st)
		in.fetched, in.fed = in.fetched || from.fetched, in.fed || from.fed
		in.docs, in.printed = slices.Concat(in.docs, from.docs), slices.Concat(in.printed, from.printed)
	}
	return in
}

// any is whether p holds something to read.
func (p piped) any() bool { return p.fetched || p.fed || len(p.docs) > 0 }

// around is body, a function's, as a command that p feeds the same input: a bare
// curl stands for any download, and true for any output the guard can't read.
func (p piped) around(body string) string {
	from := p.printed
	switch {
	case p.fetched:
		from = append(slices.Clip(from), "curl")
	case p.fed && len(from) == 0:
		from = []string{"true"}
	}
	var out strings.Builder
	for _, cmd := range unique(from) {
		out.WriteString(cmd + " | ")
	}
	out.WriteString(body)
	for _, doc := range unique(p.docs) {
		out.WriteString(" <<< " + quotedWord(doc).Raw)
	}
	return out.String()
}
