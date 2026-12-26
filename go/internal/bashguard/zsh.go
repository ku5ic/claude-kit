package bashguard

import (
	"regexp"
	"slices"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

// shellLang is the language a shell, a path or a name, parses src in: zsh
// as zsh, so its glob qualifiers and expansion flags read as written, and
// every other shell as bash.
func shellLang(shell string) syntax.LangVariant {
	if commandName(shell) == "zsh" {
		return syntax.LangZsh
	}
	return syntax.LangBash
}

// safeQualifier is a zsh glob qualifier whose every flag runs nothing: N,
// a file type (. / @), - to follow links, an o or O sort key, and [n].
// Anything else, e:cmd: and +fn among them, may run a command.
var safeQualifier = regexp.MustCompile(`^\((?:[N./@-]|[oO][nLlamcdN]|\[-?[0-9]+\])+\)$`)

// zshRunsCode is true when a word in f holds a zsh expansion that may run a
// command as it expands: a glob qualifier safeQualifier doesn't match
// (mvdan keeps each as a literal opening with "("), a ${(e)x} flag, ${~x},
// whose value may hold such a qualifier, or a substitution mvdan keeps as
// text, in a subscript that opens with "(" or a ${x:s/a/b/} modifier.
func zshRunsCode(f *syntax.File) bool {
	found := false
	subscripts := map[syntax.Node]bool{}
	subscript := func(x syntax.ArithmExpr) {
		if flags, ok := x.(*syntax.FlagsArithm); ok {
			x = flags.X
		}
		subscripts[x] = true
	}
	syntax.Walk(f, func(n syntax.Node) bool {
		switch v := n.(type) {
		case *syntax.Assign:
			subscript(v.Index)
		case *syntax.Word:
			found = found || slices.ContainsFunc(v.Parts, func(p syntax.WordPart) bool {
				lit, ok := p.(*syntax.Lit)
				switch {
				case !ok || !strings.HasPrefix(lit.Value, "("):
					return false
				case subscripts[v]:
					return substitutes(lit)
				}
				return !safeQualifier.MatchString(lit.Value)
			})
		case *syntax.ParamExp:
			subscript(v.Index)
			for _, x := range v.Subscripts {
				subscript(x)
			}
			found = found || v.Flags != nil && strings.Contains(v.Flags.Value, "e") || v.GlobSubst != syntax.OptUnset ||
				slices.ContainsFunc(v.Modifiers, substitutes)
		}
		return !found
	})
	return found
}

// substitutes is whether lit's text holds an expansion.
func substitutes(lit *syntax.Lit) bool { return strings.ContainsAny(lit.Value, "$`") }
