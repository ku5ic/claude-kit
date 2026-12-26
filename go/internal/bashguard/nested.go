package bashguard

import (
	"regexp"
	"slices"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

// walkLimits is how much one command's walk may still read, so no command
// outlasts the hook: runs is commands that a find, xargs, or fd runs, once for
// each folder one may run in, and files those on disk a find looks through.
// Past either, the walk is full.
type walkLimits struct{ runs, files int }

// maxFrom is how many folders one run of a command is read in at once, well
// under maxPlaces, so a cd in it has room.
const maxFrom = 64

// runs adds what r, a command that a find, xargs, or fd called name runs in
// one of ds with env, writes. args is every word after that name.
func (w *writeWalk) runs(name string, args []Word, r execRun, ds []dirs, env []envChange) {
	commands, places := [][]Word{r.words}, [][]dirs{ds}
	if name == "find" {
		s := w.searchOf(args, r)
		if s.inDir {
			places = slices.AppendSeq(places, slices.Chunk(w.searched(s, ds), maxFrom))
		}
		for _, file := range s.files() {
			commands = append(commands, filled(r.words, file))
		}
	}
	for _, words := range commands {
		for _, bound := range w.bound(words) {
			for _, from := range places {
				if w.limits.runs -= len(from); w.limits.runs < 0 {
					w.full = true
					return
				}
				w.run(bound, from, env)
			}
		}
	}
}

// run adds what words, a command the call at hand runs in one of ds with
// env, writes.
func (w *writeWalk) run(words []Word, ds []dirs, env []envChange) {
	cmd, p, ok := reparse(words, w.shell)
	if !ok {
		return
	}
	st := &state{dirs: w.st.dirs}
	st.inherit(&w.st.shellVars, cmd, p.segs, env)
	child := &writeWalk{places: places{ds: slices.Clone(ds)}, st: st, seen: w.seen, shell: w.shell, nested: true, limits: w.limits}
	child.walk()
	w.full = w.full || child.full || p.unparsed
	w.out = append(w.out, child.out...)
}

// fileWord is path as a word. One with an expansion stays bare, for the parse
// that reads it to expand.
func fileWord(path string) Word {
	if strings.ContainsAny(path, "$`") {
		return Word{Value: path, Raw: path}
	}
	return quotedWord(path)
}

// quotedWord is text as one literal word.
func quotedWord(text string) Word {
	raw, err := syntax.Quote(text, syntax.LangBash)
	if err != nil {
		return Word{Value: text, Raw: text}
	}
	return Word{Value: text, Raw: raw, literal: true}
}

// filled is words with each {} read as file.
func filled(words []Word, file Word) []Word {
	out := slices.Clone(words)
	script := scriptAt(words)
	for i, word := range out {
		if !strings.Contains(word.Value, "{}") {
			continue
		}
		text := strings.ReplaceAll(word.Value, "{}", file.Value)
		if i == script {
			out[i] = quotedWord(text) // the shell that runs it expands its $
		} else {
			out[i] = fileWord(text)
		}
	}
	return out
}

// scriptAt is the index in words of the literal string a sh -c in it runs, or
// -1.
func scriptAt(words []Word) int {
	i := lead(words)
	if i >= len(words) || !shells[commandName(words[i].Value)] {
		return -1
	}
	at := cString(values(words[i+1:]))
	if at < 0 || !words[i+1+at].literal {
		return -1
	}
	return i + 1 + at
}

// scriptUnsafe is a variable's reference, or a character that would end or
// split a value standing in a script for a parameter. No protected path needs
// one of those.
var scriptUnsafe = regexp.MustCompile(nameRef + "|[^A-Za-z0-9_./~{}@%+,:= *?-]")

// scriptValue is value as it can stand in a script for a parameter: the shell
// that runs the script reads a variable left in it as the one before did.
func scriptValue(value string) string {
	return scriptUnsafe.ReplaceAllStringFunc(value, func(found string) string {
		if m := pinRefs.FindStringSubmatch(found); m != nil {
			return "${" + m[1] + m[2] + "}"
		}
		return "_"
	})
}

// positional is whether p reads a script's own arguments: $1, $@, ${!#}, or
// zsh's $argv.
func positional(p *syntax.ParamExp, lang syntax.LangVariant) bool {
	switch name := p.Param.Value; name {
	case "@", "*":
		return true
	case "#":
		return p.Excl
	case "argv":
		return lang == syntax.LangZsh
	default:
		return name[0] >= '0' && name[0] <= '9'
	}
}

// parameters is where script reads a positional parameter, such as $1, $@, or
// ${1:-x}, as offsets, and each text an operator in one puts in its place. ok is
// false when shell's parser can't read script.
func parameters(script, shell string) (spans [][2]int, texts []string, ok bool) {
	lang := shellLang(shell)
	file, err := syntax.NewParser(syntax.Variant(lang)).Parse(strings.NewReader(script), "")
	if err != nil {
		return nil, nil, false
	}
	inside := func(node syntax.Node) bool {
		syntax.Walk(node, func(n syntax.Node) bool {
			if p, ok := n.(*syntax.ParamExp); ok && p.Exp != nil && p.Exp.Word != nil && p.Exp.Op <= syntax.AssignUnsetOrNull {
				texts = append(texts, wordOf(script, p.Exp.Word).Value)
			}
			return true
		})
		return false
	}
	syntax.Walk(file, func(n syntax.Node) bool {
		p, ok := n.(*syntax.ParamExp)
		if !ok || p.Param == nil || !positional(p, lang) {
			return true
		}
		spans = append(spans, [2]int{int(p.Pos().Offset()), int(p.End().Offset())})
		return inside(p)
	})
	return spans, texts, true
}

// bound is words, and when they are a sh -c string, that string with its
// parameters read as each word after it in turn, and as each text of their
// own: a shift or a loop can put any of them in any place.
func (w *writeWalk) bound(words []Word) [][]Word {
	out := [][]Word{words}
	at := scriptAt(words)
	if at < 0 {
		return out
	}
	script := words[at].Value
	spans, held, ok := parameters(script, words[lead(words)].Value)
	w.full = w.full || !ok
	if len(spans) == 0 {
		return out
	}
	for _, arg := range words[at+1:] {
		held = append(held, w.texts(arg)...)
	}
	for _, value := range unique(held) {
		if value == "" {
			continue
		}
		var read strings.Builder
		end := 0
		for _, span := range spans {
			read.WriteString(script[end:span[0]] + scriptValue(value))
			end = span[1]
		}
		out = append(out, append(slices.Clone(words[:at]), quotedWord(read.String()+script[end:])))
	}
	return out
}
