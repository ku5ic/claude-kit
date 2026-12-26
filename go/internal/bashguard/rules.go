package bashguard

import (
	"regexp"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/guard"
	"github.com/ku5ic/claude-kit/go/internal/layout"
	"github.com/ku5ic/claude-kit/go/internal/weaken"
)

// command is one command of a pipeline, past its assignments and wrappers.
type command struct {
	st     *state
	name   string // basename, quotes removed: "rm", r''m, /bin/rm all read rm
	args   []Word
	redirs []Redir
	inputs []Word // < redirect sources
	// heredocs are the bodies of its here-documents and here-strings.
	heredocs []string
	rest     string // normalized source after the name, to the command's end
	text     string // name + rest: what global_installs matches
	alone    bool   // the only command of its pipeline, outside a subshell
	// assigns are the VAR=value words the command runs with: its own, and
	// an env wrapper's before its name.
	assigns []string
	// env is each change those words and its wrappers make to its environment.
	env []envChange
	// shellString is true when the parser read the shell's -c string as
	// commands (Call.shellString), so its rules already ran on them.
	shellString bool
	// movesShell is true when a cd here can move the shell running what
	// follows (the movesShell func).
	movesShell bool
}

func (c *command) block(reason, rule string) error { return c.st.h.Block(reason, rule) }

// shortCluster is true when a is a short-option cluster (-xyz) holding any
// of letters.
func shortCluster(a, letters string) bool {
	return strings.HasPrefix(a, "-") && !strings.HasPrefix(a, "--") && strings.ContainsAny(a, letters)
}

func (c *command) values() []string {
	out := make([]string, len(c.args))
	for i, a := range c.args {
		out[i] = a.Value
	}
	return out
}

// operands are the non-option arguments: words starting with "-" are
// skipped until a "--", after which every word counts.
func (c *command) operands() []string { return nonOptions(c.values()) }

var (
	// destructiveSQL is a statement that drops or empties a whole table, or more.
	destructiveSQL = regexp.MustCompile(`(?i)DROP\s+(DATABASE|SCHEMA|TABLE)|TRUNCATE\s+["\w]|DELETE\s+FROM\s+(ONLY\s+)?["\w.]+\s*(;|$)`)
	gitWriters     = regexp.MustCompile(` (checkout|restore|apply|mv|rm|stash|reset) `)
	forkBomb       = regexp.MustCompile(`:\(\)[[:space:]]*\{`)
	deviceWrite    = regexp.MustCompile(`>[[:space:]]*/dev/(sd|nvme|disk|rdisk)`)
	xargsRm        = regexp.MustCompile(`xargs[[:space:]]+((-[^[:space:]]+[[:space:]]+)*)rm[[:space:]]+-[a-zA-Z]*[rRfF]`)
	sqQuoted       = regexp.MustCompile(`'[^']*'`)
	dqQuoted       = regexp.MustCompile(`"[^"]*"`)
)

// printsToken blocks a command that prints a stored secret: it would stay
// in the transcript.
var printsToken = "this prints a stored token or password into the transcript\n" + layout.KV("do", "ask the user to run it, and never to paste the result")

// printsSecret blocks a command that prints a stored secret, by the
// printer for its name.
func (c *command) printsSecret() error {
	printer := secretPrinters[c.name]
	if strings.HasPrefix(c.name, "git-credential-") || strings.HasPrefix(c.name, "docker-credential-") {
		printer = helperGets
	}
	if printer != nil && printer(c.values()) {
		return c.block(printsToken, "sensitive-read")
	}
	return nil
}

// destructive is the commands blocked by their words: one of names, with
// match true for its arguments. %s in reason is the command's name.
var destructive = []struct {
	names        []string
	match        func(words []string) bool
	reason, rule string
}{
	{[]string{"psql"}, runsDestructiveSQL, "destructive SQL via psql -c", "psql-destructive"},
	{[]string{"redis-cli"}, redisDestroys, redisBlock, "redis-destructive"},
	// aws takes any unambiguous prefix of a long option.
	{[]string{"aws"}, withFlag(func(w string) bool { return abbrevOf(w, "--recursive") }, "s3", "rm"), "aws s3 rm --recursive deletes an entire bucket prefix", "aws-s3-recursive-rm"},
	{[]string{"aws"}, withFlag(func(w string) bool { return abbrevOf(w, "--force") }, "s3", "rb"), "aws s3 rb --force force-deletes a bucket and its contents", "aws-s3-force-rb"},
	{[]string{"aws"}, subcommand("ec2", "terminate-instances"), "aws ec2 terminate-instances is irreversible", "aws-ec2-terminate"},
	{[]string{"gcloud"}, subcommand("delete"), "gcloud delete operation", "gcloud-delete"},
	{[]string{"kubectl"}, subcommand("delete"), "kubectl delete", "kubectl-delete"},
	// OpenTofu shares Terraform's CLI; the same slugs cover both.
	{[]string{"terraform", "tofu"}, subcommand("destroy"), "%s destroy", "terraform-destroy"},
	{[]string{"terraform", "tofu"}, withFlag(autoApproves, "apply"), "%s apply -auto-approve skips the plan review step", "terraform-auto-approve"},
	{[]string{"docker"}, prunesAll, "docker prune with --all --force wipes all unused resources", "docker-prune-all-force"},
	{[]string{"find"}, subcommand("-delete"), "find -delete", "find-delete"},
	{[]string{"security"}, subcommand("delete-keychain"), "keychain deletion", "keychain-delete"},
}

