// Package bashguard is guard-bash: it blocks genuinely destructive shell
// commands that permission rules can't express, on a real bash syntax tree
// (mvdan.cc/sh) instead of hand-rolled splitting.
package bashguard

import (
	"errors"
	"slices"
	"strings"
	"sync"

	"mvdan.cc/sh/v3/syntax"
)

// Segments parses src and returns every pipeline in it, substitution and
// process-substitution bodies included (inner ones first, as they run
// first), and heredoc bodies fed to a shell. On a parse error, statements
// completed before it are kept, the rest of its line is parsed again from
// the next separator, and the lines after it are parsed again as a script
// of their own. An unterminated heredoc's body is checked as commands too.
// shell is the one the Bash tool runs src in.
func Segments(src, shell string) []Segment {
	segs, _ := parseAll(src, shell)
	return segs
}

// parseAll is Segments, also reporting whether a line failed to parse short
// of the end of input. mvdan rejects a few constructs bash runs ($((cmd) ),
// an unquoted associative index), and every statement on that line goes
// unchecked, so the caller fails closed. A trap whose action can't be
// placed counts too, and so do a zsh expansion that runs a command and a ~
// that names a folder the guard can't read.
func parseAll(src, shell string) ([]Segment, bool) {
	p := parseFull(src, shell)
	return p.segs, p.unparsed || p.unplaced || p.runsCode || p.otherHome
}

// parsed is parseAll's result with its causes apart.
type parsed struct {
	segs     []Segment
	unparsed bool // a line failed to parse
	unplaced bool // a trap whose action the guard can't place in the command
	runsCode bool // a zsh expansion that runs a command, see zshRunsCode
	// otherHome is a ~ that names a folder the guard can't read (tilde).
	otherHome bool
}

// lastParse is the latest parseFull: bash-dispatch's steps each parse the
// same command. Callers only read the segments, so one copy serves all.
var lastParse struct {
	sync.Mutex
	src, shell string
	set        bool
	result     parsed
}

// parseFull is parseAll with its causes apart.
func parseFull(src, shell string) parsed {
	lastParse.Lock()
	defer lastParse.Unlock()
	if !lastParse.set || lastParse.src != src || lastParse.shell != shell {
		lastParse.src, lastParse.shell, lastParse.set, lastParse.result = src, shell, true, parseSource(src, shell)
	}
	return lastParse.result
}

// parseSource parses src, as shell reads it.
func parseSource(src, shell string) parsed {
	c := readEmptied(func(names emptied) *collector { return collect(src, shell, names) }, func(segs []Segment) *shellVars {
		st := &shellVars{}
		st.begin(src, segs)
		return st
	})
	// The user's own ~name stays put where a new HOME moves ~.
	return parsed{c.segs, c.unparsed, c.unplaced, c.runsCode, c.otherHome || c.ownHome && setsHome(c.segs)}
}

// collect is src, as shell reads it, parsed once.
func collect(src, shell string, names emptied) *collector {
	c := &collector{lang: shellLang(shell), names: names}
	c.parse(src, 0)
	// A trap's action runs when the trap fires, after the command at the
	// latest, so its segments come last, and may not run. Another trap may
	// replace it, so a cd in it is no surer.
	c.conditional++
	c.gated++
	c.enterBlock()
	for len(c.traps) > 0 {
		t := c.traps[0]
		c.traps = c.traps[1:]
		c.parse(t.action, 1)
		// Fired mid-command, the action runs where the command is then; with
		// no directory change in either, that's where it's checked.
		c.unplaced = c.unplaced || t.midway && changesDir(c.segs)
	}
	return c
}

// changesDir is whether any call in segs moves the shell's directory.
func changesDir(segs []Segment) bool {
	return slices.ContainsFunc(segs, func(seg Segment) bool {
		return slices.ContainsFunc(seg.Calls, func(call Call) bool {
			i := lead(call.Words)
			return i < len(call.Words) && movesDir(commandName(call.Words[i].Value))
		})
	})
}

