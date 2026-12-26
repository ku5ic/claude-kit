// Package classify reads a task body or a CI step as shell and says what
// each command in it is: a reference to another task, a fan-out across
// workspace packages, a cd or an export the commands after it depend on,
// or something else, whose role gap-fill answers.
package classify

import (
	"regexp"
	"slices"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

// Kind is what one command is.
type Kind int

const (
	Other  Kind = iota // any other command: a tool, a build, an echo
	Ref                // runs other tasks
	FanOut             // runs a task across workspace packages
	Cd                 // a literal cd, which later commands depend on
	Export             // export K=V, or a bare K=V
)

// TaskRef is a task a command runs: its provider, the directory relative to
// the body's (make -C web), its name, and the arguments passed after --.
type TaskRef struct {
	Provider string
	Dir      string
	Name     string
	Args     []string
}

// Command is one simple command of a body.
type Command struct {
	Kind  Kind
	Words []string // after wrappers and tool runners
	Env   []string // K=V assignments in front of it, or in a wrapper
	Refs  []TaskRef
	// Expansion: a word held a variable; Words ends at it with "$".
	Expansion bool
	Line      uint     // the body line its statement starts on
	Globs     []string // words with an unquoted glob, which a shell expands
}

// Result is a whole body. Opaque says why it can't be read (a pipe, ||,
// a subshell, command substitution, a parse error); its Commands are then
// empty.
type Result struct {
	Commands []Command
	Opaque   string
}

// Lookup reports whether provider has a task called name in dir (relative
// to the body's directory).
type Lookup func(provider, dir, name string) bool

// Body classifies body.
func Body(body string, lookup Lookup) Result {
	file, err := parse(body)
	if err != nil {
		return Result{Opaque: "parse error"}
	}
	c := &classifier{lookup: lookup}
	for _, stmt := range file.Stmts {
		n := len(c.out)
		c.stmt(stmt)
		if c.opaque != "" {
			return Result{Opaque: c.opaque}
		}
		for i := n; i < len(c.out); i++ {
			c.out[i].Line = stmt.Pos().Line()
		}
	}
	return Result{Commands: c.out}
}

type classifier struct {
	lookup Lookup
	out    []Command
	opaque string
}

func (c *classifier) stmt(s *syntax.Stmt) {
	switch {
	case s.Background || s.Coprocess:
		c.opaque = "background job"
		return
	case s.Negated:
		c.opaque = "negated command"
		return
	}
	for _, r := range s.Redirs {
		if !harmlessRedirect(r) {
			c.opaque = "redirect"
			return
		}
	}
	switch cmd := s.Cmd.(type) {
	case *syntax.CallExpr:
		c.call(cmd)
	case *syntax.BinaryCmd:
		if cmd.Op != syntax.AndStmt {
			c.opaque = cmd.Op.String()
			return
		}
		c.stmt(cmd.X)
		if c.opaque == "" {
			c.stmt(cmd.Y)
		}
	case *syntax.DeclClause:
		c.decl(cmd)
	default:
		c.opaque = "compound command"
	}
}

// decl reads an export as the variables it sets; any other declaration, or
// an assignment before it, whose value may run a command, is opaque. export FOO re-exports FOO's current value, so it sets nothing.
func (c *classifier) decl(cmd *syntax.DeclClause) {
	if cmd.Variant.Value != "export" {
		c.opaque = cmd.Variant.Value
		return
	}
	if len(cmd.Assigns) > 0 {
		c.opaque = "assignment before export"
		return
	}
	var env []string
	for _, a := range cmd.Args {
		if a.Name == nil || a.Naked {
			continue
		}
		kv, ok := assignment(a)
		if !ok {
			c.opaque = "export with an expansion"
			return
		}
		env = append(env, kv)
	}
	c.out = append(c.out, Command{Kind: Export, Env: env})
}

// assignment is a as K=V; ok is false when its value holds an expansion.
func assignment(a *syntax.Assign) (string, bool) {
	if a.Value == nil {
		return a.Name.Value + "=", true
	}
	v, ok := literal(a.Value)
	return a.Name.Value + "=" + v, ok
}

// harmlessRedirect is a redirect that writes no file: to /dev/null, or a
// file descriptor duplicated onto another (2>&1).
func harmlessRedirect(r *syntax.Redirect) bool {
	if r.Op == syntax.DplOut || r.Op == syntax.DplIn {
		return true
	}
	target, ok := literal(r.Word)
	return ok && target == "/dev/null"
}

func (c *classifier) call(call *syntax.CallExpr) {
	var env []string
	for _, a := range call.Assigns {
		kv, ok := assignment(a)
		if !ok {
			// FOO=$BAR: later commands see a value the kit can't know.
			c.out = append(c.out, Command{Kind: Other, Words: []string{a.Name.Value + "=$"}, Expansion: true})
			return
		}
		env = append(env, kv)
	}
	var words, globs []string
	for _, w := range call.Args {
		if hasCmdSubst(w) {
			c.opaque = "command substitution"
			return
		}
		v, ok := literal(w)
		bare := unquoted(w)
		if ok && (strings.HasPrefix(bare, "~") || braces.MatchString(bare)) {
			ok = false // ~ and {a,b}: a shell rewrites them; exec doesn't
		}
		if !ok {
			// Keep the literal words before it, so cd "$DIR" still reads
			// as a cd the kit can't follow.
			c.out = append(c.out, Command{Kind: Other, Words: append(words, "$"), Env: env, Expansion: true})
			return
		}
		if strings.ContainsAny(bare, "*?[") {
			globs = append(globs, v)
		}
		words = append(words, v)
	}
	if len(words) == 0 {
		c.out = append(c.out, Command{Kind: Export, Env: env})
		return
	}
	cmds := c.words(words, env)
	for i := range cmds {
		cmds[i].Globs = globs
	}
	c.out = append(c.out, cmds...)
}

var braces = regexp.MustCompile(`\{[^{}]*(,|\.\.)[^{}]*\}`)

// unquoted is w's text outside quotes, where a shell expands globs, braces,
// and a leading ~.
func unquoted(w *syntax.Word) string {
	var b strings.Builder
	for _, part := range w.Parts {
		if lit, ok := part.(*syntax.Lit); ok {
			b.WriteString(lit.Value)
		} else {
			b.WriteString("\x00")
		}
	}
	return b.String()
}

// words classifies one command's literal words; concurrently can make one
// command several.
func (c *classifier) words(words, env []string) []Command {
	g := Grammar
	words, assigned := unwrap(words)
	env = append(env, assigned...)
	if len(words) == 0 {
		return []Command{{Kind: Export, Env: env}}
	}
	if words[0] == "cd" {
		return []Command{{Kind: Cd, Words: words}}
	}
	if _, ok := matchPrefix(words, g.FanOutCommands); ok {
		return []Command{{Kind: FanOut, Words: words, Env: env}}
	}
	if slices.Contains(g.ScriptRunners, words[0]) {
		var refs []TaskRef
		for _, w := range words[1:] {
			if !strings.HasPrefix(w, "-") {
				refs = append(refs, TaskRef{Provider: "package-scripts", Name: w})
			}
		}
		return []Command{{Kind: Ref, Words: words, Env: env, Refs: refs}}
	}
	if words[0] == "concurrently" {
		return c.concurrently(words[1:], env)
	}
	// Tool runners first: pnpm exec eslint isn't a reference to a script
	// called exec, and bundle exec rake lint is a reference once unwrapped.
	if prefix, ok := matchPrefix(words, g.ToolRunners); ok && len(words) > prefix {
		return c.words(words[prefix:], env)
	}
	if cmd, ok := c.reference(words, env); ok {
		return []Command{cmd}
	}
	return []Command{{Kind: Other, Words: words, Env: env}}
}

// xargsValueFlags are the xargs options whose value is the next word when
// it isn't attached: GNU's and, for -J, -R, and -S, macOS's. GNU's --replace,
// --max-lines, and --eof take one only after =.
var xargsValueFlags = []string{"--max-args", "--max-procs", "--max-chars", "--delimiter", "--arg-file", "--process-slot-var"}

// XargsValueLetters are the short xargs options that take a value.
const XargsValueLetters = "nPILdsaEJRS"

// xargsTakesNext is whether xargs option opt takes the next word: a long
// one by name or a prefix of it, as GNU reads it, a short cluster whose first value-taking letter ends it.
func xargsTakesNext(opt string) bool {
	if strings.HasPrefix(opt, "--") {
		return len(opt) > 2 && slices.ContainsFunc(xargsValueFlags, func(flag string) bool { return strings.HasPrefix(flag, opt) })
	}
	i := strings.IndexAny(opt, XargsValueLetters)
	return i > 0 && i == len(opt)-1
}

// fdExec is fd's option to run a command, alone or ending a cluster of
// options that take no value (-Hx).
var fdExec = regexp.MustCompile(`^(--exec|--exec-batch|-[HIsigaLpFlqu01]*[xX])$`)

// Span is the words [From, To) of a command line.
type Span struct{ From, To int }

// ExecSpans is where each command that words, a find, an fd, or an xargs,
// runs on the files it's given sits in words, find's and fd's {} included;
// nil when words is none of them.
func ExecSpans(words []string) []Span {
	switch words[0] {
	case "find":
		return execSpans(words, func(w string) bool { return slices.Contains([]string{"-exec", "-execdir", "-ok", "-okdir"}, w) }, true)
	case "fd", "fdfind":
		return execSpans(words, fdExec.MatchString, false)
	case "xargs":
		i := 1
		for i < len(words) && strings.HasPrefix(words[i], "-") {
			i++
			if xargsTakesNext(words[i-1]) {
				i++
			}
		}
		if i < len(words) {
			return []Span{{i, len(words)}}
		}
	}
	return nil
}

// execSpans is each run of words from past one that starts a command to
// the next ; or, with plus, the + after a {}, or to the last word.
func execSpans(words []string, starts func(string) bool, plus bool) []Span {
	var spans []Span
	for i := 1; i < len(words); i++ {
		if !starts(words[i]) {
			continue
		}
		from := i + 1
		for i = from; i < len(words); i++ {
			if w := words[i]; w == ";" || w == `\;` || plus && w == "+" && words[i-1] == "{}" {
				break
			}
		}
		if from < i {
			spans = append(spans, Span{from, i})
		}
	}
	return spans
}

// execTarget is the first command find -exec/-execdir or xargs runs on the
// files they pick, without find's {}; nil when words is neither.
func execTarget(words []string) []string {
	spans := ExecSpans(words)
	if len(spans) == 0 || words[0] != "find" && words[0] != "xargs" {
		return nil
	}
	inner := slices.Clone(words[spans[0].From:spans[0].To])
	if words[0] == "find" {
		inner = slices.DeleteFunc(inner, func(w string) bool { return w == "{}" })
	}
	return inner
}

// concurrently's arguments are quoted commands, each classified on its own.
func (c *classifier) concurrently(args, env []string) []Command {
	valued := []string{"-n", "--names", "-c", "--prefix-colors", "-p", "--prefix", "-s", "--success"}
	var out []Command
	for i := 0; i < len(args); i++ {
		switch {
		case slices.Contains(valued, args[i]):
			i++
		case strings.HasPrefix(args[i], "-"):
		default:
			r := Body(args[i], c.lookup)
			if r.Opaque != "" {
				c.opaque = r.Opaque
				return nil
			}
			out = append(out, r.Commands...)
		}
	}
	if len(env) > 0 {
		for i := range out {
			out[i].Env = append(slices.Clone(env), out[i].Env...)
		}
	}
	return out
}

// unwrap drops the wrappers words starts with, each with the K=V words
// after it, which it returns as env.
func unwrap(words []string) (rest, env []string) {
	for {
		prefix, ok := matchPrefix(words, Grammar.Wrappers)
		if !ok {
			return words, env
		}
		words = words[prefix:]
		for len(words) > 0 && strings.Contains(words[0], "=") && !strings.HasPrefix(words[0], "-") {
			env = append(env, words[0])
			words = words[1:]
		}
	}
}

// parse is body as a bash file.
func parse(body string) (*syntax.File, error) {
	return syntax.NewParser(syntax.Variant(syntax.LangBash)).Parse(strings.NewReader(body), "")
}

// matchPrefix is the length of the first of prefixes (each one or more
// space-separated words) that words start with.
func matchPrefix(words, prefixes []string) (int, bool) {
	for _, p := range prefixes {
		if f := strings.Fields(p); HasPrefix(words, f) {
			return len(f), true
		}
	}
	return 0, false
}

func isNumber(w string) bool {
	return w != "" && strings.Trim(w, "0123456789") == ""
}

// HasPrefix is whether words starts with prefix, a non-empty one.
func HasPrefix(words, prefix []string) bool {
	return len(prefix) > 0 && len(words) >= len(prefix) && slices.Equal(words[:len(prefix)], prefix)
}

// literal is w's value when it has no expansions at all.
func literal(w *syntax.Word) (string, bool) {
	var b strings.Builder
	for _, part := range w.Parts {
		switch p := part.(type) {
		case *syntax.Lit:
			b.WriteString(p.Value)
		case *syntax.SglQuoted:
			b.WriteString(p.Value)
		case *syntax.DblQuoted:
			for _, q := range p.Parts {
				lit, ok := q.(*syntax.Lit)
				if !ok {
					return "", false
				}
				b.WriteString(lit.Value)
			}
		default:
			return "", false
		}
	}
	return b.String(), true
}

func hasCmdSubst(w *syntax.Word) bool {
	found := false
	syntax.Walk(w, func(n syntax.Node) bool {
		if _, ok := n.(*syntax.CmdSubst); ok {
			found = true
		}
		return !found
	})
	return found
}
