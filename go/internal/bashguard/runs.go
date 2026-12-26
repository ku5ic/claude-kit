package bashguard

import (
	"cmp"
	"regexp"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/classify"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/guard"
)

// parallels are GNU parallel's names. It joins its words and has a shell read
// them again, by quoting rules of its own.
var parallels = nameSet("parallel", "env_parallel", "sem")

// runs blocks what a find -exec, xargs, or fd -x runs where the rules block
// that command typed alone, and asks where they ask. What a parallel runs, the
// guard can't tell.
func (c *command) runs() error {
	if parallels[c.name] && !slices.Equal(c.values(), []string{"--version"}) {
		c.st.ask("guard-bash can't check what "+c.name+" runs, which it quotes in its own way; confirm it", "computed-command")
	}
	for _, r := range runsOf(c.name, c.args) {
		readings, ok := c.st.scripts(r.words)
		if !ok {
			c.st.ask(c.name+" runs a -c string guard-bash can't read; confirm it", "computed-command")
		}
		for _, words := range readings {
			if err := c.runsReading(execRun{r.options, words}); err != nil {
				return err
			}
		}
	}
	return nil
}

// runsReading is runs for r, one reading of a command c runs.
func (c *command) runsReading(r execRun) error {
	partial := c.appends(values(r.options), values(r.words))
	if err := c.run(r, partial); err != nil {
		return err
	}
	if c.name == "find" {
		if err := c.runsOnListed(r, partial); err != nil {
			return err
		}
	}
	c.asksOnReached(r)
	return nil
}

// scripts is words, a command another one runs, once for each text that the
// string a shell's -c runs in it may read as, that string then literal. ok is
// false when the guard can't read the string.
func (st *state) scripts(words []Word) (readings [][]Word, ok bool) {
	i := lead(words)
	if i >= len(words) || !runsC(commandName(words[i].Value)) {
		return [][]Word{words}, true
	}
	args := values(words[i+1:])
	if wrap, _ := shellMode(args); !wrap {
		return [][]Word{words}, true
	}
	at := cString(args)
	if at < 0 || !shells[commandName(words[i].Value)] {
		return nil, false
	}
	at += i + 1
	texts, ok := st.scriptTexts(words[at])
	for _, text := range texts {
		reading := slices.Clone(words)
		reading[at] = quotedWord(text)
		readings = append(readings, reading)
	}
	return readings, ok
}

// scriptTexts is each text script, the word of a -c string, may give the shell
// that runs it. ok is false when some part is unread, or when a quote keeps
// one $ as text and another isn't.
func (st *state) scriptTexts(script Word) (texts []string, ok bool) {
	live := liveDollars(script.Raw)
	switch {
	case script.literal || live == 0 && !strings.Contains(script.Raw, "`"):
		return []string{script.Value}, true
	case live != strings.Count(script.Value, "$") || st.unread(script):
		return nil, false
	}
	return st.readAll(st.segs[st.at], []string{script.Value}), true
}

// runsOnListed checks r, a command this find runs, on each protected file the
// find surely names or may: one it reads, and a startup file it writes.
func (c *command) runsOnListed(r execRun, partial bool) error {
	w := c.walkFrom(c.st.may.ds)
	for _, file := range w.listed(w.searchOf(c.args, r)) {
		for _, words := range w.bound(filled(r.words, file)) {
			if err := c.run(execRun{r.options, words}, partial); err != nil {
				return err
			}
			w.run(words, w.ds, c.env)
		}
	}
	c.st.may.full = c.st.may.full || w.full
	for _, f := range w.out {
		if guard.IsRCFile(c.st.cfg, c.st.home, f.written) {
			return c.block(guard.RCWriteBlock, "rc-redirect")
		}
		if guard.InGitDir(fsx.Names(f.written)) {
			return c.block(guard.GitDirBlock, "git-dir-edit")
		}
	}
	return nil
}

// execRun is a command that a find, xargs, or fd runs, and the words before it.
type execRun struct{ options, words []Word }