type collector struct {
	// names are the command names that may be empty, and leftOut how many
	// readings without one the parse has added.
	names    emptied
	leftOut  int
	lang     syntax.LangVariant // of the parse in progress
	segs     []Segment
	depth    int // of the parse in progress: nested heredocs and env -S strings
	subshell int // how many subshells the walk is inside
	// scopes are the ids of those subshells, outermost first, and scopeIDs
	// the ids handed out.
	scopes   []int
	scopeIDs int
	// conditional is how many places the walk is inside that may not run:
	// the right of && or ||, and any compound (if, case, a function body).
	conditional int
	// skippable is how many of those may be skipped though nothing failed:
	// the right of ||, and any compound but ( ) and { }.
	skippable int
	// gated is how many of the conditional places a condition decides: all
	// but ( ) and { }, and gatedAt what gated was as the innermost open
	// subshell began.
	gated, gatedAt int
	// outerGates is gatedAt of each subshell around that one.
	outerGates []int
	loop       int // the outermost loop the walk is inside, 0 for none
	loops      int // loop ids handed out
	fns        int // function ids handed out
	fn         int // the outermost function the walk is inside, 0 for none
	// blocks are the ids of the blocks the walk is inside, outermost first, and
	// blockIDs the ids handed out (see inBlock).
	blocks   []int
	blockIDs int
	// loopWords is each for variable of that loop, or of one nested in it,
	// and the literal words it takes.
	loopWords map[string][]string
	forVars   []string // of the for loops the walk is inside
	shell     int      // the innermost process of its own, see Segment
	// skipSubst leaves out what the source's own words substitute, but not
	// what a command string in it does.
	skipSubst bool
	// substEnd is where the innermost substitution the walk is inside ends,
	// 0 for none.
	substEnd int
	adrift   bool // inside a heredoc source runs, see Segment
	unparsed bool
	unplaced bool // a trap set whose action can't be placed
	runsCode bool // a zsh expansion that may run a command
	// ownHome and otherHome are whether some ~ is own or other, as tilde has it.
	ownHome, otherHome bool
	traps              []trap // the actions trap commands set, parsed last
	// exitTraps are, per open subshell, the EXIT trap actions set in it,
	// parsed as it closes, where they fire.
	exitTraps [][]string
}

// trap is an action a trap command sets, and whether a termination signal
// fires it mid-command.
type trap struct {
	action string
	midway bool
}

// parseAs is parse in another shell's language: a string or heredoc that
// shell runs.
func (c *collector) parseAs(src string, depth int, lang syntax.LangVariant) {
	saved := c.lang
	c.lang = lang
	defer func() { c.lang = saved }()
	c.parse(src, depth)
}

func (c *collector) parse(src string, depth int) {
	if strings.TrimSpace(src) == "" {
		return
	}
	if depth > 8 {
		c.unparsed = true
		return
	}
	savedDepth, savedEnd := c.depth, c.substEnd
	c.depth, c.substEnd = depth, 0
	defer func() { c.depth, c.substEnd = savedDepth, savedEnd }()
	file, err := syntax.NewParser(syntax.Variant(c.lang)).Parse(strings.NewReader(src), "")
	if file != nil && c.lang == syntax.LangZsh && zshRunsCode(file) {
		c.runsCode = true
	}
	if file != nil {
		c.tildes(file)
	}
	if err == nil {
		c.stmts(src, file.Stmts)
		return
	}
	c.parseAround(src, depth, file, err)
}

// parseAround reads what a failed parse of src leaves runnable: the
// statements before the error, the rest of its line, and the lines after.
// An incomplete command (an unclosed quote at the end) doesn't run in bash
// either.
func (c *collector) parseAround(src string, depth int, file *syntax.File, err error) {
	incomplete := syntax.IsIncomplete(err) && !refusedSubscript(err)
	if !incomplete {
		c.unparsed = true
	}
	line, offset := errorPos(err)
	if file != nil {
		// Every statement completed before the error, same line included:
		// rm -rf ~ in `rm -rf ~; echo $((ls) )`.
		var before []*syntax.Stmt
		for _, s := range file.Stmts {
			if int(s.End().Offset()) <= offset {
				before = append(before, s)
			}
		}
		c.stmts(src, before)
	}
	// The rest of the error line from its next separator on: rm -rf ~ in
	// `echo $((ls) ); rm -rf ~`. A separator inside quotes can only add a
	// false match, never hide a command.
	if !incomplete && offset < len(src) {
		tail := src[offset:]
		if nl := strings.IndexByte(tail, '\n'); nl >= 0 {
			tail = tail[:nl]
		}
		if i := strings.IndexAny(tail, ";&|"); i >= 0 {
			c.parse(tail[i+1:], depth)
		}
	}
	// A reparse is a sibling, so it keeps depth: each runs on shorter input,
	// so the recursion ends however many lines fail.
	if rest := afterLine(src, max(line, 1)); rest != "" {
		c.parse(rest, depth)
	}
}

// refusedSubscript is whether err is mvdan refusing a[b] with no = after it,
// which it calls incomplete at the end of the input: the shell runs a
// substitution in the subscript all the same.
func refusedSubscript(err error) bool {
	pe, ok := errors.AsType[syntax.ParseError](err)
	return ok && strings.HasPrefix(pe.Text, "`a[b]")
}

