package bashguard

import (
	"cmp"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"mvdan.cc/sh/v3/syntax"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/guard"
	"github.com/ku5ic/claude-kit/go/internal/md"
)

var (
	// heredocOpen is a heredoc's operator, its - and its delimiter as written.
	heredocOpen = regexp.MustCompile(`<<(-?)[[:space:]]*(['"\\]?[A-Za-z_][\w'"\\-]*)`)
	// heredocExpansion is an expansion in a heredoc, where a quoted delimiter
	// tells $@ and $* from text.
	heredocExpansion = regexp.MustCompile(expansion.String() + `|\$[@*]`)
	nonProseLine     = regexp.MustCompile(`^[[:space:]]*([0-9]+[.)]|[-*+][[:space:]]|#{1,6}[[:space:]]|>|\|)`)
)

// delimQuotes are the characters that quote a heredoc's delimiter.
const delimQuotes = `'"\`

// heredocEscapes leaves no $ or backtick that a backslash escapes in an
// unquoted heredoc, and joins the lines one continues.
var heredocEscapes = strings.NewReplacer("\\\n", "", `\\`, `\`, `\$`, `\`, "\\`", `\`)

// unreadStdin is why text from stdin with no heredoc can't be read.
const unreadStdin = "stdin isn't in the command"

// mixedText is why text only partly from a heredoc can't be read.
const mixedText = "another command or file adds to the heredoc or changes it"

// builtText and builtMessage are why text or a message holding an expansion
// can't be read.
const (
	builtText    = "an expansion builds the text"
	builtMessage = "an expansion builds the message"
)

// readableForms are the ways to give a guard text it can read, past inline.
const readableForms = "a \"$(cat <<'EOF' ...)\" heredoc, -F - with a heredoc, or a file written in an earlier call"

// writtenBefore is whether before, the command up to a call that uses file,
// names file: it's likely written there, so what's on disk now is stale.
// Named after the call (an rm) it isn't.
func writtenBefore(before, file string) bool {
	return strings.Contains(before, filepath.Base(file))
}

// readNamed is the text of file, named from dir or under home by a call
// that follows before in its command; unread says why it can't be told.
func readNamed(file, dir, home, before string) (text, unread string) {
	file = guard.ExpandHome(home, file)
	switch {
	case expansion.MatchString(file):
		return "", "an expansion names the file"
	case writtenBefore(before, file):
		return "", "the command writes the file first"
	}
	path := fsx.Abs(dir, file)
	// The hook's /dev/stdin and /dev/fd/3 aren't the call's.
	if path != os.DevNull && (strings.HasPrefix(path, "/dev/") || strings.HasPrefix(path, "/proc/") || !fsx.IsFile(path)) {
		return "", "the file isn't a regular one"
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", "the file isn't readable"
	}
	return string(data), ""
}

// message is the message cmd's git commit c gives, as the commit-msg hook
// would read it: its -m messages as paragraphs, a $(cat <<EOF) one read as
// its body, else the file -F names, from repo or under home, unless the
// command names it before the commit, or its stdin for -F -, a heredoc piped to
// it included. A command that didn't parse gives the first commit line's
// heredoc. unread says why a message given can't be told exactly; what the
// guard can read of it is still msg, for the subject checks. A commit giving
// none (--no-edit) has neither.
func message(cmd string, c commit, repo string) (msg, unread string) {
	if !c.found {
		if t := heredocMessage(cmd); t.text != "" {
			return t.text + "\n", t.unread
		}
		return "", "part of the command didn't parse"
	}
	paragraphs, file, unread := messageArgs(c.words)
	switch {
	case len(paragraphs) > 0:
		return strings.Join(paragraphs, "\n\n") + "\n", messageUnread(unread)
	case file != "":
		src := c.src
		src.dir = repo
		t := src.read("", file)
		if t.unread == unreadStdin {
			if _, piped := src.piped(); !piped {
				t = src.onLine()
			}
		}
		if t.text != "" && !strings.HasSuffix(t.text, "\n") {
			t.text += "\n"
		}
		return t.text, messageUnread(t.unread)
	}
	return "", ""
}

// messageUnread is unread, why text can't be read, said of a commit message.
func messageUnread(unread string) string {
	if unread == builtText {
		return builtMessage
	}
	return unread
}

// messageArgs is a commit's -m messages, a $(cat <<EOF) in one read as its
// body, the file its last -F names, and why a -m message can't be read.
func messageArgs(words []Word) (paragraphs []string, file, unread string) {
	commitOpts.walk(values(words), func(opt, value string) {
		switch opt {
		case "-m", "--message":
			t := inlineText(words, value)
			paragraphs, unread = append(paragraphs, t.text), cmp.Or(unread, t.unread)
		case "-F", "--file":
			file = value
		}
	})
	return paragraphs, file, unread
}

