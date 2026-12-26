package bashguard

import (
	"cmp"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/bashglob"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
)

// maxSpecBytes and maxSpecs cap the pathspecs one git call gets, below the most
// text a system lets a program's arguments take. Each costs a pointer too.
const (
	maxSpecBytes = 256 << 10
	maxSpecs     = 32 << 10
)

// addPaths are the paths git add with args, run in dir, names, as written and
// as the pathspecs git gets, or both from its list, whose unread says why they
// can't be told. A list has none when the add doesn't sweep, or while a
// function's parameter names it, which each call of that function reads.
func (c *command) addPaths(args []string, dir string, sweeps bool) (named, specs []string, unread string) {
	list, given := pathList(args)
	switch {
	case !given:
		operands := stagedOperands(c.args[len(c.args)-len(args):])
		return values(operands), c.pathspecs(operands), ""
	case !sweeps || params.MatchString(dir+list) && c.st.inFunction():
		return nil, nil, ""
	}
	named, unread = c.listedPaths(list, dir, optionTest(args)("", "--pathspec-file-nul"))
	return named, named, unread
}

// stagedOperands are the words of args, a git add's, that name paths. The mode a
// --chmod takes from the next word isn't one.
func stagedOperands(args []Word) []Word {
	var out []Word
	for i := 0; i < len(args); i++ {
		if args[i].Value == "--" {
			return append(out, args[i+1:]...)
		}
		if name := args[i].Value; !strings.HasPrefix(name, "-") {
			out = append(out, args[i])
		} else if abbrevOf(name, "--chmod") && !strings.Contains(name, "=") {
			i++
		}
	}
	return out
}

// pathList is the file git add with args takes its pathspecs from, the last one
// named; given is false for none.
func pathList(args []string) (file string, given bool) {
	const option = "--pathspec-from-file"
	gitFlags{longValued: []string{option}}.walk(args, func(opt, value string) {
		if opt == option {
			file, given = value, true
		}
	})
	return file, given
}

// listedPaths are the pathspecs in list, a file named from dir or - for stdin,
// as a git add run in dir reads them, NUL-separated with nul; unread says why
// they can't be told.
func (c *command) listedPaths(list, dir string, nul bool) (specs []string, unread string) {
	if c.st.lost {
		return nil, "it may run in another folder"
	}
	call := c.source()
	from := hostCall{call: call, before: c.st.ahead(call), home: c.st.pinnedHome(), cwd: c.st.cwd, dir: c.st.abs(dir)}
	text := from.read("", c.st.expandPwd(list))
	switch {
	case text.unread != "":
		return nil, text.unread
	case len(text.text) > maxSpecBytes:
		return nil, "it's too long"
	}
	separator := "\n"
	if nul {
		separator = "\x00"
	}
	for line := range strings.SplitSeq(text.text, separator) {
		if len(specs) == maxSpecs {
			return nil, "it's too long"
		}
		if !nul {
			// <<- drops the tabs before a line.
			line = strings.TrimLeft(strings.TrimSuffix(line, "\r"), "\t")
			if strings.HasPrefix(line, `"`) {
				path, err := strconv.Unquote(line)
				if err != nil {
					return nil, "a path in it is badly quoted"
				}
				line = path
			}
			line, _, _ = strings.Cut(line, "\x00") // git ends a path there
		}
		if line != "" {
			specs = append(specs, line)
		}
	}
	return specs, ""
}

// source is the call of the segment being checked that c was read from.
func (c *command) source() Call {
	calls := c.st.segs[c.st.at].Calls
	end := c.args[len(c.args)-1].end
	return calls[max(0, slices.IndexFunc(calls, func(call Call) bool { return call.start < end && end <= call.end }))]
}

