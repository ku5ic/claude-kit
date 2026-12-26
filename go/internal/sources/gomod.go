package sources

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
)

// GoDirectives is the first word of each directive in a go.mod or go.work,
// by directive, block form included; none when the file can't be read.
func GoDirectives(path string) map[string][]string {
	data, err := fsx.ReadRegular(path)
	out := map[string][]string{}
	if err != nil {
		return out
	}
	block := ""
	for line := range strings.SplitSeq(string(data), "\n") {
		f := goWords(line)
		switch {
		case len(f) == 0:
		case f[0] == ")":
			block = ""
		case len(f) == 2 && f[1] == "(":
			block = f[0]
		case block != "":
			out[block] = append(out[block], f[0])
		case len(f) > 1:
			out[f[0]] = append(out[f[0]], f[1])
		}
	}
	return out
}

// goWord is a word of a go.mod line. One in quotes may hold spaces and //.
var goWord = regexp.MustCompile("\"(?:\\\\.|[^\"\\\\])*\"|`[^`]*`|\\S+")

// goWords is each word of line, unquoted, up to its comment.
func goWords(line string) []string {
	var words []string
	for _, word := range goWord.FindAllString(line, -1) {
		if text, err := strconv.Unquote(word); err == nil {
			words = append(words, text)
			continue
		}
		word, _, comment := strings.Cut(word, "//")
		if word != "" {
			words = append(words, word)
		}
		if comment {
			break
		}
	}
	return words
}

var majorSuffix = regexp.MustCompile(`^v[0-9]+$`)

// GoModDeclares is true when go.mod has a tool directive whose package
// builds a binary called name: the last path element, or the one before a
// /vN major-version suffix.
func GoModDeclares(mod, name string) bool {
	return slices.ContainsFunc(GoDirectives(mod)["tool"], func(pkg string) bool {
		parts := strings.Split(pkg, "/")
		if last := len(parts) - 1; last > 0 && majorSuffix.MatchString(parts[last]) {
			parts = parts[:last]
		}
		return parts[len(parts)-1] == name
	})
}
