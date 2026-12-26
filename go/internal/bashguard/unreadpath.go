package bashguard

import (
	"cmp"
	"regexp"
	"slices"
	"strings"

	"mvdan.cc/sh/v3/syntax"

	"github.com/ku5ic/claude-kit/go/internal/bashglob"
	"github.com/ku5ic/claude-kit/go/internal/guard"
)

// gitWrites are the files of a repo that git runs, or reads what it runs from. A
// hook's own name gives it away with no folder before it.
var gitWrites = slices.Concat(gitFiles, []string{".git/HEAD", ".git/config.worktree", ".git/hooks/"}, inDir(".git/hooks", []string{
	"applypatch-msg", "commit-msg", "post-applypatch", "post-checkout", "post-commit", "post-merge", "post-rewrite", "pre-applypatch",
	"pre-merge-commit", "pre-push", "pre-rebase", "prepare-commit-msg", "reference-transaction"}))

// askUnreadWrite asks when call writes in a folder the guard can't read, and the
// file's name is a protected one's in some folder, or unread as well. What a -c
// string that another command runs writes, askUnreadScript asks about.
func (st *state) askUnreadWrite(call Call) {
	if st.script {
		return
	}
	w := &writeWalk{places: places{ds: st.may.ds}, st: st, each: st.askUnreadPath}
	w.call(call)
}

// askUnreadPath is askUnreadWrite for word, a path that a command writes in d,
// as at reads it.
func (st *state) askUnreadPath(at *state, d dirs, word Word) {
	if slices.ContainsFunc(at.unreadTails([]dirs{d}, word), st.mayProtect) {
		st.ask("this writes "+strings.ReplaceAll(word.Value, foundPath, "{}")+" in a folder guard-bash can't read, where it may be a startup file, a lockfile, or a file in .git; confirm it", "computed-command")
	}
}

// foundPath stands for a path that a find, fd, or xargs gives the command it
// runs. Nothing sets that variable, so it's unread.
const foundPath = "${KIT_GUARD_FOUND}"

// askUnreadScript is askUnreadWrite for each command in the -c string that r, a
// command c runs, has a shell run, with the words after it as its parameters.
// partial is whether c adds words to them.
func (c *command) askUnreadScript(r execRun, partial bool) {
	at := scriptAt(r.words)
	script, shell := r.words[at].Value, r.words[lead(r.words)].Value
	w := c.walkFrom(c.st.may.ds)
	w.each = c.st.askUnreadPath
	n := c.st.argsRead(script, shell)
	for _, found := range w.foundIn(c, r) {
		args := c.scriptArgs(r.words[at+1:], found, partial, n)
		given := scriptWith(script, shell, c.marksOf(), found)
		texts, _, sure := c.st.withArgs(given, shell, args[min(1, len(args)):])
		if !sure || n > maxArgReadings {
			texts = append(texts, given)
		}
		for _, text := range texts {
			w.run(append(slices.Clone(r.words[:at]), quotedWord(text)), w.ds, c.env)
		}
	}
	c.st.may.full = c.st.may.full || w.full
}

// foundIn is what a path that c, up to its command r, finds may read as: for a
// find that only takes files by name, each name it takes, in an unread folder.
func (w *writeWalk) foundIn(c *command, r execRun) []string {
	unknown := []string{foundPath}
	if c.name != "find" {
		return unknown
	}
	s := w.searchOf(c.args, r)
	var names []string
	for i, t := range s.tests {
		if t.base {
			names = append(names, t.globs...)
		} else if t.op == "" {
			s.tests[i] = findTest{}
		}
	}
	// A file by a name no test takes tells whether one gets past them all.
	if reached, _ := s.reaches(probe, onDisk); reached != no {
		return unknown
	}
	for i, name := range names {
		names[i] = foundPath + "/" + name
	}
	return unique(names)
}

// argsRead is how many arguments script, as shell reads it, tells apart.
func (st *state) argsRead(script, shell string) int {
	lang := shellLang(shell)
	file, err := parseIn(lang, script)
	if err != nil {
		return 0
	}
	b := &binder{st: st, body: script, lang: lang, lost: -1}
	b.readChanges(topStmts(file.Stmts))
	return b.counts(file)
}

// marksRead is text with found in place of each of marks.
func marksRead(text string, marks []string, found string) string {
	for _, mark := range marks {
		text = strings.ReplaceAll(text, mark, found)
	}
	return text
}

