package bashguard

import (
	"maps"
	"regexp"
	"slices"
	"strings"

	"mvdan.cc/sh/v3/syntax"

	"github.com/ku5ic/claude-kit/go/internal/classify"
)

// runs blocks what a find -exec, xargs, or fd -x runs where the rules block
// that command typed alone. An ask in it is dropped, so it passes as if
// unread.
func (c *command) runs() error {
	args := c.args
	if c.name == "fd" || c.name == "fdfind" {
		args = execSplit(args)
	}
	words := append([]string{c.name}, values(args)...)
	for _, span := range classify.ExecSpans(words) {
		// The spans count the name as word 0.
		if err := c.run(args[span.From-1:span.To-1], c.appends(words[1:span.From], words[span.From:span.To])); err != nil {
			return err
		}
	}
	return nil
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
		raw := cmd
		if quoted, err := syntax.Quote(cmd, syntax.LangBash); err == nil && w.literal {
			raw = quoted
		}
		out = append(out, Word{Value: opt, Raw: opt, literal: true}, Word{Value: cmd, Raw: raw, literal: w.literal})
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

// run checks words, a command c runs, in a state of its own: what it sets
// or moves stays in a child process. partial is whether c adds words to it
// when it runs.
func (c *command) run(words []Word, partial bool) error {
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
	}
	if wrap, _ := shellMode(args); wrap && runsC(name) {
		// sh -c '...' _ {}: the string's $1 is whatever file is found, so
		// the words after it say nothing. One the parser can't read is left.
		at := cString(args)
		if at < 0 || !shells[name] || !words[i+1+at].literal {
			return nil
		}
		words = words[:i+1+at+1]
	}
	raw := make([]string, 0, len(words))
	for _, w := range words {
		raw = append(raw, w.Raw)
	}
	cmd := strings.Join(raw, " ")
	// c's own parse already listed what the words substitute.
	p := &collector{lang: shellLang(c.st.h.Shell), skipSubst: true}
	p.parse(cmd, 0)
	child := &state{dirs: dirs{home: c.st.home, cwd: c.st.cwd, prev: c.st.prev, lost: c.st.lost}, h: c.st.h, cfg: c.st.cfg, managers: c.st.managers, roots: c.st.roots, shadowed: true, partial: partial}
	child.refBytes = c.st.refBytes
	child.begin(cmd, p.segs)
	maps.Copy(child.vars, c.st.vars)
	maps.Copy(child.exported, c.st.exported)
	// The command inherits what c runs with, as in HUSKY=0 xargs git commit.
	for _, a := range c.assigns {
		name, value, _ := strings.Cut(a, "=")
		child.vars[name], child.exported[name] = value, true
	}
	return child.checkSegments()
}