// ahead is the text that runs ahead of call, in the segment being checked: what
// comes before it in its source, and after it in a loop, the segments read from
// another, such as a -c string, and what's ahead of the command that runs this
// one.
func (st *state) ahead(call Call) string {
	here := st.segs[st.at]
	text := []string{here.src[:min(call.start, len(here.src))]}
	if here.loop != 0 {
		text = append(text, here.src[min(call.end, len(here.src)):])
	}
	for _, seg := range st.segs[:st.at] {
		if seg.src != here.src && len(seg.Calls) > 0 {
			text = append(text, seg.src[seg.Calls[0].start:max(seg.Calls[0].start, seg.end)])
		}
	}
	if st.outer != nil {
		text = append(text, st.outer.ahead(st.outer.segs[st.outer.at].Calls[0]))
	}
	return strings.Join(text, "\n")
}

// pathspecs are operands as git gets them. One that holds an expansion the guard
// can't read is left out.
func (c *command) pathspecs(operands []Word) []string {
	var out []string
	for _, w := range c.st.pinWords(operands) {
		spec := c.st.expand(c.st.expandPwd(w.Value))
		if strings.Contains(spec, "$") || !w.literal && strings.Contains(spec, "`") {
			continue
		}
		live := knownRefs.ReplaceAllString(quotesMasked(w.Raw), "_")
		out = append(out, c.st.globbed(spec, live, quotedSyntax(w.Raw))...)
	}
	return out
}

var (
	// knownRefs are the expansions pathspecs reads, whose text holds no wildcard.
	knownRefs = regexp.MustCompile(nameRef + "|\\$\\(pwd\\)|`pwd`")
	// posixClass opens a class in a bracket, such as [[:alpha:]], which bashglob
	// doesn't read.
	posixClass = regexp.MustCompile(`\[[:.=]`)
	// globOptions turns wildcards off, or has them match dotfiles too: shopt -s
	// dotglob, setopt GLOB_DOTS, GLOBIGNORE=x, noglob, set -f, bash -fc.
	globOptions = regexp.MustCompile(`(?i)\b(?:no_?glob|dot_?glob|glob_?dots|globignore)\b|\bunsetopt\s+glob\b|\bset\s+\+o\s+glob\b` +
		`|\b(?:set|(?:ba|z|da|k)?sh)(?:\s+(?:[-+]o\s+\w+|[-+]\w+))*\s+-[a-z]*f`)
)

const (
	wildcards = "*?["
	// listOpen opens a {a,b} list.
	listOpen = "{"
	// globOperators are the characters that open what a shell expands into names.
	globOperators = wildcards + listOpen + "(#^~"
	// maxGlobbed caps the names one word stands for.
	maxGlobbed = 4096
)

// setsGlobbing is whether this command, or one that runs it, names one of
// globOptions.
func (st *state) setsGlobbing() bool {
	return globOptions.MatchString(st.cmd) || st.outer != nil && st.outer.setsGlobbing()
}

var (
	// bracketSyntax and listSyntax are the characters that mean something in a
	// bracket and in a {a,b} list, unless they're quoted.
	bracketSyntax = regexp.MustCompile(`[\]\-!^\[]`)
	listSyntax    = regexp.MustCompile(`[,{}]|\.\.`)
	// openBracket and openList reach from an open bracket or list to a \x00 in it.
	openBracket = regexp.MustCompile(`\[[!^]?\]?[^\]]*\x00`)
	openList    = regexp.MustCompile(`\{(?:[^{}]|\{[^{}]*\})*\x00`)
)

// quotedSyntax is whether raw, a word's source, quotes a character that would
// mean something in the bracket or list it's in, as in [a"-"z].
func quotedSyntax(raw string) bool {
	holds := func(syntax, open *regexp.Regexp) bool {
		return open.MatchString(quotedPart.ReplaceAllStringFunc(raw, func(quoted string) string {
			if syntax.MatchString(quoted) {
				return "\x00"
			}
			return "_"
		}))
	}
	return holds(bracketSyntax, openBracket) || holds(listSyntax, openList)
}

