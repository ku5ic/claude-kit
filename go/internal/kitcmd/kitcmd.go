// Package kitcmd is the table of kit's subcommands: the usage text,
// completion, and the bash guard's read-only allow list all read it. The
// commands' run functions live in cmd/kit.
package kitcmd

import (
	"slices"
	"strings"
)

// Command is one subcommand. Desc's lines are the usage text's lines.
type Command struct {
	Name, Args, Desc string
	Words            []string // completion words for its first argument
	Path             string   // its argument is a path: "file" or "dir"
	// ReadOnly: it only reads state or creates the scratch
	// directory, so a lone call needs no permission prompt. Never
	// run-checks: it runs project scripts.
	ReadOnly bool
}

var Commands = []Command{
	{Name: "config", Args: "[--check]", Desc: "print the effective kit.yml (base + overlay);\n--check prints only warnings, exits 1 on any", Words: []string{"--check"}},
	{Name: "subprojects", Args: "[root]", Desc: `".", then each subproject directory, sorted`, Path: "dir"},
	{Name: "tasks", Args: "[dir]", Desc: "provider, stack, task, command (tab-separated)", Path: "dir"},
	{Name: "project-root", Args: "[--check]", Desc: "the project root; --check: exit 1 if unanchored", Words: []string{"--check"}, ReadOnly: true},
	{Name: "scratch-dir", Args: "[kind [slug]]", Desc: "scratch directory, or a report path in it", ReadOnly: true},
	{Name: "detect-stack", Desc: "compact stack report", ReadOnly: true},
	{Name: "run-checks", Args: "[--plan] [--all] [--only sub...]", Desc: "every declared check, in every subproject,\non what changed since the git base (--all:\nthe whole tree); exits with the failure count.\n--plan lists them, with commands, without\nrunning any", Words: []string{"--plan", "--all", "--only"}},
	{Name: "enforce", Args: "--list|classify", Desc: "what the project's configs say to run: source,\nfile, stage, dir, name, files, command;\nclassify adds each verified verdict, asking\nthe classifier for what the cache lacks", Words: []string{"--list", "classify"}},
	{Name: "gates", Args: "reset [--restore]", Desc: "let the gates seen changing files run again;\n--restore first puts those files back as the\nrun that saw it found them", Words: []string{"reset"}},
	{Name: "git-base", Args: "[--diff|--log] [base] [flags] [-- paths]", Desc: "the base ref of this checkout, or the diff\nor log against it", Words: []string{"--diff", "--log"}, ReadOnly: true},
	{Name: "explain", Args: "bash|edit|stop ...", Desc: "why a guard or the Stop hook decides what it\ndoes; logs, blocks, and runs nothing", Words: []string{"bash", "edit", "stop"}},
	{Name: "adrs", Args: "[path]", Desc: "the accepted ADRs that cite path, or every\naccepted ADR: file, then title (tab-separated)", Path: "file", ReadOnly: true},
	{Name: "plan", Args: "[file]", Desc: "a plan's next open step, its number, and how many\nare left; with no file, the project's newest\nplan that has one", Path: "file", ReadOnly: true},
	{Name: "sessions", Args: "<pattern> [--since days] [--tool name] [--all]", Desc: "what past sessions of this project hold that\nmatches a regexp, subagents' included: under\neach file, the line, time, kind, and a short\ncut of the text, the newest 20; --all searches\nevery project's", Words: []string{"--since", "--tool", "--all"}},
	{Name: "about", Args: "<file>", Desc: "one file in short: its size, history, and rank,\nwho uses it, the tests that reach it, what\nchanges with it, and the ADRs that cite it", Path: "file", ReadOnly: true},
	{Name: "blast-radius", Args: "<file> [symbol]", Desc: "the files that import <file>", Path: "file", ReadOnly: true},
	{Name: "read", Args: "git|gh|glab <command> ...", Desc: "run a git log, show, blame, tag -l, rev-parse,\nor ls-files, or a gh or glab view, list, or\nGET api call; refuse any other", Words: []string{"git", "gh", "glab"}, ReadOnly: true},
	{Name: "code-graph", Args: "imports|deps|coupling|files|model-dir|fingerprint|c4|check-c4 ...", Desc: "a repo's imports per file, the module edges,\nexternals, and upward imports they make,\nthe files that change together, and each file's\nkind, size, complexity, and churn (TSV); the\narchitecture model's folder, fingerprint,\nC4 skeleton, and its check against the code", Words: []string{"imports", "deps", "coupling", "files", "model-dir", "fingerprint", "c4", "check-c4"}, Path: "dir"},
	{Name: "slop", Args: "[--surface S] <file...|->", Desc: "AI tells in each file, or stdin with\n--surface, by tier; exits 1 when one blocks", Words: []string{"--surface"}, Path: "file", ReadOnly: true},
	{Name: "draft", Args: "plan|report|scratch|post <file|->", Desc: "what the hooks would say of a text before it's\nsent: its AI tells, its length, and citations\nthat don't resolve; exits 1 when one would\nsend it back", Words: []string{"plan", "report", "scratch", "post"}, ReadOnly: true},
	{Name: "compress", Args: "[--top] <file|->, or <old> <new>", Desc: "what makes a text hard to read, and its filler;\n--top wants a short top too; with two files, the\nfacts of <old> that <new> lacks; exits 1 when\nit's hard to read or a fact is missing", Words: []string{"--top"}, Path: "file", ReadOnly: true},
	{Name: "stats", Args: "[--rule r] [--since days] [--unused]", Desc: "per rule, blocks, shadow blocks, and sessions;\nper claim-checker model, its flags and how many\nthe text that went out dropped; and the calls\nauto mode denied (last 30 days);\n--unused lists the rules with no event instead", Words: []string{"--rule", "--since", "--unused"}, ReadOnly: true},
	{Name: "doctor", Desc: "the binary, overlay, sandbox, attribution, tools,\nand scratch, a line each; exits 1 when one is a\nproblem", ReadOnly: true},
	{Name: "contrast", Args: "<fg> <bg>", Desc: "the WCAG contrast ratio of two colors, and\nwhich AA and AAA levels it passes", ReadOnly: true},
	{Name: "tokens", Args: "[root]", Desc: "each design token with its value, theme, place,\nand use count, then the duplicate ones, those\nused and never defined, and each value written\nout that a token holds (TSV)", Path: "dir"},
	{Name: "bundle", Args: "chat [--check]", Desc: "the claude.ai chat plugin zip, from the kit's\nown files; --check validates and writes nothing", Words: []string{"chat"}},
	{Name: "scratch-rotate", Args: "[days] [--dry-run]", Desc: "prune old scratch artifacts and caches,\npast scratch_days with no [days], and\nfinished plans past 14;\n0 empties every scratch folder", Words: []string{"--dry-run"}},
	{Name: "clean", Args: "[--yes]", Desc: "remove the kit's own logs, caches, and home\nscratch, for an uninstall; lists them without --yes", Words: []string{"--yes"}},
	{Name: "hook", Args: "<name>", Desc: "run a Claude Code hook; payload on stdin"},
	{Name: "statusline", Desc: "the statusLine rows; payload on stdin"},
	{Name: "version", Desc: "the plugin version this binary was built for"},
	{Name: "completion", Args: "bash|zsh", Desc: "a shell completion script for kit", Words: []string{"bash", "zsh"}},
}

