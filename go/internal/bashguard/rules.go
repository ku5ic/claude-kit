package bashguard

import (
	"regexp"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/git"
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
	rest   string // normalized source after the name, to the command's end
	text   string // name + rest: what the per-command regexes read
	alone  bool   // the only command of its pipeline, outside a subshell
	// assigns are the VAR=value words the command runs with: its own, and
	// an env wrapper's before its name.
	assigns []string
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
	chmod777    = regexp.MustCompile(`chmod[[:space:]]+(-R[[:space:]]+)?777([[:space:]]|$)`)
	chmodSpace  = regexp.MustCompile(`chmod[[:space:]]`)
	chmodBroad  = regexp.MustCompile(`[[:space:]]["']?(\.|\.\.|/)["']?($|[[:space:]])`)
	chmodHome   = regexp.MustCompile(`[[:space:]]["']?(~|\$HOME|\$\{HOME\})["']?($|[[:space:]]|/)`)
	psqlCommand = regexp.MustCompile(`psql[[:space:]].*(-c|--command)[[:space:]]`)
	psqlDrop    = regexp.MustCompile(`(DROP[[:space:]]+(DATABASE|SCHEMA|TABLE)|TRUNCATE[[:space:]]+TABLE|DELETE[[:space:]]+FROM[[:space:]]+[a-zA-Z_]+[[:space:]]*;|DELETE[[:space:]]+FROM[[:space:]]+[a-zA-Z_]+[[:space:]]*$)`)
	redisBad    = regexp.MustCompile(`redis-cli[[:space:]].*(FLUSHALL|FLUSHDB|CONFIG[[:space:]]+SET|DEBUG[[:space:]]+SLEEP)`)
	awsS3Rm     = regexp.MustCompile(`aws[[:space:]]+([^[:space:]]+[[:space:]]+)*s3[[:space:]]+rm[[:space:]].*(--recursive)([[:space:]]|$)`)
	awsS3Rb     = regexp.MustCompile(`aws[[:space:]]+([^[:space:]]+[[:space:]]+)*s3[[:space:]]+rb[[:space:]].*(--force)([[:space:]]|$)`)
	awsEc2      = regexp.MustCompile(`aws[[:space:]]+([^[:space:]]+[[:space:]]+)*ec2[[:space:]]+terminate-instances`)
	gcloudDel   = regexp.MustCompile(`gcloud[[:space:]]+([^[:space:]]+[[:space:]]+)*delete([[:space:]]|$)`)
	kubectlDel  = regexp.MustCompile(`kubectl[[:space:]]+([^[:space:]]+[[:space:]]+)*delete([[:space:]]|$)`)
	tfDestroy   = regexp.MustCompile(`^[a-z]+[[:space:]]+([^[:space:]]+[[:space:]]+)*destroy([[:space:]]|$)`)
	tfAuto      = regexp.MustCompile(`^[a-z]+[[:space:]]+([^[:space:]]+[[:space:]]+)*apply[[:space:]].*(-auto-approve|--auto-approve)([[:space:]]|$)`)
	dockerPrune = regexp.MustCompile(`(system|volume|image|container|network)[[:space:]]+prune`)
	dockerAll   = regexp.MustCompile(`(^|[[:space:]])(-a|--all)([[:space:]]|$)|(^|[[:space:]])-[a-zA-Z]*a[a-zA-Z]*([[:space:]]|$)`)
	dockerForce = regexp.MustCompile(`(^|[[:space:]])(-f|--force)([[:space:]]|$)|(^|[[:space:]])-[a-zA-Z]*f[a-zA-Z]*([[:space:]]|$)`)
	findDelete  = regexp.MustCompile(`find[[:space:]].*-delete($|[[:space:]])`)
	findExecRm  = regexp.MustCompile(`find[[:space:]].*-exec[[:space:]]+rm([[:space:]]|$)`)
	keychainDel = regexp.MustCompile(`security[[:space:]]+delete-keychain`)
	gitWriters  = regexp.MustCompile(` (checkout|restore|apply|mv|rm|stash|reset) `)
	forkBomb    = regexp.MustCompile(`:\(\)[[:space:]]*\{`)
	deviceWrite = regexp.MustCompile(`>[[:space:]]*/dev/(sd|nvme|disk|rdisk)`)
	xargsRm     = regexp.MustCompile(`xargs[[:space:]]+((-[^[:space:]]+[[:space:]]+)*)rm[[:space:]]+-[a-zA-Z]*[rRfF]`)
	sqQuoted    = regexp.MustCompile(`'[^']*'`)
	dqQuoted    = regexp.MustCompile(`"[^"]*"`)
)

// printsToken blocks a command that prints a stored secret: it would stay
// in the transcript.
var printsToken = "this prints a stored token or password into the transcript\n" + layout.KV("do", "ask the user to run it, and never to paste the result")

// secretPrinters matches, per command, the arguments that make it print a
// stored secret, joined by spaces with their quotes off.
var secretPrinters = func() map[string]*regexp.Regexp {
	host := regexp.MustCompile(`^auth (token( |$)|git-credential get|status (.* )?(-[a-z]*t[a-z]*|--show-token(=true)?)( |$))`)
	return map[string]*regexp.Regexp{
		"gh": host, "glab": host,
		// -w prints the password alone, -g among the item's other fields.
		"security": regexp.MustCompile(`(^| )find-(generic|internet)-password (.* )?-[a-zA-Z]*[wg]`),
	}
}()

// printsSecret blocks a secretPrinters command.
func (c *command) printsSecret() error {
	if re := secretPrinters[c.name]; re != nil && re.MatchString(strings.Join(c.values(), " ")) {
		return c.block(printsToken, "sensitive-read")
	}
	return nil
}