// globbed is what git gets for spec, a word whose text outside its quotes is
// live, once the shell expands it. One the guard can't expand is the folder
// it's in, as is one that quotes some of its own syntax.
func (st *state) globbed(spec, live string, quoted bool) []string {
	// A : opens a pathspec's own magic, as in :^docs, and a file that's there,
	// as in C#/a.cs, is what the word names.
	_, missing := os.Lstat(st.abs(spec))
	operator := strings.Contains(live, "(") || zshOperator(live) && !strings.HasPrefix(spec, ":") && missing != nil
	if !operator && !strings.ContainsAny(live, wildcards+listOpen) {
		return []string{spec}
	}
	if partQuoted := quoted || wildcardsIn(spec) != wildcardsIn(live); !operator && !partQuoted {
		if names, ok := st.wordNames(spec); ok {
			return names
		}
	}
	opens := strings.IndexFunc(spec, func(r rune) bool { return strings.ContainsRune(globOperators, r) && strings.ContainsRune(live, r) })
	return []string{cmp.Or(spec[:strings.LastIndexByte(spec[:max(opens, 0)], '/')+1], ".")}
}

// wildcardsIn is text with only its wildcards and open lists left.
func wildcardsIn(text string) string {
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune(wildcards+listOpen, r) {
			return r
		}
		return -1
	}, text)
}

// wordNames is each name word, with no quotes, stands for: every item of its
// lists, and in place of one with a wildcard, what that matches, or the item as
// written when it matches nothing. ok is false when the guard can't tell.
func (st *state) wordNames(word string) (names []string, ok bool) {
	items, ok := bashglob.Braces(word)
	if !ok || !st.placed(word) || strings.Contains(word, "**") || posixClass.MatchString(word) ||
		strings.ContainsAny(word, wildcards) && st.setsGlobbing() {
		return nil, false
	}
	for _, item := range items {
		found := []string{item}
		if strings.ContainsAny(item, wildcards) {
			matches, ok := st.shellNames(item)
			if !ok || len(names)+len(matches) > maxGlobbed {
				return nil, false
			}
			if len(matches) > 0 {
				found = matches
			}
		}
		// The shell drops an empty item, as in {a,}.
		if item != "" {
			names = append(names, found...)
		}
	}
	return names, true
}

// shellNames is each path that glob, whose wildcards are all bashglob's,
// matches from the folder the shell is in, spelled as the shell does. Names
// compare in any case, and a wildcard leaves out dotfiles unless it opens with
// a dot. ok is false when a folder can't be read or too many match.
func (st *state) shellNames(glob string) (names []string, ok bool) {
	names = []string{""}
	for part := range strings.SplitAfterSeq(glob, "/") {
		pattern := strings.TrimSuffix(part, "/")
		var next []string
		for _, dir := range names {
			found := []string{pattern}
			if strings.ContainsAny(pattern, wildcards) {
				if found, ok = st.namesIn(dir, pattern); !ok {
					return nil, false
				}
			}
			for _, name := range found {
				path := dir + name + part[len(pattern):]
				// The trailing / makes a file that isn't a folder fail.
				if _, err := os.Lstat(st.abs(path)); err == nil {
					next = append(next, path)
				}
			}
			if len(next) > maxGlobbed {
				return nil, false
			}
		}
		names = next
	}
	return names, true
}

// namesIn is each name in dir, from the shell's folder, that pattern matches, as
// written or in any case: only as written does [!A-Z] match a small letter.
func (st *state) namesIn(dir, pattern string) (names []string, ok bool) {
	dir = fsx.Abs(st.cwd, dir)
	if !fsx.IsDir(dir) {
		return nil, true
	}
	held, ok := matching(dir, []string{"*"})
	dotted, folded := strings.HasPrefix(pattern, "."), strings.ToLower(pattern)
	for _, path := range held {
		name := filepath.Base(path)
		if (dotted || !strings.HasPrefix(name, ".")) && (bashglob.Match(pattern, name) || bashglob.Match(folded, strings.ToLower(name))) {
			names = append(names, name)
		}
	}
	// bash before 5.2 matches .. too, and what that holds takes in the rest.
	if dotted && bashglob.Match(pattern, "..") {
		names = append(names, "..")
	}
	return names, ok
}
