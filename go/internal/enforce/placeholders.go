package enforce

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"mvdan.cc/sh/v3/syntax"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
)

// Command is g's body with its files in place: a word holding {files}
// repeated once per file, and one holding {dirs} once per file's directory,
// each relative to where it runs. A body no file can go into safely, which
// resolve skips, stays as it is.
func (g Gate) Command() string {
	cmd, why := g.fill()
	if why != "" {
		return g.Body
	}
	return cmd
}

// fill is Command, or why a file name can't go into g's body.
func (g Gate) fill() (cmd, why string) {
	if len(g.Files) == 0 {
		return g.Body, ""
	}
	var files, dirs []string
	for _, f := range g.Files {
		rel := fsx.Rel(g.Dir, f)
		// A file named like a flag would be read as one.
		if strings.HasPrefix(rel, "-") {
			rel = "./" + rel
		}
		files = append(files, rel)
		if dir := filepath.Dir(rel); dir == "." {
			dirs = append(dirs, ".")
		} else {
			dirs = append(dirs, "./"+dir)
		}
	}
	slices.Sort(dirs)
	return Fill(g.Body, map[string][]string{"{files}": files, "{dirs}": slices.Compact(dirs)})
}

// anyPlaceholder is a placeholder Fill may be given values for.
var anyPlaceholder = regexp.MustCompile(`\{(?:files|dirs|file)\}`)

// Fill is body with each placeholder replaced by its values, shell-quoted: a
// word holding one is repeated once per value, and quotes around nothing else
// are dropped. bash runs the result, so in a longer quoted string, whose
// quotes a value's own would end, only a value that needs no quoting goes in.
// For any other, why says so.
func Fill(body string, values map[string][]string) (cmd, why string) {
	file, err := syntax.NewParser().Parse(strings.NewReader(body), "")
	if err != nil {
		return "", "can't read the command"
	}
	var b strings.Builder
	last := 0
	for _, m := range anyPlaceholder.FindAllStringIndex(body, -1) {
		name := body[m[0]:m[1]]
		vals, ok := values[name]
		if !ok {
			continue
		}
		s := siteOf(file, body, m[0], name)
		if s.from < last {
			return "", "one word of its command takes files twice"
		}
		text, bad := s.fill(body, vals)
		if bad != "" {
			return "", fmt.Sprintf("its command quotes its files, where the name %s could run as code", bad)
		}
		b.WriteString(body[last:s.from] + text)
		last = s.to
	}
	return b.String() + body[last:], ""
}

// site is where a placeholder sits: the word [from, to) of the body, or the
// placeholder alone when list is set, as the text around it isn't one word.
type site struct {
	from, to   int
	start, end int  // the placeholder, with quotes around nothing else
	quoted     bool // a value's own quotes wouldn't hold there
	list       bool // the whole list goes in once
	backquoted bool // inside backticks, which a backtick or backslash ends
}

// siteOf is the site of the placeholder name at offset in body, parsed as
// file, read from the nodes that hold it, innermost first.
func siteOf(file *syntax.File, body string, offset int, name string) site {
	s := site{start: offset, end: offset + len(name)}
	s.from, s.to = s.start, s.end
	word := false // whether the word holding it was reached
	for _, n := range slices.Backward(holding(file, offset)) {
		if _, ok := n.(*syntax.Word); ok && !word {
			word = true
			s.from, s.to = span(n)
		} else if text := quotedText(n, body); !word && text != "" {
			if text[1:len(text)-1] == name {
				s.start, s.end = span(n)
			} else {
				s.quoted = true
				s.list = s.list || strings.ContainsAny(text, " \t\n")
			}
		}
		s.within(n, offset)
	}
	if s.list {
		s.from, s.to = s.start, s.end
	}
	return s
}

// readsAgain is whether the call of args reads the word at offset again as
// code: eval any of its words, a shell the one after -c.
func readsAgain(args []*syntax.Word, offset int) bool {
	for i, w := range args {
		if w.Lit() == "eval" || i > 0 && holds(w, offset) && codeFlag.MatchString(args[i-1].Lit()) {
			return true
		}
	}
	return false
}

// codeFlag is a shell's -c, alone or ending a group.
var codeFlag = regexp.MustCompile(`^-[a-z]*c$`)

// quotedText is n's source, quotes included, when n is a quoted string.
func quotedText(n syntax.Node, body string) string {
	switch n.(type) {
	case *syntax.SglQuoted, *syntax.DblQuoted:
		from, to := span(n)
		return body[from:to]
	}
	return ""
}

// within notes what n, a node that holds s at offset, makes of a value there.
func (s *site) within(n syntax.Node, offset int) {
	switch n := n.(type) {
	case *syntax.ParamExp, *syntax.ArithmExp, *syntax.ArithmCmd, *syntax.LetClause:
		s.quoted, s.list = true, true
	case *syntax.Redirect:
		if n.Hdoc != nil && holds(n.Hdoc, offset) {
			s.quoted, s.list = true, true
		}
	case *syntax.Assign:
		// A={files} is repeated whole, since A=a b runs b.
		if from, to := span(n); to == s.to && n.Value != nil && int(n.Value.Pos().Offset()) == s.from {
			s.from = from
		}
	case *syntax.CallExpr:
		s.quoted = s.quoted || readsAgain(n.Args, offset)
	case *syntax.CmdSubst:
		s.backquoted = s.backquoted || n.Backquotes
	}
}

// span is where n sits in its source.
func span(n syntax.Node) (from, to int) { return int(n.Pos().Offset()), int(n.End().Offset()) }

// holds is whether offset falls in n.
func holds(n syntax.Node, offset int) bool {
	from, to := span(n)
	return from <= offset && offset < to
}

// holding is the nodes of file that hold offset, outermost first.
func holding(file *syntax.File, offset int) []syntax.Node {
	var nodes []syntax.Node
	syntax.Walk(file, func(n syntax.Node) bool {
		if n == nil {
			return false
		}
		if holds(n, offset) {
			nodes = append(nodes, n)
		}
		return true
	})
	return nodes
}

// fill is body's text at s with values in place, or the first of them that
// would run as code there.
func (s site) fill(body string, values []string) (text, bad string) {
	before, after := body[s.from:s.start], body[s.end:s.to]
	out := make([]string, len(values))
	for i, v := range values {
		q := Quote(v)
		if s.quoted && q != v || s.backquoted && strings.ContainsAny(q, "`\\") {
			return "", v
		}
		out[i] = before + q + after
	}
	return strings.Join(out, " "), ""
}

// Quote is s as one shell word.
func Quote(s string) string {
	if q, err := syntax.Quote(s, syntax.LangBash); err == nil {
		return q
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
