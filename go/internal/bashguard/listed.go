package bashguard

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/guard"
)

// gitFiles are the files of a repo that git runs or reads its commands from.
var gitFiles = []string{".git/config", ".git/hooks/pre-commit"}

// listed is each protected file under a folder s starts in, as its command gets
// it, that a test of s names, less what its tests leave out. A credential
// or a startup file needs no such test, unless the find starts at the home folder. It also
// has each credential among files.
func (w *writeWalk) listed(s search) []Word {
	var out []Word
	seen := map[string]bool{}
	add := func(file string) {
		if !seen[file] {
			seen[file] = true
			out = append(out, fileWord(file))
		}
	}
	for _, word := range w.files(s) {
		if strings.ContainsAny(word.Value, "*?[") || slices.ContainsFunc(w.st.everywhere(word.Value), w.st.credential) {
			add(word.Value)
		}
	}
	for _, root := range s.roots {
		for _, d := range w.ds {
			for _, rest := range w.listedUnder(s, root, d.cwd) {
				add(strings.TrimSuffix(root, "/") + "/" + rest)
			}
		}
	}
	return out
}

// listedUnder is listed's protected files under root, a folder s starts in from
// cwd, each as its path from there.
func (w *writeWalk) listedUnder(s search, root, cwd string) []string {
	folder := fsx.Abs(cwd, root)
	atHome := fsx.PhysicalPath(filepath.Clean(folder)) == fsx.PhysicalPath(w.st.home)
	files, whole := guard.Listed(w.st.cfg, w.st.home, folder)
	w.full = w.full || !whole
	if _, err := os.Lstat(folder + "/.git"); err == nil {
		files = slices.Concat(files, gitFiles)
	}
	return slices.DeleteFunc(files, func(rest string) bool {
		if s.depth >= 0 && strings.Count(rest, "/") >= s.depth || s.staysOut(root, rest) {
			return true
		}
		at := folder + "/" + rest
		direct := !atHome && (w.st.credential(at) || guard.IsRCFile(w.st.cfg, w.st.home, at))
		return !w.names(s, strings.TrimSuffix(root, "/")+"/"+rest, direct)
	})
}

// staysOut is whether s prunes a folder between root and rest, a file below it.
func (s search) staysOut(root, rest string) bool {
	for i := range len(rest) {
		if rest[i] == '/' {
			if _, pruned := s.reaches(strings.TrimSuffix(root, "/")+"/"+rest[:i], onDisk); pruned {
				return true
			}
		}
	}
	return false
}

// names is whether s may run its command on file, a path as find names it, and a
// test of s picks it out, or direct says it needs none.
func (w *writeWalk) names(s search, file string, direct bool) bool {
	if w.limits.tests -= 2 * len(s.tests); w.limits.tests < 0 {
		w.full = true
		return false
	}
	if reached, _ := s.reaches(file, onDisk); reached == no {
		return false
	}
	return direct || slices.ContainsFunc(s.tests, func(t findTest) bool {
		if len(t.regexes) > 0 {
			return slices.ContainsFunc(t.regexes, func(pattern string) bool { return matchesRegex(pattern, file) })
		}
		return len(t.globs) > 0 && (&visit{file: file}).test(t) != no
	})
}

// swapEscapes makes a basic regular expression, in which \( groups and ( is
// text, an extended one, or the other way round.
var swapEscapes = strings.NewReplacer(`\\`, `\\`, `\(`, "(", `\)`, ")", `\|`, "|", `\{`, "{", `\}`, "}", `\+`, "+", `\?`, "?",
	"(", `\(`, ")", `\)`, "|", `\|`, "{", `\{`, "}", `\}`)

// gnuAnchors are the anchors only GNU's find reads, as Go writes them.
var gnuAnchors = strings.NewReplacer(`\\`, `\\`, "\\`", `\A`, `\'`, `\z`, `\<`, `\b`, `\>`, `\b`)

// matchesRegex is whether pattern, as a find with or without -E reads it,
// matches file, or is one the guard can't read.
func matchesRegex(pattern, file string) bool {
	pattern = gnuAnchors.Replace(pattern)
	for _, form := range []string{pattern, swapEscapes.Replace(pattern)} {
		if re, err := regexp.Compile(`(?is)\A(?:` + form + `)\z`); err != nil || re.MatchString(file) {
			return true
		}
	}
	return false
}