// runsOf is each command that name, a find, xargs, or fd, runs with args; none
// for any other name.
func runsOf(name string, args []Word) []execRun {
	if name == "fd" || name == "fdfind" {
		args = execSplit(args)
	}
	spans := classify.ExecSpans(append([]string{name}, values(args)...))
	out := make([]execRun, 0, len(spans))
	for _, span := range spans {
		// The spans count the name as word 0.
		out = append(out, execRun{args[:span.From-1], args[span.From-1 : span.To-1]})
	}
	return out
}

// runsOthers is whether some call in segs is a find, xargs, or fd that runs a
// command.
func runsOthers(segs []Segment) bool {
	return slices.ContainsFunc(segs, func(seg Segment) bool {
		return slices.ContainsFunc(seg.Calls, func(call Call) bool {
			i := lead(call.Words)
			return i < len(call.Words) && len(runsOf(commandName(call.Words[i].Value), call.Words[i+1:])) > 0
		})
	})
}

// reparse is words, a command another one runs, as its source and that parsed.
// readies gives st what the command that runs it passes on, for that source and
// its segments. ok is false for a shell's -c string that isn't literal.
func reparse(words []Word, shell string, readies func(st *shellVars, cmd string, segs []Segment)) (cmd string, p *collector, ok bool) {
	i := lead(words)
	if i >= len(words) {
		return "", nil, false
	}
	args := values(words[i+1:])
	if wrap, _ := shellMode(args); wrap && runsC(commandName(words[i].Value)) {
		// sh -c '...' _ {}: the string's $1 is whatever file is found, so
		// the words after it say nothing.
		at := cString(args)
		if at < 0 || !shells[commandName(words[i].Value)] || !words[i+1+at].literal {
			return "", nil, false
		}
		words = words[:i+1+at+1]
	}
	raw := make([]string, 0, len(words))
	for _, w := range words {
		raw = append(raw, w.Raw)
	}
	cmd = strings.Join(raw, " ")
	// The outer command's parse already listed what the words substitute.
	return cmd, parseInner(cmd, shell, true, readies), true
}

// parseInner parses cmd, which another command or a function's call runs, as
// reparse has it. skipSubst leaves out what its own words substitute.
func parseInner(cmd, shell string, skipSubst bool, readies func(st *shellVars, cmd string, segs []Segment)) *collector {
	return readEmptied(func(names emptied) *collector {
		c := &collector{lang: shellLang(shell), skipSubst: skipSubst, names: names}
		c.parse(cmd, 0)
		return c
	}, func(segs []Segment) *shellVars {
		st := &shellVars{}
		readies(st, cmd, segs)
		return st
	})
}

// fdExecAttached is fd's option to run a command with that command in the
// same word: --exec=cmd, --exec-batch=cmd, -x=cmd, -xcmd, or -Hxcmd.
var fdExecAttached = regexp.MustCompile(`^(?:(--exec|--exec-batch)=|(-[HIsigaLpFlqu01]*[xX])=?)(.+)$`)

// execSplit is fd's args with each fdExecAttached word split in two, so its
// command starts the one fd runs. The split reads the word's value, and a
// literal command is quoted again for the parse that reads it.
func execSplit(args []Word) []Word {
	var out []Word
	for _, w := range args {
		m := fdExecAttached.FindStringSubmatch(w.Value)
		if m == nil {
			out = append(out, w)
			continue
		}
		opt, cmd := m[1]+m[2], m[3]
		command := Word{Value: cmd, Raw: cmd}
		if w.literal {
			command = quotedWord(cmd)
		}
		out = append(out, Word{Value: opt, Raw: opt, literal: true}, command)
	}
	return out
}

// appends is whether c, run with options and then cmd, adds a word to cmd
// when it runs it: fd always, find where cmd has a {}, and xargs unless an
// option puts the input in place of a marker.
func (c *command) appends(options, cmd []string) bool {
	switch c.name {
	case "find":
		return slices.Contains(cmd, "{}")
	case "xargs":
		return !slices.ContainsFunc(options, replaces)
	}
	return true
}