// errorPos is the line and offset of a parse error; line 1, offset 0 when
// the error carries no position.
func errorPos(err error) (line, offset int) {
	if pe, ok := errors.AsType[syntax.ParseError](err); ok {
		return int(pe.Pos.Line()), int(pe.Pos.Offset())
	}
	return 1, 0
}

// afterLine is src from the line after line on.
func afterLine(src string, line int) string {
	for range line {
		nl := strings.IndexByte(src, '\n')
		if nl < 0 {
			return ""
		}
		src = src[nl+1:]
	}
	return src
}

func (c *collector) stmts(src string, stmts []*syntax.Stmt) {
	for _, s := range stmts {
		c.stmt(src, s)
	}
}

func (c *collector) stmt(src string, s *syntax.Stmt) {
	if s == nil {
		return
	}
	if s.Background || startsCoproc(s) {
		// The shell runs a statement ending in &, or a coproc, in a subshell
		// of its own.
		c.openSubshell()
		defer c.closeSubshell()
	}
	if bin, ok := s.Cmd.(*syntax.BinaryCmd); ok && (bin.Op == syntax.AndStmt || bin.Op == syntax.OrStmt) {
		c.stmt(src, bin.X)
		c.mayNotRun(bin.Op == syntax.OrStmt, func() { c.whenGated(func() { c.inBlock(func() { c.stmt(src, bin.Y) }) }) })
		return
	}
	parts := pipeline(s)
	if parts == nil {
		// A compound command: its own statements, and any substitution in
		// its words (for items, case subjects, [[ ]] operands).
		c.flows(c.compound(src, s, 0))
		return
	}

	c.pastEmpty(src, parts)
	c.pipeline(src, parts, 0)
}

// pipeline collects parts, a pipeline's, less the first leave command names of
// each that may be empty. With any left out, only the calls that lost one are
// kept: the rest are collected without.
func (c *collector) pipeline(src string, parts []*syntax.Stmt, leave int) {
	seg := c.segment(Segment{src: src, end: segmentEnd(parts[len(parts)-1]), sides: len(parts)})
	var flow []staged
	for side, p := range parts {
		call, ok := p.Cmd.(*syntax.CallExpr)
		if p.Cmd == nil {
			// A redirect alone (> f, true | > f) is a call with no words,
			// as x=1 > f is, so its target gets every redirect check.
			call, ok = &syntax.CallExpr{}, true
		}
		var exports, unexports, owns, locals []string
		opaque, declares := false, false
		if decl, isDecl := p.Cmd.(*syntax.DeclClause); isDecl {
			call, ok = c.declCall(src, decl), true
			exports, unexports, opaque = exportNames(decl), unexportNames(decl), declOpaque(decl)
			owns, locals = localNames(decl)
			declares = true
		}
		if !ok {
			// ( ... ) or { ... } inside a pipeline: its statements and its
			// redirects are segments of their own.
			before := len(c.segs)
			flow = append(flow, c.compound(src, p, side)...)
			if leave > 0 {
				c.segs = c.segs[:before]
			}
			seg.endsNested = side == len(parts)-1
			continue
		}
		cl, left := c.call(src, p, call, leave)
		cl.Exports, cl.unexports, cl.owns, cl.locals, cl.decl, cl.declOpaque, cl.end = exports, unexports, owns, locals, declares, opaque, segmentEnd(p)
		if leave == 0 || left > 0 {
			seg.Calls = append(seg.Calls, cl)
		}
		flow = append(flow, staged{cl, side*stagesPerSide + 1, false})
	}
	if len(seg.Calls) > 0 {
		c.segs = append(c.segs, seg)
	}
	c.flows(flow)
}

// whenGated collects a part a condition decides.
func (c *collector) whenGated(collect func()) {
	c.gated++
	collect()
	c.gated--
}

// mayNotRun collects a part that may not run, and with skips, one that may
// be skipped though nothing failed.
func (c *collector) mayNotRun(skips bool, collect func()) {
	conditional, skippable := c.conditional, c.skippable
	c.conditional++
	if skips {
		c.skippable++
	}
	collect()
	c.conditional, c.skippable = conditional, skippable
}

// branches is whether cmd, a compound command, decides what in it runs:
// every one but ( ) and { }.
func branches(cmd syntax.Command) bool {
	switch cmd.(type) {
	case *syntax.Subshell, *syntax.Block:
		return false
	}
	return true
}

