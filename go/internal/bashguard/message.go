package bashguard

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/guard"
	"github.com/ku5ic/claude-kit/go/internal/md"
)

var (
	heredocOpen  = regexp.MustCompile(`<<(-?)[[:space:]]*['"\\]?([A-Za-z_][\w-]*)['"]?`)
	nonProseLine = regexp.MustCompile(`^[[:space:]]*([0-9]+[.)]|[-*+][[:space:]]|#{1,6}[[:space:]]|>|\|)`)
)

// unreadStdin is why text from stdin with no heredoc can't be read.
const unreadStdin = "stdin isn't in the command"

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
// its body, else the file -F names, from repo or under home, unless the command names it
// before the commit, or its stdin for -F -, a heredoc piped to it on the
// commit line included. A command that didn't parse gives the commit line's
// heredoc. unread says why a message given
// can't be told exactly; one an expansion builds is still msg, as written,
// for the subject checks. A commit giving none (--no-edit) has neither.
func message(cmd string, c commit, repo string) (msg, unread string) {
	if !c.found {
		if body := heredocBody(cmd); body != "" {
			return body + "\n", ""
		}
		return "", "part of the command didn't parse"
	}
	paragraphs, file, expanded := messageArgs(c.args)
	switch {
	case len(paragraphs) > 0 && expanded:
		return strings.Join(paragraphs, "\n\n") + "\n", "an expansion builds the message"
	case len(paragraphs) > 0:
		return strings.Join(paragraphs, "\n\n") + "\n", ""
	case file != "":
		src := c.src
		src.dir = repo
		t := src.read("", file)
		if body := heredocBody(cmd); t.unread == unreadStdin && body != "" {
			t = prText{text: body}
		}
		if t.text != "" && !strings.HasSuffix(t.text, "\n") {
			t.text += "\n"
		}
		return t.text, t.unread
	}
	return "", ""
}

// messageArgs is a commit's -m messages, a $(cat <<EOF) one read as its
// body, the file its last -F names, and whether an expansion builds a -m
// message.
func messageArgs(args []string) (paragraphs []string, file string, expanded bool) {
	commitOpts.walk(args, func(opt, value string) {
		switch opt {
		case "-m", "--message":
			if body, ok := catHeredoc(value); ok {
				value = body
			} else if expansion.MatchString(value) {
				expanded = true
			}
			paragraphs = append(paragraphs, value)
		case "-F", "--file":
			file = value
		}
	})
	return paragraphs, file, expanded
}

// catHeredoc is the body of a -m value that is one $(cat <<EOF ... EOF)
// substitution.
func catHeredoc(value string) (string, bool) {
	head, rest, ok := strings.Cut(value, "\n")
	if !ok || !strings.HasPrefix(head, "$(cat ") || !strings.HasSuffix(value, ")") {
		return "", false
	}
	m := heredocOpen.FindStringSubmatch(head)
	if m == nil {
		return "", false
	}
	return readHeredoc(rest, m[2], m[1] == "-")
}

// heredocBody is the message between the opener and the closing delimiter
// of the heredoc opened on the git commit line (-m "$(cat <<'EOF'", -F -
// <<'MSG'). A message from elsewhere (a file a heredoc writes for -F, a
// heredoc opened on a continuation line) isn't read here; the signature
// scan covers it, the wall-of-text check doesn't. Nor is one a later
// command on that line opens (git commit -m x; cat > f <<EOF). One never
// closed runs to the end, as the shell reads it.
func heredocBody(cmd string) string {
	for rest := cmd; rest != ""; {
		line, after, _ := strings.Cut(rest, "\n")
		if m := commitsHeredoc(line); m != nil {
			body, _ := readHeredoc(after, m[2], m[1] == "-")
			return body
		}
		rest = after
	}
	return ""
}

// commitsHeredoc is the heredocOpen match on line that feeds its git
// commit, or nil: an opener before the commit, or after it with no ;, &,
// or | between, so still among its arguments.
func commitsHeredoc(line string) []string {
	at := commitLine.FindStringIndex(line)
	if at == nil {
		return nil
	}
	matches := heredocOpen.FindAllStringSubmatch(line, -1)
	for i, loc := range heredocOpen.FindAllStringIndex(line, -1) {
		// at[1]-1: commitLine's match ends on the character after commit.
		if loc[0] < at[0] || !strings.ContainsAny(line[at[1]-1:loc[0]], ";&|") {
			return matches[i]
		}
	}
	return nil
}

// readHeredoc is text's lines up to the one closing delim; ok is false when
// none does.
func readHeredoc(text, delim string, tabs bool) (string, bool) {
	var lines []string
	for line := range strings.SplitSeq(text, "\n") {
		if closes(line, delim, tabs) {
			return strings.Join(lines, "\n"), true
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n"), false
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