// inlineText is the text of value, a flag's among words, each "$(cat <<EOF ...
// EOF)" in it read as its body. One an expansion builds is as written.
func inlineText(words []Word, value string) prText {
	asWritten := prText{text: value}
	if !expansion.MatchString(value) || plainIn(words, value) {
		return asWritten
	}
	asWritten.unread = builtText
	if !strings.Contains(value, "$(") {
		return asWritten
	}
	doc, err := syntax.NewParser().Document(strings.NewReader(value))
	if err != nil {
		return asWritten
	}
	var out prText
	read := 0
	literal := func(end int) {
		text := value[read:end]
		out.text += text
		if expansion.MatchString(text) {
			out.unread = builtText
		}
	}
	for _, part := range doc.Parts {
		if subst, ok := part.(*syntax.CmdSubst); ok && !subst.Backquotes {
			literal(int(subst.Pos().Offset()))
			t := substitutedText(value, subst)
			out.text, out.unread, read = out.text+t.text, cmp.Or(out.unread, t.unread), int(subst.End().Offset())
		}
	}
	literal(len(value))
	return out
}

// plainIn is whether each of words that ends in value, a flag's, is plain text,
// so the shell expands none of it: '$X', or "\$X".
func plainIn(words []Word, value string) bool {
	holds := func(w Word) bool { return strings.HasSuffix(w.Value, value) }
	return slices.ContainsFunc(words, holds) && !slices.ContainsFunc(words, func(w Word) bool { return holds(w) && !w.literal })
}

// substitutedText is the text subst, a $( ) in src, prints: that of its heredocs.
func substitutedText(src string, subst *syntax.CmdSubst) prText {
	c := &collector{lang: syntax.LangBash, names: emptied{}}
	c.stmts(src, subst.Stmts)
	var calls []Call
	for _, seg := range c.segs {
		calls = append(calls, seg.Calls...)
	}
	t := printedHeredocs(calls)
	if t.unread == unreadStdin {
		t.unread = builtText
	}
	return t
}

// printedHeredocs is what calls print together: their heredocs, as long as each
// call only passes its own on, or what's piped to it.
func printedHeredocs(calls []Call) prText {
	var bodies []string
	built, mixed := false, false
	for _, call := range calls {
		bodies = append(bodies, call.Heredocs...)
		built = built || call.builtHere || slices.ContainsFunc(call.Words, func(w Word) bool { return !w.literal && expansion.MatchString(w.Value) })
		mixed = mixed || call.otherFD || len(call.Inputs) > 0 || !passesOn(call)
	}
	t := prText{text: strings.Join(bodies, "\n")}
	switch {
	case built:
		t.unread = builtText
	case len(bodies) == 0:
		t.unread = unreadStdin
	case mixed:
		t.unread = mixedText
	}
	return t
}

// wrapWidth is an operand of fmt that names no file.
var wrapWidth = regexp.MustCompile(`^[0-9]+$`)

// passesOn is whether call prints what it reads from its heredoc or a pipe, at
// most wrapped to a width, and nothing else.
func passesOn(call Call) bool {
	c := staged{Call: call}.command()
	args := values(c.args)
	switch c.name {
	case "": // the redirects of a compound command
		return len(call.Heredocs) > 0
	case "tee":
		return true
	case "cat":
		return !slices.ContainsFunc(args, func(a string) bool { return a != "-" })
	case "fmt", "fold":
		return !slices.ContainsFunc(args, func(a string) bool { return !strings.HasPrefix(a, "-") && !wrapWidth.MatchString(a) })
	}
	return false
}

// piped is what the calls before call in its pipeline print; ok is false when
// none come before it there, as for one in a ( ) that a heredoc feeds.
func (s hostCall) piped() (t prText, ok bool) {
	for _, flow := range s.seg.flows {
		at := slices.IndexFunc(flow, func(f staged) bool { return f.start == s.call.start && f.end == s.call.end })
		if at < 0 {
			continue
		}
		var before []Call
		for _, f := range flow {
			if f.stage < flow[at].stage {
				before = append(before, f.Call)
			}
		}
		if len(before) > 0 {
			return printedHeredocs(before), true
		}
	}
	return prText{unread: unreadStdin}, false
}

// onLine is the heredoc text the line of s, a git commit, feeds it.
func (s hostCall) onLine() prText {
	from := strings.LastIndexByte(s.before, '\n') + 1
	if t, _, ok := commitsHeredoc(commandLine(s.seg.src[from:])); ok {
		return t
	}
	return prText{unread: unreadStdin}
}

// heredocBody is the text of cmd's heredocMessage.
func heredocBody(cmd string) string { return heredocMessage(cmd).text }