// destructive is the commands blocked by pattern: one of names, with every
// regex matching its text. %s in reason is the command's name.
var destructive = []struct {
	names        []string
	all          []*regexp.Regexp
	reason, rule string
}{
	{[]string{"psql"}, []*regexp.Regexp{psqlCommand, psqlDrop}, "destructive SQL via psql -c", "psql-destructive"},
	{[]string{"redis-cli"}, []*regexp.Regexp{redisBad}, "destructive redis-cli command", "redis-destructive"},
	{[]string{"aws"}, []*regexp.Regexp{awsS3Rm}, "aws s3 rm --recursive deletes an entire bucket prefix", "aws-s3-recursive-rm"},
	{[]string{"aws"}, []*regexp.Regexp{awsS3Rb}, "aws s3 rb --force force-deletes a bucket and its contents", "aws-s3-force-rb"},
	{[]string{"aws"}, []*regexp.Regexp{awsEc2}, "aws ec2 terminate-instances is irreversible", "aws-ec2-terminate"},
	{[]string{"gcloud"}, []*regexp.Regexp{gcloudDel}, "gcloud delete operation", "gcloud-delete"},
	{[]string{"kubectl"}, []*regexp.Regexp{kubectlDel}, "kubectl delete", "kubectl-delete"},
	// OpenTofu shares Terraform's CLI; the same slugs cover both.
	{[]string{"terraform", "tofu"}, []*regexp.Regexp{tfDestroy}, "%s destroy", "terraform-destroy"},
	{[]string{"terraform", "tofu"}, []*regexp.Regexp{tfAuto}, "%s apply -auto-approve skips the plan review step", "terraform-auto-approve"},
	// -a/-f are the only short flags these prune subcommands define, so any
	// cluster holding both letters is --all --force.
	{[]string{"docker"}, []*regexp.Regexp{dockerPrune, dockerAll, dockerForce}, "docker prune with --all --force wipes all unused resources", "docker-prune-all-force"},
	{[]string{"find"}, []*regexp.Regexp{findDelete}, "find -delete", "find-delete"},
	{[]string{"find"}, []*regexp.Regexp{findExecRm}, "find -exec rm", "find-exec-rm"},
	{[]string{"security"}, []*regexp.Regexp{keychainDel}, "keychain deletion", "keychain-delete"},
}

func (c *command) check() error {
	c.overlayWrite()
	for _, check := range []func() error{c.reads, c.printsSecret, c.rcWrite, c.destructive, c.globalInstall, c.runsDownload, c.runs} {
		if err := check(); err != nil {
			return err
		}
	}
	// A word holding a space is one argument, a search pattern or a
	// message, never the runner and its flags.
	words := slices.DeleteFunc(append([]string{c.name}, c.values()...), func(w string) bool { return strings.ContainsAny(w, " \t\n") })
	if weaken.UpdatesSnapshots(c.st.cfg.WeakenedChecks, strings.Join(words, " ")) {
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
	whole := c.archived()
	if err := c.readsSensitive(whole); err != nil {
		return err
	}
	for _, w := range c.naming(c.args, c.treeOperands()) {
		whole = append(whole, c.st.abs(w.Value))
	}
	if slices.ContainsFunc(whole, func(p string) bool { return guard.HoldsCredential(c.st.cfg, c.st.home, p) }) {
		return c.block(guard.ReadBlock, "sensitive-read")
	}
	return nil
}

// destructive blocks each destructive pattern the command matches; a find
// -delete that walks only scratch passes.
func (c *command) destructive() error {
	for _, d := range destructive {
		if d.rule == "find-delete" && c.findsOnlyScratch() {
			continue
		}
		if slices.Contains(d.names, c.name) && !slices.ContainsFunc(d.all, func(re *regexp.Regexp) bool { return !re.MatchString(c.text) }) {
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
	"cd":    func(c *command) error { c.cd(); return nil },
	"pushd": func(c *command) error { c.cd(); return nil },
	"popd":  func(c *command) error { c.cd(); return nil },
	"rm":    (*command).rm,
	"mv":    (*command).mv,
	"rsync": (*command).rsync,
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
	"kit": (*command).kit,
	"sed": (*command).inPlaceEdit,
	"sd":  (*command).inPlaceEdit,
	"tee": (*command).tee,
}

func (c *command) diskTool() error { return c.block("low level disk or filesystem tool", "disk-tool") }

// kit asks before git-base flags that can write or run programs.
func (c *command) kit() error {
	words := strings.Fields(c.rest)
	switch {
	case len(words) == 0:
	case words[0] == "git-base" && !gitBaseFlagsSafe(words[1:]):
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
		c.st.moveAt(c.st.segs, c.st.at, c.name, c.st.repoTop(c.st.pinWords(c.args)))
	default:
		c.st.loseIn(c.st.segs[c.st.at])
	}
}

// repoTop is args with the $(git rev-parse --show-toplevel) a cd often
// takes read as the work tree's top.
func (st *state) repoTop(args []Word) []Word {
	if len(args) != 1 || args[0].Value != "$(git rev-parse --show-toplevel)" || st.lost {
		return args
	}
	if top := git.Toplevel(st.cwd); top != "" {
		return []Word{{Value: top, Raw: top, literal: true}}
	}
	return args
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
	if chmod777.MatchString(c.text) {
		if err := c.block("chmod 777", "chmod-777"); err != nil {
			return err
		}
	}
	if chmodSpace.MatchString(c.text) && strings.Contains(c.text, "+x") &&
		(chmodBroad.MatchString(c.text) || chmodHome.MatchString(c.text)) {
		return c.block("broad chmod +x against root, home, or cwd", "chmod-broad-x")
	}
	return nil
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