// descColumn is where a description starts; a longer name and args put it
// on the lines below.
const descColumn = 29

// Usage is kit's usage text.
func Usage() string {
	var b strings.Builder
	b.WriteString("usage: kit <command> [args]\n\n")
	for _, c := range Commands {
		writeUsage(&b, c)
	}
	return b.String()
}

// UsageOf is name's lines of the usage text, or "" for a name Commands
// doesn't list.
func UsageOf(name string) string {
	for _, c := range Commands {
		if c.Name == name {
			var b strings.Builder
			writeUsage(&b, c)
			return b.String()
		}
	}
	return ""
}

func writeUsage(b *strings.Builder, c Command) {
	indent := strings.Repeat(" ", descColumn)
	spec := "  " + strings.TrimSpace(c.Name+" "+c.Args)
	lines := strings.Split(c.Desc, "\n")
	if c.Desc == "" {
		lines = nil
	}
	if len(spec)+2 <= descColumn && len(lines) > 0 {
		b.WriteString(spec + strings.Repeat(" ", descColumn-len(spec)) + lines[0] + "\n")
		lines = lines[1:]
	} else {
		b.WriteString(spec + "\n")
	}
	for _, l := range lines {
		b.WriteString(indent + l + "\n")
	}
}

// ReadOnly is true for a command a lone call of needs no prompt.
func ReadOnly(name string) bool {
	return slices.ContainsFunc(Commands, func(c Command) bool { return c.Name == name && c.ReadOnly })
}

// ReadsFile is true for a command that opens a file its arguments name.
func ReadsFile(name string) bool {
	return slices.ContainsFunc(Commands, func(c Command) bool {
		return c.Name == name && (c.Path == "file" || strings.Contains(c.Args, "<file"))
	})
}