// replaces is whether xargs option opt puts the input in place of a marker:
// -I, -J, GNU's -i, and --replace, or a prefix of it.
func replaces(opt string) bool {
	if name, _, _ := strings.Cut(opt, "="); strings.HasPrefix(name, "--") {
		return len(name) > 2 && strings.HasPrefix("--replace", name)
	}
	i := strings.IndexAny(opt, "i"+classify.XargsValueLetters)
	return strings.HasPrefix(opt, "-") && i > 0 && strings.ContainsRune("IJi", rune(opt[i]))
}

// marksOf are the texts that c, a find, fd, or xargs, puts a file or its input
// in place of.
func (c *command) marksOf() []string {
	switch c.name {
	case "find":
		return []string{"{}"}
	case "fd", "fdfind":
		return []string{"{}", "{/}", "{//}", "{.}", "{/.}"}
	}
	var out []string
	for _, r := range runsOf(c.name, c.args) {
		for i, opt := range r.options {
			if replaces(opt.Value) {
				out = append(out, cmp.Or(replaced(values(r.options[i:])), "{}"))
			}
		}
	}
	return out
}

// replaced is the marker that the xargs option starting words names, "" for
// one that keeps {}.
func replaced(words []string) string {
	opt := words[0]
	if strings.HasPrefix(opt, "--") {
		_, mark, _ := strings.Cut(opt, "=")
		return mark
	}
	at := strings.IndexAny(opt, "IJi")
	if mark := opt[at+1:]; mark != "" || opt[at] == 'i' || len(words) == 1 {
		return mark
	}
	return words[1]
}

// marked is whether text holds one of st's marks, so what it is comes from
// what another command finds or reads.
func (st *state) marked(text string) bool {
	return slices.ContainsFunc(st.marks, func(mark string) bool { return strings.Contains(text, mark) })
}

// marksProgram is whether the last part of path, a command's name, is marked.
func (st *state) marksProgram(path string) bool {
	const at = "\x00"
	for _, mark := range st.marks {
		path = strings.ReplaceAll(path, mark, at)
	}
	return strings.Contains(lastPart(path), at)
}

// child is the state of a command that one of st's runs, where st is now.
func (st *state) child(partial bool) *state {
	return &state{dirs: dirs{home: st.home, cwd: st.cwd, prev: st.prev, lost: st.lost}, h: st.h, cfg: st.cfg, managers: st.managers, roots: st.roots,
		shadowed: true, partial: partial, outer: st, callsLeft: st.callsLeft, may: places{ds: slices.Clone(st.may.ds)}, ownHooks: st.ownHooks}
}

// run checks r, a command c runs, in a state of its own: what it sets or moves
// stays in a child process. partial is whether c adds words to it when it runs.
func (c *command) run(r execRun, partial bool) error {
	words := r.words
	i := lead(words)
	if i >= len(words) {
		return nil
	}
	name, args := commandName(words[i].Value), values(words[i+1:])
	switch {
	case name == "rm" && c.name == "find":
		return c.block("find -exec rm", "find-exec-rm")
	case name == "rm" && c.name == "xargs" && slices.ContainsFunc(args, func(v string) bool { return rmFlag(v, "rRfF") }):
		return c.block(xargsRmBlock, "xargs-rm")
	case (name == "rm" || name == "unlink") && c.name != "xargs":
		c.st.ask(c.name+" runs "+name+" on each file it finds; confirm the search", "find-exec-rm")
	}
	cmd, p, ok := reparse(words, c.st.h.Shell, c.passesOn)
	if !ok {
		return nil
	}
	child := c.st.child(partial)
	child.script, child.marks = scriptAt(words) >= 0, c.marksOf()
	if child.script {
		c.askUnreadScript(r, partial)
	}
	c.passesOn(&child.shellVars, cmd, p.segs)
	return c.st.checkChild(child)
}

// passesOn gives st, about to check cmd parsed as segs, the variables that c
// hands a command it runs.
func (c *command) passesOn(st *shellVars, cmd string, segs []Segment) {
	st.inherit(&c.st.shellVars, cmd, segs, c.env)
}

// checkChild checks child, a command that one of st's runs, readied. What it
// asks, st asks.
func (st *state) checkChild(child *state) error {
	err := child.checkSegments()
	st.may.full = st.may.full || child.may.full
	if child.pending != "" {
		st.ask(child.pending, child.pendingRule)
	}
	return err
}
