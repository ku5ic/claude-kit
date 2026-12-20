package bashguard

import (
	"slices"
	"strings"
)

// scriptOptions is how an interpreter reads the options before its script,
// each a string of short letters: inline gives the code or module in its
// place, next takes a value, in the rest of the word or the next one, and
// rest takes one only from the rest of the word. inlineLong and nextLong are
// the same for long options.
type scriptOptions struct {
	inline, next, rest   string
	inlineLong, nextLong []string
}

// interpreterOptions are from each one's own help: python 3, perl 5, ruby,
// php, and node. perl's and ruby's -l and -0 take only digits, so the letters
// after those still count (-lane).
var interpreterOptions = map[string]scriptOptions{
	"python": {inline: "cm", next: "WX"},
	"perl":   {inline: "eE", next: "I", rest: "CDFimMVx"},
	"ruby":   {inline: "e", next: "CEIr", rest: "FKTWix"},
	"php":    {inline: "BERr", next: "Scdtz"},
	"node": {inline: "ep", next: "Cr", inlineLong: []string{"--eval", "--print"},
		nextLong: []string{"--conditions", "--env-file", "--experimental-loader", "--import", "--loader", "--require"}},
}

// read is whether option w gives the code itself, and whether its value is
// the next word.
func (o scriptOptions) read(w string) (inline, next bool) {
	if strings.HasPrefix(w, "--") {
		name, _, _ := strings.Cut(w, "=")
		return slices.Contains(o.inlineLong, name), slices.Contains(o.nextLong, w)
	}
	for i := 1; i < len(w); i++ {
		switch c := w[i]; {
		case strings.IndexByte(o.inline, c) >= 0:
			return true, false
		case strings.IndexByte(o.next, c) >= 0:
			return false, i == len(w)-1
		case c == ':' || strings.IndexByte(o.rest, c) >= 0:
			return false, false
		}
	}
	return false, false
}

// stdinFiles name an interpreter's own stdin.
var stdinFiles = nameSet("/dev/stdin", "/dev/fd/0", "/proc/self/fd/0")

// startFiles are the files bash reads as it starts, given with --rcfile or
// --init-file.
func (c *command) startFiles() []string {
	var out []string
	for i, w := range c.args {
		if i > 0 && runsC(c.name) && (c.args[i-1].Value == "--rcfile" || c.args[i-1].Value == "--init-file") {
			out = append(out, w.Raw)
		}
	}
	return out
}

// script is the source of the word naming the file an interpreter runs, ""
// when it reads stdin, or inline when an option gives its code.
func (c *command) script() (raw string, inline bool) {
	if runsC(c.name) {
		wrap, at := shellMode(c.values())
		if at < 0 {
			return "", wrap
		}
		return c.args[at].Raw, false
	}
	name := c.name
	if strings.HasPrefix(name, "python") {
		name = "python"
	}
	for i := 0; i < len(c.args); i++ {
		w := c.args[i]
		if w.Value == "-" {
			return "", false
		}
		if !strings.HasPrefix(w.Value, "-") {
			return w.Raw, false
		}
		inline, next := interpreterOptions[name].read(w.Value)
		if inline {
			return "", true
		}
		i += boolInt(next)
	}
	return "", false
}