// subcommand is whether a command's words hold each of want in order.
func subcommand(want ...string) func([]string) bool {
	return func(words []string) bool {
		_, ok := inOrder(words, want...)
		return ok
	}
}

// withFlag is subcommand with a word that flag is true for.
func withFlag(flag func(string) bool, want ...string) func([]string) bool {
	runs := subcommand(want...)
	return func(words []string) bool { return runs(words) && slices.ContainsFunc(words, flag) }
}

// runsDestructiveSQL is whether psql's words run a destructiveSQL statement.
func runsDestructiveSQL(words []string) bool {
	return slices.ContainsFunc(words, commandOption) && slices.ContainsFunc(words, destructiveSQL.MatchString)
}

// autoApproves is whether w turns on -auto-approve, which takes one dash or
// two, and a value.
func autoApproves(w string) bool {
	return flagTrue(w, "-auto-approve") || flagTrue(w, "--auto-approve")
}

// prunesAll is whether docker's words prune with --all and --force. They
// are the only short flags these prune subcommands define, so any cluster
// holding a letter sets its flag.
func prunesAll(words []string) bool {
	set := func(long, short string) bool {
		return slices.ContainsFunc(words, func(w string) bool { return flagTrue(w, long) || shortCluster(w, short) })
	}
	return slices.ContainsFunc([]string{"system", "volume", "image", "container", "network"}, func(kind string) bool { return subcommand(kind, "prune")(words) }) &&
		set("--all", "a") && set("--force", "f")
}

func (c *command) check() error {
	c.overlayWrite()
	for _, check := range []func() error{c.reads, c.printsSecret, c.rcWrite, c.destructive, c.globalInstall, c.runsDownload, c.runs, c.fetchesPackage, c.addsUnchecked} {
		if err := check(); err != nil {
			return err
		}
	}
	// A word holding a space is one argument, a search pattern or a
	// message, never the runner and its flags.
	words := slices.DeleteFunc(append([]string{c.name}, c.values()...), func(w string) bool { return strings.ContainsAny(w, " \t\n") })
	if !c.st.h.RuleDisabled("weaken") && weaken.UpdatesSnapshots(c.st.cfg.WeakenedChecks, strings.Join(words, " ")) {
		c.st.ask("this rewrites every snapshot the run disagrees with, so the tests would accept whatever the code prints now; confirm the new output is what you want", "snapshot-rewrite")
	}
	if check, ok := commandChecks[c.name]; ok {
		return check(c)
	}
	if runsC(c.name) {
		return c.interpreterC()
	}
	if strings.HasPrefix(c.name, "mkfs.") {
		return c.diskTool()
	}
	return c.packageManager()
}

// reads blocks a credential the command reads. Any command prints what <
// feeds it: sort < .env reads it as well as cat.
func (c *command) reads() error {
	ops := c.readOperands()
	if err := c.readsSensitive(ops); err != nil {
		return err
	}
	named := append(c.naming(c.inputs, values(c.inputs)), c.naming(c.args, ops)...)
	if err := c.readsSensitive(values(named)); err != nil {
		return err
	}
	if err := c.globsSensitive(named); err != nil {
		return err
	}
	whole, searched := c.archived(), c.st.foldersNamed(c.searched())
	if err := c.readsSensitive(slices.Concat(whole, searched)); err != nil {
		return err
	}
	whole = slices.Concat(whole, searched, c.st.foldersNamed(c.naming(c.args, c.treeOperands())))
	if slices.ContainsFunc(whole, func(p string) bool { return guard.HoldsCredential(c.st.cfg, c.st.home, p) }) {
		return c.block(guard.ReadBlock, "sensitive-read")
	}
	c.asksWideSearch(searched)
	return nil
}