// segment is seg with where the collector is in the command: what holds seg,
// and what decides whether it runs.
func (c *collector) segment(seg Segment) Segment {
	seg.adrift, seg.subshell, seg.scopes, seg.shell = c.adrift, c.subshell > 0, slices.Clone(c.scopes), c.shell
	seg.conditional, seg.skippable, seg.gated = c.conditional > 0, c.skippable > 0, c.gated > c.gatedAt
	seg.fn, seg.blocks, seg.loop, seg.loopWords, seg.forVars = c.fn, c.blocks, c.loop, c.loopWords, c.forVars
	return seg
}

// compoundRedirs is a compound command's own redirects ({ cat; } < .env,
// done > f) as a call with no words in a segment of its own, the shape a
// redirect alone has, so each gets the same read and write checks.
func (c *collector) compoundRedirs(src string, s *syntax.Stmt) {
	if len(s.Redirs) == 0 {
		return
	}
	redirs, _ := c.call(src, s, &syntax.CallExpr{}, 0)
	c.segs = append(c.segs, c.segment(Segment{src: src, end: segmentEnd(s), Calls: []Call{redirs}}))
}

// segmentEnd is where a pipeline ends: its last command's last word or
// redirect, not the statement's end, which takes in a trailing ; or &. A
// stage that is a redirect alone (true | >f) has no command.
func segmentEnd(last *syntax.Stmt) int {
	end := int(last.Pos().Offset())
	if last.Cmd != nil {
		end = int(last.Cmd.End().Offset())
	}
	for _, r := range last.Redirs {
		if r.Hdoc == nil {
			end = max(end, int(r.End().Offset()))
		}
	}
	return end
}

// call reads one simple command of a pipeline: its words, assignments, and
// redirects, parsing any string env -S runs and any substitution in them. It
// leaves out up to leave command names that may be empty, and gives how many it
// did; the reading that leaves none out has the substitutions.
func (c *collector) call(src string, p *syntax.Stmt, call *syntax.CallExpr, leave int) (cl Call, left int) {
	if leave == 0 {
		for _, a := range call.Assigns {
			c.inner(src, a)
		}
		for _, w := range call.Args {
			c.inner(src, w)
		}
		for _, r := range p.Redirs {
			c.inner(src, r.Word)
		}
	}
	cl.Assigns, cl.plainValues = assignsOf(src, call.Assigns)
	for _, a := range call.Assigns {
		if a.Append && a.Name != nil {
			cl.appends = append(cl.appends, a.Name.Value)
		}
	}
	if len(call.Args) > 0 {
		cl.start = int(call.Args[0].Pos().Offset())
	} else {
		cl.start = int(p.Pos().Offset())
	}
	cl.Words, left = c.names.without(src, wordsOf(src, call.Args), leave)
	c.embedded(&cl)
	cl.Redirs = append(cl.Redirs, timeOutputs(cl.Words)...)
	for _, r := range p.Redirs {
		c.redirect(src, r, &cl)
	}
	return cl, left
}

// assignsOf is assigns as NAME=value, and the offsets of each literal value.
func assignsOf(src string, assigns []*syntax.Assign) (out []string, plain [][2]int) {
	for _, a := range assigns {
		if a.Name == nil {
			continue
		}
		value := ""
		if a.Value != nil {
			value = wordValue(src, a.Value)
			if literal(a.Value.Parts) {
				plain = append(plain, [2]int{int(a.Value.Pos().Offset()), int(a.Value.End().Offset())})
			}
		}
		out = append(out, a.Name.Value+"="+value)
	}
	return out, plain
}

// redirect records r on cl: a heredoc's body, a < input, or a > target.
func (c *collector) redirect(src string, r *syntax.Redirect, cl *Call) {
	if strings.HasPrefix(r.Op.String(), "<") {
		cl.otherFD = cl.otherFD || r.Op == syntax.DplIn || r.N != nil && r.N.Value != "0"
	}
	if r.Hdoc != nil {
		c.heredoc(src, r, cl)
		return
	}
	if r.Word == nil {
		return
	}
	target := wordOf(src, r.Word)
	switch op := r.Op.String(); {
	case r.Op == syntax.WordHdoc: // bash <<< "rm -rf ~" runs its word
		cl.Heredocs = append(cl.Heredocs, target.Value)
		cl.builtHere = cl.builtHere || !target.literal && expansion.MatchString(target.Value)
	case r.Op == syntax.RdrIn:
		cl.Inputs = append(cl.Inputs, target)
	case strings.Contains(op, ">"):
		// >&2 duplicates an fd and >&- closes one: the target is "&2" or
		// "&-", never a file name. >& file writes file, like &>.
		if r.Op == syntax.DplOut && fdTarget.MatchString(target.Value) {
			target.Value = "&" + target.Value
		}
		cl.Redirs = append(cl.Redirs, Redir{op, target})
	}
}
