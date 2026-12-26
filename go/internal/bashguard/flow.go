package bashguard

import (
	"regexp"
	"slices"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

// staged is one call of a pipeline, and where it stands in the data's way:
// what calls at a lower stage print, it can read. nested is a call inside a
// compound side of the pipe, ( ), { }, a loop, or an if, whose calls share a
// stage: none feeds another, save through a pipeline of their own.
type staged struct {
	Call
	stage  int
	nested bool
}

// Each side of a pipe has two stages: a compound's own redirects come before
// what it holds.
const stagesPerSide = 2

// compound collects s, a compound command on the given side of a pipeline,
// and returns its calls staged.
func (c *collector) compound(src string, s *syntax.Stmt, side int) []staged {
	from := len(c.segs)
	inner := func() { c.inner(src, s.Cmd) }
	if branches(s.Cmd) {
		c.mayNotRun(true, func() { c.whenGated(inner) })
	} else {
		c.mayNotRun(false, inner)
	}
	held := len(c.segs)
	c.compoundRedirs(src, s)
	var flow []staged
	if len(c.segs) > held {
		// Its redirects are the last segment, after what their words substitute.
		flow = append(flow, staged{c.segs[len(c.segs)-1].Calls[0], side * stagesPerSide, false})
	}
	for _, seg := range c.segs[from:held] {
		for _, call := range seg.Calls {
			flow = append(flow, staged{call, side*stagesPerSide + 1, true})
		}
	}
	return flow
}

// flows adds flow, a whole pipeline, to the last segment, and parses the
// heredocs a shell in it reads.
func (c *collector) flows(flow []staged) {
	if last := len(c.segs) - 1; last >= 0 && len(flow) > 0 {
		c.segs[last].flows = append(c.segs[last].flows, flow)
	}
	c.shellHeredocs(flow)
}

// heredoc records r's body on cl, and checks it as commands where the shell
// may run its lines.
func (c *collector) heredoc(src string, r *syntax.Redirect, cl *Call) {
	body := src[r.Hdoc.Pos().Offset():r.Hdoc.End().Offset()]
	// The slice ends with the terminator line; it isn't body.
	if nl := strings.LastIndexByte(body, '\n'); nl >= 0 && r.Word != nil &&
		strings.TrimLeft(body[nl+1:], "\t") == wordValue(src, r.Word) {
		body = body[:nl]
	}
	cl.Heredocs = append(cl.Heredocs, body)
	cl.builtHere = cl.builtHere || r.Word != nil && heredocExpands(wordOf(src, r.Word).Raw, body)
	// zsh and bash 3.2 end a heredoc where the substitution that opened it
	// ends, and run the lines after; bash 5 reads them as its body.
	outlived := c.substEnd > 0 && int(r.Hdoc.Pos().Offset()) >= c.substEnd
	c.unparsed = c.unparsed || outlived
	if outlived || !r.ClosePos.IsValid() {
		// Fail closed on it or an unterminated one: check the body as
		// commands, in a subshell, since a cd in it may move nothing.
		c.openSubshell()
		c.parse(body, c.depth)
		c.closeSubshell()
	}
	c.inner(src, r.Hdoc)
}

// shellHeredocs parses flow's heredocs as commands when a shell in it reads
// them (bash <<EOF, cat <<EOF | sh), past any wrapper (sudo bash <<EOF), or
// a root shell or source does (sudo -s <<EOF, . /dev/stdin <<EOF).
func (c *collector) shellHeredocs(flow []staged) {
	for i, from := range flow {
		if len(from.Heredocs) == 0 {
			continue
		}
		to := slices.IndexFunc(flow, func(s staged) bool { return s.stage > from.stage && s.runsStdin() })
		if !from.nested && from.runsStdin() {
			to = i
		}
		if to < 0 {
			continue
		}
		c.readBody(from.Heredocs, flow[to])
	}
}

// readBody parses bodies as the commands reader runs. source runs them in
// this shell or, in a pipeline, maybe a child of it. Any other reader is a
// child, so a cd in a body moves nothing after the call.
func (c *collector) readBody(bodies []string, reader staged) {
	if isSource(reader.command().name) {
		saved := c.adrift
		c.adrift = true
		defer func() { c.adrift = saved }()
	} else {
		c.openSubshell()
		defer c.closeSubshell()
		c.enterChild(&reader.Call, len(reader.Words))
		defer c.ownShell()()
	}
	for _, body := range bodies {
		c.parseAs(body, c.depth+1, reader.lang(c.lang))
	}
}

// command is s's command and its arguments, past any wrapper; no name for a
// redirect alone.
func (s staged) command() command {
	i := lead(s.Words)
	if i >= len(s.Words) {
		return command{}
	}
	return command{name: commandName(s.Words[i].Value), args: s.Words[i+1:]}
}

// runsStdin is whether s runs a shell's commands from its stdin. A plain
// shell counts with a script too, since the script may read them.
func (s staged) runsStdin() bool {
	c := s.command()
	return startsRootShell(s.Words) || isSource(c.name) && c.readsStdin() || shells[c.name] && (!s.nested || c.readsStdin())
}

// lang is the language s reads commands in, in a shell of the language own.
func (s staged) lang(own syntax.LangVariant) syntax.LangVariant {
	switch name := s.command().name; {
	case shells[name]:
		return shellLang(name)
	case isSource(name):
		return own
	}
	return syntax.LangBash
}

// isSource is whether name runs a file in the shell itself.
func isSource(name string) bool { return name == "source" || name == "." }

// readsStdin is whether c, an interpreter or source, takes code from stdin:
// it names no script, or names stdin's own file.
func (c *command) readsStdin() bool {
	sure, _ := c.sources()
	return sure.stdin
}

// piped is what the calls before a point in a pipeline print: a download,
// anything a shell would run unchecked, or the body of a heredoc. printed is
// each echo or printf among them that spells out what it prints.
type piped struct {
	fetched, fed  bool
	docs, printed []string
}

// add is p and what s prints.
func (p piped) add(st *state, s staged) piped {
	c := s.command()
	p.docs = append(p.docs, s.Heredocs...)
	if spelled := !slices.ContainsFunc(c.args, func(w Word) bool { return !w.literal }); spelled && (c.name == "echo" || c.name == "printf") {
		p.printed = append(p.printed, c.name+" "+rawWords(c.args))
	}
	p.fetched = p.fetched || st.callsAny([]Call{s.Call}, fetchers) || slices.ContainsFunc(slices.Concat(c.args, s.Inputs), func(w Word) bool { return st.fetches(w.Raw) })
	p.fed = p.fed || c.name != "" && c.name != "cd" && !catsHeredoc(c.name, c.args, s.Heredocs)
	return p
}

// eachPiped calls visit with each call of flow and what reaches it.
func (st *state) eachPiped(flow []staged, visit func(staged, piped) error) error {
	var before, through piped // through adds the calls of the stage at hand
	for i, s := range flow {
		if i > 0 && s.stage != flow[i-1].stage {
			before = through
		}
		if err := visit(s, before); err != nil {
			return err
		}
		through = through.add(st, s)
	}
	return nil
}

// pipeToShell blocks a download piped into an interpreter later in the
// same pipeline (curl x | sh, wget -O- x | tee log | sudo bash), and any
// other output piped into a shell reading stdin (echo ls | bash), a -c by
// another name. A heredoc cat passes on unchanged isn't: the parse checks
// it as commands, but only for shells, so any heredoc reaching fish is.
// Parsed calls, not the raw string: "curl x | sh" as quoted text is data.
func (st *state) pipeToShell(flow []staged) error { return st.eachPiped(flow, st.pipedInto) }

// pipedInto blocks s when what the pipeline before it feeds it runs as code:
// fetched content into an interpreter, any output into a root shell or a
// shell reading stdin, or a heredoc into fish. It asks when fetched content may
// be the script, by an option the guard doesn't know.
func (st *state) pipedInto(s staged, in piped) error {
	c := s.command()
	if c.name == "" {
		return nil
	}
	if in.fetched && s.runsFetched() {
		return st.h.Block(fetchedCode, "pipe-to-shell")
	}
	if _, maybe := c.sources(); in.fetched && maybe.stdin {
		st.askUnknownOption(c.name)
	}
	if c.name == "fish" {
		in.fed = in.fed || len(in.docs) > 0 || len(s.Heredocs) > 0
	}
	if in.fed && (startsRootShell(s.Words) || (runsC(c.name) || isSource(c.name)) && c.readsStdin()) {
		return st.h.Block(wrapReason(commandC), "interpreter-c-wrap")
	}
	return nil
}

// runsFetched is whether s may run a download that reaches it: a root shell,
// or an interpreter or source that reads its script from stdin. A plain
// interpreter counts with a script too, since the script may run it.
func (s staged) runsFetched() bool {
	c := s.command()
	if interprets(c.name) && !s.nested || rootShell(s.Words[:lead(s.Words)+1]) {
		return true
	}
	return c.readsStdin()
}

// catsHeredoc is true for a cat whose only input is its heredoc: no file
// operand (cat x <<EOF prints x), and no other command, which could rewrite
// the body (base64 -d <<EOF).
func catsHeredoc(name string, args []Word, heredocs []string) bool {
	if name != "cat" || len(heredocs) == 0 {
		return false
	}
	cat := command{args: args}
	return !slices.ContainsFunc(cat.operands(), func(op string) bool { return op != "-" })
}

// varCommand is a command word that starts with a variable, $V or "${V}".
var varCommand = regexp.MustCompile(`^"?\$\{?(` + varName + `)`)

// lineReaders are the builtins that read their input into variables.
var lineReaders = nameSet("read", "mapfile", "readarray")

// runsDownloaded is whether word, a command's name, starts with a variable
// the command fills with a download: read c < <(curl x); $c.
func (st *state) runsDownloaded(word Word) bool {
	m := varCommand.FindStringSubmatch(word.Raw)
	if m == nil {
		return false
	}
	name, found := m[1], false
	for _, seg := range st.segs {
		for _, call := range seg.Calls {
			for _, a := range call.Assigns {
				value, sets := strings.CutPrefix(a, name+"=")
				found = found || sets && st.runsFetcher("x="+value)
			}
			// A lone read takes a < file or a here-string.
			found = found || fills(staged{Call: call}, name) && (slices.ContainsFunc(call.Inputs, func(w Word) bool { return st.fetches(w.Raw) }) ||
				slices.ContainsFunc(call.Heredocs, func(body string) bool { return st.runsFetcher("x=" + body) }))
		}
		for _, flow := range seg.flows {
			if !slices.ContainsFunc(flow, func(s staged) bool { return fills(s, name) }) {
				continue
			}
			_ = st.eachPiped(flow, func(s staged, in piped) error {
				found = found || in.fetched && fills(s, name)
				return nil
			})
		}
	}
	return found
}

// fills is whether s reads its input into the variable name: one it names,
// or the default of a read or mapfile that names none.
func fills(s staged, name string) bool {
	c := s.command()
	return lineReaders[c.name] && (name == "REPLY" || name == "MAPFILE" || slices.Contains(c.values(), name))
}
