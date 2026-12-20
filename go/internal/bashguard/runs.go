package bashguard

import (
	"maps"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/classify"
)

// runs blocks what a find -exec, xargs, or fd -x runs where the rules block
// that command typed alone. An ask in it is dropped, so it passes as if
// unread.
func (c *command) runs() error {
	for _, span := range classify.ExecSpans(append([]string{c.name}, c.values()...)) {
		// The spans count the name as word 0.
		if err := c.run(c.args[span.From-1 : span.To-1]); err != nil {
			return err
		}
	}
	return nil
}

// run checks words, a command c runs, in a state of its own: what it sets
// or moves stays in a child process.
func (c *command) run(words []Word) error {
	i := lead(words)
	if i >= len(words) {
		return nil
	}
	name, args := baseName(words[i].Value), values(words[i+1:])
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
	child := &state{dirs: dirs{home: c.st.home, cwd: c.st.cwd, prev: c.st.prev, lost: c.st.lost}, h: c.st.h, cfg: c.st.cfg, managers: c.st.managers, shadowed: true}
	child.begin(cmd, parseSource(cmd, c.st.h.Shell).segs)
	maps.Copy(child.vars, c.st.vars)
	maps.Copy(child.exported, c.st.exported)
	return child.checkSegments()
}