// destructive blocks each destructive row the command matches; a find
// -delete that walks only scratch passes.
func (c *command) destructive() error {
	for _, d := range destructive {
		if d.rule == "find-delete" && c.findsOnlyScratch() {
			continue
		}
		words := c.values()
		if d.rule == "redis-destructive" && redisRunsStdin(words) {
			words = slices.Concat(words, c.heredocs, values(c.inputs))
		}
		if slices.Contains(d.names, c.name) && d.match(words) {
			if err := c.block(strings.ReplaceAll(d.reason, "%s", c.name), d.rule); err != nil {
				return err
			}
		}
	}
	return nil
}

// commandChecks are the checks for one command name; any other name gets
// the shell, mkfs.*, and package-manager checks.
var commandChecks = map[string]func(*command) error{
	"cd":     func(c *command) error { c.cd(); return nil },
	"pushd":  func(c *command) error { c.cd(); return nil },
	"popd":   func(c *command) error { c.cd(); return nil },
	"rm":     (*command).rm,
	"unlink": (*command).unlink,
	"mv":     (*command).mv,
	"ln":     (*command).ln,
	"rsync":  (*command).rsync,
	"dd": func(c *command) error {
		// dd with no of= writes only to stdout, as in dd if=bin skip=N | strings,
		// so it's a reader of its if= file.
		var ins []string
		for _, v := range c.values() {
			if in, ok := strings.CutPrefix(v, "if="); ok {
				ins = append(ins, in)
			}
		}
		if err := c.readsSensitive(ins); err != nil {
			return err
		}
		if slices.ContainsFunc(c.values(), func(v string) bool { return strings.HasPrefix(v, "of=") }) {
			return c.diskTool()
		}
		return nil
	},
	"shred":  (*command).diskTool,
	"wipefs": (*command).diskTool,
	"mkfs":   (*command).diskTool,
	"chmod":  (*command).chmod,
	"git":    (*command).git,
	"curl":   (*command).curl,
	"wget":   (*command).wget,
	"eval": func(c *command) error {
		return c.block(wrapReason("eval"), "interpreter-c-wrap")
	},
	"su": func(c *command) error {
		// Anywhere: after the user, and after --, the words go to the shell.
		if slices.ContainsFunc(c.values(), commandOption) {
			return c.block(wrapReason(commandC), "interpreter-c-wrap")
		}
		return nil
	},
	"kit":    (*command).kit,
	"sed":    (*command).inPlaceEdit,
	"sd":     (*command).inPlaceEdit,
	"tee":    (*command).tee,
	"gh":     (*command).hostIrreversible,
	"glab":   (*command).hostIrreversible,
	"claude": (*command).pluginOff,
}

func (c *command) diskTool() error { return c.block("low level disk or filesystem tool", "disk-tool") }

// kit asks before git-base flags that can write or run programs.
func (c *command) kit() error {
	if len(c.args) > 0 && c.args[0].Value == "git-base" && !gitBaseFlagsSafe(c.args[1:]) {
		// An explicit ask: with no decision, a Bash(kit git-base *) allow
		// rule would approve --output=<file> silently.
		c.st.ask("kit git-base passes this flag to git, which can write files or run programs; confirm it", "kit-git-base")
	}
	return nil
}

// tee asks before each file it writes loose in the current directory.
func (c *command) tee() error {
	for _, p := range c.operands() {
		c.st.looseWrite("tee", p)
	}
	return nil
}

// cd tracks the directory a later command runs in, after a cd, pushd, or
// popd, so it checks the right repo. One before a pipeline's last command
// moves nothing; one ending a pipeline (zsh runs it in the current shell)
// or inside a subshell loses the cwd, until the subshell ends.
func (c *command) cd() {
	if !c.movesShell {
		return
	}
	c.st.moved(c.name, c.args)
	switch {
	case c.alone:
		c.st.moveAt(c.st.segs, c.st.at, c.name, c.st.pinWords(c.args))
	default:
		c.st.loseIn(c.st.segs[c.st.at])
	}
}

// interpreterC blocks sh -c and its kin: the command string never surfaces
// as its own Bash tool call, bypassing the allow list. A -c in any
// short-option cluster before the script counts, past the values that -o,
// +O, --rcfile, and their kin take. A POSIX shell's literal string passes:
// the parser read it as commands, so every rule checked it (shellCString).
func (c *command) interpreterC() error {
	if wrap, _ := shellMode(c.values()); wrap && !c.shellString {
		return c.block(wrapReason(commandC), "interpreter-c-wrap")
	}
	return nil
}