// heredocMessage is the message between the opener and the closing delimiter
// of the heredoc opened on the git commit line (-m "$(cat <<'EOF'", -F -
// <<'MSG'). A message from elsewhere (a file a heredoc writes for -F, a
// heredoc opened on a continuation line) isn't read here; the signature
// scan covers it, the wall-of-text check doesn't. Nor is one a later
// command on that line opens (git commit -m x; cat > f <<EOF). One never
// closed runs to the end, as the shell reads it. It's unread when an
// expansion builds it.
func heredocMessage(cmd string) prText {
	for rest := cmd; rest != ""; {
		line, after := commandLine(rest)
		t, after, ok := commitsHeredoc(line, after)
		if ok {
			return t
		}
		rest = after
	}
	return prText{}
}

// commandLine is text's first line, with the lines a \ continues it on, and
// the text after.
func commandLine(text string) (line, after string) {
	end := 0
	for full := range strings.SplitAfterSeq(text, "\n") {
		end += len(full)
		if !strings.HasSuffix(full, "\\\n") {
			break
		}
	}
	return strings.TrimSuffix(text[:end], "\n"), text[end:]
}

// commitsHeredoc is the text, from after, the lines past line, of the last
// heredoc line opens that feeds its git commit: one opened before the commit,
// or after it with no ;, &, or | between, so still among its arguments. ok is
// false for none. rest is what's left of after past the heredocs of a line that
// commits.
func commitsHeredoc(line, after string) (t prText, rest string, ok bool) {
	at := commitLine.FindStringIndex(line)
	if at == nil {
		return prText{}, after, false
	}
	opens := heredocOpen.FindAllStringSubmatch(line, -1)
	for i, loc := range heredocOpen.FindAllStringIndex(line, -1) {
		text, rest, closed := readHeredoc(after, opens[i])
		if !closed && ok {
			break // a << in another word, such as a sed script
		}
		// at[1]-1: commitLine's match ends on the character after commit.
		if loc[0] < at[0] || !strings.ContainsAny(line[at[1]-1:loc[0]], ";&|") {
			t.text, ok = text, true
			if heredocExpands(opens[i][2], text) {
				t.unread = builtMessage
			}
		}
		if after = rest; !closed {
			break
		}
	}
	return t, after, ok
}

// heredocExpands is whether an expansion builds body, that of a heredoc whose
// delimiter is delim as written: quoting any part of delim stops them all, and
// a line continuation in it quotes nothing.
func heredocExpands(delim, body string) bool {
	return !strings.ContainsAny(strings.ReplaceAll(delim, "\\\n", ""), delimQuotes) && heredocExpansion.MatchString(heredocEscapes.Replace(body))
}

// readHeredoc is text's lines up to the one closing the heredoc that open, a
// heredocOpen match, opens, and the text after that line; closed is false
// when none does.
func readHeredoc(text string, open []string) (body, after string, closed bool) {
	delim := strings.Map(func(r rune) rune {
		if strings.ContainsRune(delimQuotes, r) {
			return -1
		}
		return r
	}, open[2])
	at, continued := 0, false
	for full := range strings.SplitAfterSeq(text, "\n") {
		line := strings.TrimSuffix(full, "\n")
		if !continued && closes(line, delim, open[1] == "-") {
			return strings.TrimSuffix(text[:at], "\n"), text[at+len(full):], true
		}
		at += len(full)
		// An unquoted heredoc joins a line ending in \ to the next.
		continued = delim == open[2] && strings.HasSuffix(strings.ReplaceAll(line, `\\`, ""), `\`)
	}
	return text, "", false
}

// closes is true when line ends a heredoc delimited by delim; with tabs
// (<<-), leading tabs are stripped first.
func closes(line, delim string, tabs bool) bool {
	return line == delim || tabs && strings.TrimLeft(line, "\t") == delim
}

// subject is msg's first non-blank line, as git takes it.
func subject(msg string) string {
	for line := range strings.SplitSeq(msg, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			return line
		}
	}
	return ""
}

// longestProseRun is the longest run of consecutive non-blank lines that
// aren't list items, headings, blockquotes, or table rows, outside fenced
// code and YAML frontmatter: a deterministic stand-in for skills/kit-rules/reference/output.md
// section 1. Frontmatter is skipped because its key: value lines would read
// as a wall, blocking every agent and skill header.
func longestProseRun(text string) int {
	best, run := 0, 0
	for l := range md.Lines(text) {
		line := strings.TrimRight(l.Text, "\r\n")
		switch {
		case l.Kind != md.Prose:
		case strings.TrimSpace(line) == "":
			run = 0
		case nonProseLine.MatchString(line):
			run = 0
		default:
			run++
			best = max(best, run)
		}
	}
	return best
}