// scriptWith is marksRead for script, a -c string that shell runs. In single
// quotes, found goes in double ones, so the variable in it is still read as one.
func scriptWith(script, shell string, marks []string, found string) string {
	file, err := parseIn(shellLang(shell), script)
	if err != nil {
		return marksRead(script, marks, found)
	}
	b := &binder{body: script}
	syntax.Walk(file, func(n syntax.Node) bool {
		if quoted, ok := n.(*syntax.SglQuoted); ok {
			b.edits = append(b.edits, parameter{from: int(quoted.Pos().Offset()), to: int(quoted.End().Offset()),
				before: marksRead(b.source(quoted), marks, `'"`+found+`"'`)})
		}
		return true
	})
	return marksRead(b.edited("", 0, len(script)), marks, found)
}

// scriptArgs is what a -c string gets as $0 and on from given, the words after
// it, with found in place of each mark of c's. Where c may add more, there are
// enough to give the string the n arguments it tells apart.
func (c *command) scriptArgs(given []Word, found string, partial bool, n int) []Word {
	marks := c.marksOf()
	inQuotes := func(value string) Word {
		return Word{Value: value, Raw: `"` + strings.ReplaceAll(quotable.Replace(value), quotable.Replace(foundPath), foundPath) + `"`}
	}
	args := make([]Word, 0, len(given)+1)
	for _, word := range given {
		value := marksRead(word.Value, marks, found)
		switch {
		case value == word.Value:
		case expands(word.Value):
			word = inQuotes(foundPath)
		default:
			word = inQuotes(value)
		}
		args = append(args, word)
	}
	if c.name == "find" { // a {} + is every file at once
		partial = len(given) > 0 && given[len(given)-1].Value == "{}"
	}
	if partial {
		args = append(args, slices.Repeat([]Word{inQuotes(found)}, max(1, min(n, maxArgReadings)+1-len(args)))...)
	}
	return args
}

// mayProtect is whether some folder makes the file that tail ends in a startup
// file, a lockfile, or a file in .git.
func (st *state) mayProtect(tail []string) bool {
	last := len(tail) - 1
	source := append(slices.Clone(tail[:last]), strings.TrimSuffix(tail[last], ".zwc"))
	return slices.ContainsFunc(st.cfg.RCFiles, func(rc string) bool { _, ok := entryFile(guard.ExpandHome(st.home, rc), source); return ok }) ||
		slices.ContainsFunc(gitWrites, func(file string) bool { _, ok := entryFile(file, tail); return ok }) ||
		guard.IsGuardedLockfile(st.cfg, tail[last]) ||
		slices.ContainsFunc(st.cfg.LockfileGlobs, func(glob string) bool { return mayBeNamed(tail[last], strings.ReplaceAll(glob, "*", probe)) })
}

// askUnreadRead asks when path, a file a command reads, is in a folder the guard
// can't read, and its name is a credential's in some folder.
func (st *state) askUnreadRead(path string) {
	named := func(tail []string) bool {
		return !strings.ContainsAny(tail[len(tail)-1], unreadPart+"*?[") && slices.ContainsFunc(st.cfg.SensitivePaths, func(entry string) bool {
			file, ok := entryFile(guard.ExpandHome(st.home, entry), tail)
			return ok && strings.HasPrefix(entry, "~/") && st.credential(file)
		})
	}
	if slices.ContainsFunc(st.unreadTails(st.may.ds, Word{Value: path}), named) {
		st.ask("this reads "+path+" in a folder guard-bash can't read, where it may be a credential file; confirm it", "computed-command")
	}
}

const (
	// unreadPart stands in a path for text the guard can't read, and knownPart
	// for a folder it knows by what names it, such as $HOME or $(mktemp -d).
	unreadPart = tooLong
	knownPart  = "/kit-guard-known"
)

// openRef is a ${ } with an operator, or a parameter of the shell. A variable's
// own value, ${NAME}, matches it too.
var openRef = regexp.MustCompile(`\$(?:\{(?:[^{}]|\$\{` + varName + `\})*\}|[0-9@*])`)

// expands is whether text, a path, has a part the shell expands.
func expands(text string) bool { return strings.ContainsAny(text, "$`") }