// cString is the index in values of the string a shell's -c runs, or -1:
// no -c, nothing after it, or a -c clustered with -o or -O (-oc), where
// which word is the string isn't clear.
func cString(values []string) int {
	wrap := false
	for i := 0; i < len(values); i++ {
		v := values[i]
		switch {
		case v == "--":
			return indexIf(wrap && i+1 < len(values), i+1)
		case v == "-":
			return -1
		case !strings.HasPrefix(v, "-") && !strings.HasPrefix(v, "+"):
			return indexIf(wrap, i)
		case v == "--rcfile" || v == "--init-file":
			i++ // its file, not an option
		case strings.HasPrefix(v, "--"):
		case v[0] == '-' && strings.Contains(v, "c"):
			if strings.ContainsAny(v, "oO") {
				return -1
			}
			wrap = true
		case strings.ContainsAny(v[len(v)-1:], "oO"):
			i++ // -o pipefail, +O extglob: the option's name
		}
	}
	return -1
}

// indexIf is i when ok, else -1.
func indexIf(ok bool, i int) int {
	if ok {
		return i
	}
	return -1
}

// commandC names a -c command string in wrapReason.
const commandC = "interpreter -c wrapping"

// wrapReason blocks what, which runs a command string.
func wrapReason(what string) string {
	return what + " bypasses the permission allow list\n" + layout.KV("do", "run the command directly as a Bash tool call")
}

// shellMode reads a shell's arguments: wrap when a -c runs a string, script
// the index of the operand naming a script file, or -1; neither, it reads
// stdin.
func shellMode(values []string) (wrap bool, script int) {
	for i := 0; i < len(values); i++ {
		v := values[i]
		switch {
		case v == "--":
			return false, indexIf(i+1 < len(values), i+1)
		case v == "-":
			return false, -1
		case !strings.HasPrefix(v, "-") && !strings.HasPrefix(v, "+"):
			return false, i
		case v == "--rcfile" || v == "--init-file":
			i++ // its file, not an option
		case strings.HasPrefix(v, "--"):
		case v[0] == '-' && strings.Contains(v, "c"):
			return true, -1
		case v[0] == '-' && strings.Contains(v, "s"):
			return false, -1 // -s: operands are positional parameters
		case strings.ContainsAny(v[len(v)-1:], "oO"):
			i++ // -o pipefail, +O extglob: the option's name
		}
	}
	return false, -1
}

func (c *command) chmod() error {
	ops := c.operands()
	if len(ops) == 0 {
		return nil
	}
	mode, paths := ops[0], ops[1:]
	if opensToAll(mode) {
		if err := c.block("chmod 777", "chmod-777"); err != nil {
			return err
		}
	}
	if strings.Contains(mode, "+x") && slices.ContainsFunc(paths, broadPath.MatchString) {
		return c.block("broad chmod +x against root, home, or cwd", "chmod-broad-x")
	}
	return nil
}

// broadPath is the root, this directory or its parent, or anything in home.
var broadPath = regexp.MustCompile(`^(/|\.\.?/?|(~|\$HOME|\$\{HOME\})(/.*)?)$`)

// whoBits and permBits are the mode bits each letter of a symbolic mode names.
var (
	whoBits  = map[rune]int{'u': 0o700, 'g': 0o070, 'o': 0o007, 'a': 0o777}
	permBits = map[rune]int{'r': 0o444, 'w': 0o222, 'x': 0o111}
)

// opensToAll is whether a chmod mode grants everything to everyone: 777, or
// a symbolic mode that adds up to it (a=rwx, u=rwx,go+rwx). A clause that
// names no one, such as +rwx, leaves out what the umask does.
func opensToAll(mode string) bool {
	if strings.TrimLeft(mode, "+=0") == "777" {
		return true
	}
	granted := 0
	for clause := range strings.SplitSeq(mode, ",") {
		who, op := 0, ' '
		for _, r := range clause {
			switch {
			case strings.ContainsRune("+-=", r):
				op = r
				if op == '=' {
					granted &^= who
				}
			case op == ' ':
				who |= whoBits[r]
			case op == '-':
				granted &^= who & permBits[r]
			default:
				granted |= who & permBits[r]
			}
		}
	}
	return granted == whoBits['a']
}

func nonOptions(words []string) []string {
	return nonOptionsOf(words, func(w string) string { return w })
}

// nonOptionsOf is nonOptions over items, each read through value.
func nonOptionsOf[T any](items []T, value func(T) string) []T {
	var out []T
	done := false
	for _, item := range items {
		w := value(item)
		if !done && w == "--" {
			done = true
			continue
		}
		if !done && strings.HasPrefix(w, "-") {
			continue
		}
		out = append(out, item)
	}
	return out
}
