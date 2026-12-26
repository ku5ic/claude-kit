package bashguard

import (
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/bashglob"
)

// test is whether v's file passes t.
func (v *visit) test(t findTest) truth {
	switch {
	case v.as == anyDepth && !t.base:
		return maybe
	case v.as == onDisk && t.level > 0:
		return v.atLevel(t.level)
	case v.as == onDisk && len(t.regexes) > 0:
		return t.matchesRegexes(v.file)
	}
	return v.matchesGlobs(t)
}

// matchesGlobs is whether t's globs match v's file, maybe when they differ.
func (v *visit) matchesGlobs(t findTest) truth {
	file := v.file
	if t.base {
		file = path.Base(file)
	}
	if t.fold {
		file = strings.ToLower(file)
	}
	hits := 0
	for _, glob := range t.globs {
		// A pattern's * may stand for more than a ?, [, or \* here lets through.
		if strings.ContainsAny(glob, "$`") || v.as != onDisk && strings.ContainsAny(glob, `?[\`) {
			return maybe
		}
		if bashglob.Match(glob, file) {
			hits++
		}
	}
	switch {
	case t.loose || len(t.globs) == 0:
		return maybe
	case hits == len(t.globs):
		return yes
	case hits == 0 && v.as == onDisk:
		return no
	}
	return maybe
}

// atLevel is whether v's file is n levels below the folder the find starts in,
// maybe when that depends on which of them led to it.
func (v *visit) atLevel(n int) truth {
	hits, holding := 0, 0
	for _, root := range v.roots {
		if rest, ok := strings.CutPrefix(v.file, strings.TrimSuffix(root, "/")+"/"); ok {
			holding++
			hits += boolInt(strings.Count(rest, "/")+1 == n)
		}
	}
	return agreed(hits, holding)
}

// agreed is what n readings of a test come to when hits of them hold.
func agreed(hits, n int) truth {
	switch {
	case n == 0 || hits > 0 && hits < n:
		return maybe
	case hits == n:
		return yes
	}
	return no
}

// regexGlob reads a -regex pattern's common forms as the glob they mean. What
// that glob matches, the pattern surely does only when it is an exactRegex.
var regexGlob = strings.NewReplacer(".*", "*", ".+", "*", "[^/]*", "*", "[^/]+", "*", `\`, "")

var exactRegex = regexp.MustCompile(`^(?:\.\*|\\\.|[^][*+?(){}|^$\\])*$`)

// regexShape reads an exactRegex as the glob that matches just what it does.
var regexShape = strings.NewReplacer(".*", "*", `\.`, ".", ".", "?")

// plainRegex is a pattern that every find reads as one of regexForms: text, a
// ".", a "*" after either or a group, and \( \| \).
var plainRegex = regexp.MustCompile("^(?:(?:[^][*+?(){}|^$`\\\\]|\\\\[.)])\\*?|\\\\[(|])*$")

// swapEscapes makes a basic regular expression, in which \( groups and ( is
// text, an extended one, or the other way round.
var swapEscapes = strings.NewReplacer(`\\`, `\\`, `\(`, "(", `\)`, ")", `\|`, "|", `\{`, "{", `\}`, "}", `\+`, "+", `\?`, "?",
	"(", `\(`, ")", `\)`, "|", `\|`, "{", `\{`, "}", `\}`)

// barAsText is a basic pattern as macOS's find reads it, where \| is text.
var barAsText = strings.NewReplacer(`\\`, `\\`, `\|`, `\x7c`)

// gnuAnchors are the anchors only GNU's find reads, as Go writes them.
var gnuAnchors = strings.NewReplacer(`\\`, `\\`, "\\`", `\A`, `\'`, `\z`, `\<`, `\b`, `\>`, `\b`)

// findRegex is a -regex pattern: as written, and when it's a plainRegex, each
// way a find may read it.
type findRegex struct {
	text  string
	plain []*regexp.Regexp
}

func readRegex(text string, fold bool) findRegex {
	r := findRegex{text: text}
	if plainRegex.MatchString(text) {
		flags := "s"
		if fold {
			flags = "is"
		}
		r.plain = regexForms(text, flags)
	}
	return r
}

// regexForms is pattern as a find with -E, GNU's, and macOS's without it read
// it, or nil when one of them is no pattern to Go.
func regexForms(pattern, flags string) []*regexp.Regexp {
	pattern = gnuAnchors.Replace(pattern)
	var out []*regexp.Regexp
	for _, form := range unique([]string{pattern, swapEscapes.Replace(pattern), swapEscapes.Replace(barAsText.Replace(pattern))}) {
		re, err := regexp.Compile(`(?` + flags + `)\A(?:` + form + `)\z`)
		if err != nil {
			return nil
		}
		out = append(out, re)
	}
	return out
}

// mayMatch is whether some find may match r with file, in any letter case.
func (r findRegex) mayMatch(file string) bool {
	forms := regexForms(r.text, "is")
	return forms == nil || slices.ContainsFunc(forms, func(re *regexp.Regexp) bool { return re.MatchString(file) })
}

// matchesRegexes is whether t's -regex matches file, maybe when finds differ on
// it or the guard can't read it.
func (t findTest) matchesRegexes(file string) truth {
	hits, n := 0, 0
	for _, r := range t.regexes {
		if r.plain == nil {
			return maybe
		}
		n += len(r.plain)
		for _, re := range r.plain {
			hits += boolInt(re.MatchString(file))
		}
	}
	return agreed(hits, n)
}

// shapes is each glob that matches just what t does, unless t is loose.
func (t findTest) shapes() []string {
	if len(t.regexes) == 0 {
		return t.globs
	}
	var out []string
	for _, r := range t.regexes {
		shape := regexShape.Replace(r.text)
		if t.fold {
			shape = strings.ToLower(shape)
		}
		out = append(out, shape)
	}
	return out
}