// partsMarked is text, a path, with unreadPart for each expansion the guard can't
// read, and part's answer for each variable.
func (st *state) partsMarked(text string, part func(name string) string) string {
	text = eachSubstitution(text, func(call string) string {
		switch words := plainCall(call); {
		case !st.knownOutput(call):
			return unreadPart
		case arithmetic.MatchString(call):
			return "0"
		case len(words) > 0 && words[0] == "pwd":
			return "."
		}
		return knownPart
	})
	if st.defers {
		text = paramRef.ReplaceAllString(text, "_")
	}
	text = valueRef.ReplaceAllStringFunc(numberRef.ReplaceAllString(text, "0"), func(ref string) string {
		m := valueRef.FindStringSubmatch(ref)
		return part(m[1] + m[2])
	})
	for before := ""; before != text; {
		before = text
		text = openRef.ReplaceAllStringFunc(text, func(ref string) string {
			if varRef.MatchString(ref) {
				return ref
			}
			return unreadPart
		})
	}
	if otherRef.MatchString(pinRefs.ReplaceAllString(text, " ")) {
		return unreadPart
	}
	return text
}

// markedPaths is each path w may name here, as partsMarked reads it.
func (st *state) markedPaths(w Word) []string {
	if w.literal || !expands(w.Value) {
		return []string{w.Value}
	}
	seg := st.segs[st.at]
	text := st.partsMarked(w.Value, func(name string) string {
		_, set := st.holding(name, seg)
		switch {
		case st.filled(name, st.at, map[string]bool{}):
			return unreadPart
		case knownName(name) && !set && len(st.later(seg, name)) == 0:
			return unsetPart(name)
		}
		return "${" + name + "}"
	})
	readings := st.wordReadings(st.at, Word{Value: text, Raw: cmp.Or(w.Raw, text)})
	for i, reading := range readings {
		readings[i] = st.partsMarked(reading, unsetPart)
	}
	return unique(readings)
}

// unsetPart is what a path has in place of variable name, which the command had
// given no value.
func unsetPart(name string) string {
	switch name {
	case "HOME":
		return knownPart
	case "PWD":
		return "."
	}
	return unreadPart
}

// unreadTails is what's left of each path w may name from one of ds past the
// last folder in it that the guard can't read, in parts. A path with no such
// folder has none.
func (st *state) unreadTails(ds []dirs, w Word) [][]string {
	if !expands(w.Value) {
		ds = slices.DeleteFunc(slices.Clone(ds), func(d dirs) bool { return !expands(d.cwd) })
	}
	if len(ds) == 0 {
		return nil
	}
	// A function's parameters are read at each call.
	st.defers = st.inFunction()
	defer func() { st.defers = false }()
	var out [][]string
	paths := st.markedPaths(w)
	for _, d := range ds {
		cwd := st.partsMarked(d.cwd, unsetPart)
		for _, path := range paths {
			if tail := unreadTail(cwd, path); len(tail) > 0 {
				out = append(out, tail)
			}
		}
	}
	return out
}

// unreadTail is unreadTails for one path, run from cwd.
func unreadTail(cwd, path string) []string {
	path = guard.ExpandHome(knownPart, path)
	if !strings.HasPrefix(path, "/") && !strings.HasPrefix(path, unreadPart) {
		path = cwd + "/" + path
	}
	isUnread := func(part string) bool { return strings.Contains(part, unreadPart) }
	var parts []string
	for part := range strings.SplitSeq(path, "/") {
		last := len(parts) - 1
		switch {
		case part == "" || part == ".":
		case part != "..":
			parts = append(parts, part)
		case last >= 0 && !isUnread(parts[last]): // the folder above an unread one is unread too
			parts = parts[:last]
		}
	}
	for at := len(parts) - 2; at >= 0; at-- {
		if isUnread(parts[at]) {
			return parts[at+1:]
		}
	}
	if strings.HasPrefix(path, unreadPart) {
		return parts
	}
	return nil
}

// entryFile is the file that tail, one of unreadTails, names if the folder before
// it is the one that makes it entry, a protected file's path, or a file in entry,
// for one that ends in a slash. ok is false when no folder does.
func entryFile(entry string, tail []string) (file string, ok bool) {
	parts := strings.Split(strings.Trim(entry, "/"), "/")
	ends := func(tail []string) bool {
		return len(tail) <= len(parts) && slices.EqualFunc(tail, parts[len(parts)-len(tail):], mayBeNamed)
	}
	if !strings.HasSuffix(entry, "/") {
		return entry, ends(tail)
	}
	for at := 1; at < len(tail); at++ {
		if ends(tail[:at]) {
			return entry + strings.Join(tail[at:], "/"), true
		}
	}
	return "", false
}

// mayBeNamed is whether part, of a path that partsMarked reads, may be name.
func mayBeNamed(part, name string) bool {
	return bashglob.Match(guard.FoldCase(strings.ReplaceAll(part, unreadPart, "*")), guard.FoldCase(name))
}
