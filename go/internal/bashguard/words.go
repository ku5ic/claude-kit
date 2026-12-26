package bashguard

import (
	"mvdan.cc/sh/v3/expand"
	"mvdan.cc/sh/v3/syntax"
	"strings"
)

// literal is whether parts are plain text, single-quoted text with no $,
// or double-quoted plain text, with no brace or glob character outside
// quotes. An allow for a path reads only such words, since any other form
// (an expansion, $'...', {a,b}, *) isn't the text the command gets.
func literal(parts []syntax.WordPart) bool {
	for _, part := range parts {
		switch p := part.(type) {
		case *syntax.Lit:
			if strings.ContainsAny(p.Value, "{}*?[") {
				return false
			}
		case *syntax.SglQuoted:
			if p.Dollar {
				return false
			}
		case *syntax.DblQuoted:
			for _, inner := range p.Parts {
				if _, ok := inner.(*syntax.Lit); !ok {
					return false
				}
			}
		default:
			return false
		}
	}
	return true
}

// wordOf is w, parsed from src, as a Word.
func wordOf(src string, w *syntax.Word) Word {
	end := int(w.End().Offset())
	return Word{wordValue(src, w), src[w.Pos().Offset():end], end, literal(w.Parts)}
}

// wordsOf is each of words, parsed from src, as a Word.
func wordsOf(src string, words []*syntax.Word) []Word {
	out := make([]Word, 0, len(words))
	for _, w := range words {
		out = append(out, wordOf(src, w))
	}
	return out
}

// wordValue removes quotes and resolves escapes, leaving every expansion as
// its source text, but for the session user's own ~name, which is ~.
func wordValue(src string, w *syntax.Word) string {
	var b strings.Builder
	for _, part := range w.Parts {
		b.WriteString(partValue(src, part, false))
	}
	if own, _ := tilde(w); own {
		return strings.Replace(b.String(), "~"+username(), "~", 1)
	}
	return b.String()
}

func partValue(src string, part syntax.WordPart, inDouble bool) string {
	switch p := part.(type) {
	case *syntax.Lit:
		return unescape(p.Value, inDouble)
	case *syntax.SglQuoted:
		if p.Dollar {
			// $'\x72m' is rm.
			v, err := expand.Literal(nil, &syntax.Word{Parts: []syntax.WordPart{p}})
			if err != nil {
				return src[p.Pos().Offset():p.End().Offset()]
			}
			return v
		}
		return p.Value
	case *syntax.DblQuoted:
		var b strings.Builder
		for _, inner := range p.Parts {
			b.WriteString(partValue(src, inner, true))
		}
		return b.String()
	default:
		return src[part.Pos().Offset():part.End().Offset()]
	}
}

// unescape resolves backslash escapes as bash does: anything outside
// quotes, only $ ` " \ and newline inside double quotes.
func unescape(s string, inDouble bool) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' || i+1 >= len(s) {
			b.WriteByte(s[i])
			continue
		}
		next := s[i+1]
		switch {
		case next == '\n':
			i++
		case !inDouble || strings.IndexByte("$`\"\\", next) >= 0:
			b.WriteByte(next)
			i++
		default:
			b.WriteByte('\\')
		}
	}
	return b.String()
}

func baseName(s string) string { return s[strings.LastIndexByte(s, '/')+1:] }

// gnuTools are the tools the guard has rules for that Homebrew installs as
// their GNU versions, with a g in front.
var gnuTools = nameSet(strings.Fields(`awk base64 cat chmod chown cp cut dd du echo ed egrep env fgrep find grep head
	install ln ls make mkdir mktemp mv nice nl nohup patch printf readlink realpath rm rmdir sed shred sort stat stdbuf tail tar
	tee test time timeout touch truncate unlink wc xargs`)...)

// commandName is the command that word, a call's first, runs: with no path,
// no = in front, which zsh reads as the command's path, and no g in front of
// a GNU tool.
func commandName(word string) string {
	name := strings.TrimPrefix(baseName(word), "=")
	if plain, ok := strings.CutPrefix(name, "g"); ok && gnuTools[plain] {
		return plain
	}
	return name
}
