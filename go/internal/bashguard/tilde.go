package bashguard

import (
	"os/user"
	"regexp"
	"slices"
	"strings"
	"sync"

	"mvdan.cc/sh/v3/syntax"
)

// tildeName is the ~ that opens an unquoted word, or the value of a NAME=value
// one, and what follows it up to a / or, as in PATH=~:x, a colon.
var tildeName = regexp.MustCompile(`^(?:` + varName + `=)?~([^/:]*)`)

// namedFolder is a name after a ~ that some shell reads: a user's, + and - for
// the folders $PWD and $OLDPWD name, a number on the directory stack, zsh's
// ~[name], and a list or a variable holding any of them.
var namedFolder = regexp.MustCompile(`^[A-Za-z0-9_.+\[{$-]`)

// listedHome is a {a,b} list with an item that opens with a ~, which the shell
// expands only once the list is.
var listedHome = regexp.MustCompile(`\{(?:.*,)?~`)

// unquoted is w's text with a $ for each expansion, and a space for each part a
// quote holds.
func unquoted(w *syntax.Word) string {
	var b strings.Builder
	for _, part := range w.Parts {
		switch part := part.(type) {
		case *syntax.Lit:
			b.WriteString(part.Value)
		case *syntax.SglQuoted, *syntax.DblQuoted:
			b.WriteByte(' ')
		default:
			b.WriteByte('$')
		}
	}
	return b.String()
}

// username is the session's user, "" when the system can't tell.
var username = sync.OnceValue(func() string {
	who, err := user.Current()
	if err != nil {
		return ""
	}
	return who.Username
})

// tilde is what the ~ in w names: own is the session user's home by its name,
// ~name, and other is a folder the guard can't read.
func tilde(w *syntax.Word) (own, other bool) {
	text := unquoted(w)
	if listedHome.MatchString(text) {
		return false, true
	}
	m := tildeName.FindStringSubmatch(text)
	if m == nil {
		return false, false
	}
	own = m[1] != "" && m[1] == username()
	return own, !own && namedFolder.MatchString(m[1])
}

// tildes notes what the ~ of each word in f names. A heredoc's body is text.
func (c *collector) tildes(f *syntax.File) {
	var bodies []*syntax.Word
	syntax.Walk(f, func(n syntax.Node) bool {
		switch n := n.(type) {
		case *syntax.Redirect:
			bodies = append(bodies, n.Hdoc)
		case *syntax.Word:
			if own, other := tilde(n); !slices.Contains(bodies, n) {
				c.ownHome, c.otherHome = c.ownHome || own, c.otherHome || other
			}
		}
		return true
	})
}
