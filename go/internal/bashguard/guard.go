package bashguard

import (
	"cmp"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/cache"
	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/gapfill"
	"github.com/ku5ic/claude-kit/go/internal/guard"
	"github.com/ku5ic/claude-kit/go/internal/hook"
	"github.com/ku5ic/claude-kit/go/internal/kitcmd"
	"github.com/ku5ic/claude-kit/go/internal/layout"
)

// state is one command's evaluation: the first ask reason wins, and the
// directory tracks cd segments so a later push or install checks the right
// repo.
type state struct {
	dirs
	shellVars
	h   *hook.Hook
	cfg *config.Config
	// pending is the command's first ask reason, and pendingRule its rule.
	pending, pendingRule string
	// shadowed is true once the command logged its kit-switch shadow.
	shadowed bool
	// managers is each repo root's verified manager facts, read once per command.
	managers map[string][]gapfill.Manager
	// roots is the repo root each directory is in.
	roots map[string]string
	// checked is how many values of command names call has checked, against
	// maxChecks.
	checked int
	// partial is true for a command another one runs, whose last words
	// xargs or find adds only when it runs.
	partial bool
	// moves are the cds so far, for lastMove.
	moves []move
	// ran is where each segment so far runs, as here reads it.
	ran []string
	// may is every directory the segment being checked may run in.
	may places
}

// pinnedHome is the HOME the command pinned to an absolute path, else the
// session's.
func (st *state) pinnedHome() string {
	if home, ok := st.pinned("HOME", 2); ok && strings.HasPrefix(home, "/") {
		return home
	}
	return st.home
}

func (st *state) ask(reason, rule string) {
	if st.pending == "" {
		st.pending, st.pendingRule = reason, rule
	}
}

// maxCommand is the longest command, in bytes, Check reads: a hook that
// times out lets the command through.
const maxCommand = 200 << 10

// Check is the PreToolUse hook for Bash.
func Check(h *hook.Hook) error {
	if h.Payload.Err != nil {
		return h.Payload.Err
	}
	cmd := h.Payload.String(hook.KeyInputCommand)
	if cmd == "" {
		return nil
	}
	h.SetContext(layout.KV("cmd", layout.Clip(cmd)))
	cfg := cmp.Or(h.Config(), &config.Config{})
	home := h.Home
	norm := normalize(cmd)
	if err := wholeString(h, cfg, cmd, norm, home); err != nil {
		return err
	}
	if len(cmd) > maxCommand {
		h.Ask("this command is over 200 KB, too long for guard-bash to check before its hook times out; confirm it", "oversized-command")
		return nil
	}
	session := resolveDir(home, "/", h.Payload.Cwd())
	st := &state{dirs: dirs{home: home, cwd: session}, h: h, cfg: cfg, managers: map[string][]gapfill.Manager{}, roots: map[string]string{}, may: places{ds: []dirs{{home: home, cwd: session}}}}
	// The raw command, not norm: <<- strips tabs only, and norm would turn a
	// tab-indented terminator into spaces that no longer close the heredoc.
	p := parseFull(cmd, h.Shell)
	st.askUnchecked(p)
	st.begin(cmd, p.segs)
	if err := st.checkSegments(); err != nil {
		return err
	}
	if runsOthers(p.segs) && nestedWrites(cmd, home, h.Payload.Cwd(), h.Shell).full {
		st.ask("a find, xargs, or fd here may write in too many places for guard-bash to check each; confirm it", "oversized-command")
	}
	st.decide(p, cmd)
	return nil
}

// checkSegments runs the rules on each segment begin readied, in order.
func (st *state) checkSegments() error {
	for i, seg := range st.segs {
		st.at = i
		st.enter(st.segs, i)
		st.may.enter(st.segs, i)
		st.ran = append(st.ran, st.here())
		if err := st.segment(seg); err != nil {
			return err
		}
		st.may.follow(st.segs, i, st)
		st.track(i, seg)
	}
	if st.may.full {
		st.ask("this command changes directory too many times for guard-bash to tell where its writes land; confirm it", "oversized-command")
	}
	if *st.refsCut {
		st.ask("the variables here have too many values together for guard-bash to check each; confirm it", "oversized-command")
	}
	return nil
}

// askUnchecked asks when part of the command went unchecked: a line that
// didn't parse, a trap the guard can't place, or a zsh expansion that runs
// code.
func (st *state) askUnchecked(p parsed) {
	switch {
	case p.unparsed:
		st.ask("guard-bash could not parse part of this command, so it went unchecked; confirm it", "unparsed")
	case p.unplaced:
		st.ask("guard-bash can't place this trap's action in the command (an expansion, a signal like DEBUG or ERR, a directory change with a mid-command signal, or a nested scope), so where it runs went unchecked; confirm it", "trap-unplaced")
	case slices.ContainsFunc(p.segs, longList):
		st.ask("this command holds a {a,b} list too long for guard-bash to check every name; confirm it", "oversized-command")
	case p.runsCode:
		st.ask("a zsh glob qualifier or expansion flag here can run a command as it expands (e:, +, ${(e)...}, ${~...}), which guard-bash can't check; confirm it", "zsh-expansion")
	}
}

// decide gives the command's verdict once every segment passed: the first
// ask, an allow for a kit script that only reads, or the rewrite that
// excludes credential files. bash-edits reads the marker of the command
// that runs, the rewrite when there is one; a rewrite only reads, rg piped
// into sort included.
func (st *state) decide(p parsed, cmd string) {
	h, runs := st.h, cmd
	switch {
	case st.pending != "":
		h.Ask(st.pending, st.pendingRule)
	case readonlyCall(p.segs, cmd):
		h.Allow("side-effect-free claude-kit script")
	default:
		if rewritten := st.excludeSensitive(p.segs, cmd); rewritten != "" {
			runs = rewritten
		}
	}
	if p.unparsed || p.unplaced || p.runsCode || h.DryRun || !onlyReads(p.segs) && runs == cmd {
		return
	}
	if marker := cache.ReadOnlyBash(h.Paths.CacheDir(), h.Payload.SessionID(), runs); marker != "" {
		_ = fsx.WriteAtomic(marker, nil, 0o600)
	}
}

// xargsRmBlock blocks xargs running rm with a flag that skips its prompts.
const xargsRmBlock = "xargs rm with recursive or force flag"

// wholeString runs the checks on the whole command string, distinctive
// enough that quoted false positives aren't realistic.
func wholeString(h *hook.Hook, cfg *config.Config, cmd, norm, home string) error {
	full := []struct {
		re           *regexp.Regexp
		reason, rule string
	}{
		{forkBomb, "fork bomb pattern", "fork-bomb"},
		{deviceWrite, "write to raw disk device", "device-write"},
	}
	for _, f := range full {
		if f.re.MatchString(norm) {
			if err := h.Block(f.reason, f.rule); err != nil {
				return err
			}
		}
	}
	cmd = withoutQuotedHeredocs(cmd)
	if re := rcRedirect(cfg, home); re != nil && re.MatchString(normalize(cmd)) {
		if err := h.Block(guard.RCWriteBlock, "rc-redirect"); err != nil {
			return err
		}
	}
	if xargsRemoves(cmd) {
		return h.Block(xargsRmBlock, "xargs-rm")
	}
	return nil
}

// xargsRemoves is whether script has an xargs rm -rf, read on a
// quote-stripped copy: a && or | inside a quoted literal isn't one.
func xargsRemoves(script string) bool {
	return xargsRm.MatchString(dqQuoted.ReplaceAllString(sqQuoted.ReplaceAllString(script, ""), ""))
}

// remoteShells run a heredoc as another user or on another machine, where
// the guard can't follow, so its body isn't parsed as commands.
var remoteShells = nameSet("ssh", "docker", "docker-compose", "podman", "podman-compose", "nerdctl", "kubectl", "vagrant", "su")

// remoteRemoval blocks an xargs rm -rf in a heredoc a remote shell in flow
// reads; wholeString drops quoted bodies as text.
func (st *state) remoteRemoval(flow []staged) error {
	if slices.ContainsFunc(flow, func(s staged) bool { return remoteShells[s.command().name] }) &&
		slices.ContainsFunc(flow, func(s staged) bool { return slices.ContainsFunc(s.Heredocs, xargsRemoves) }) {
		return st.h.Block(xargsRmBlock, "xargs-rm")
	}
	return nil
}

// quotedHeredoc opens a heredoc whose quoted delimiter turns expansion off.
var quotedHeredoc = regexp.MustCompile(`<<-?[ \t]*['"]([A-Za-z_][A-Za-z0-9_]*)['"]`)

// withoutQuotedHeredocs drops quoted heredoc bodies, which run nothing as
// text; one fed to a shell is still checked, parsed as commands.
func withoutQuotedHeredocs(cmd string) string {
	var out, ends []string
	for line := range strings.Lines(cmd) {
		if len(ends) > 0 {
			if strings.TrimRight(strings.TrimLeft(line, "\t"), "\n") == ends[0] {
				ends = ends[1:]
				out = append(out, line)
			}
			continue
		}
		out = append(out, line)
		for _, m := range quotedHeredoc.FindAllStringSubmatch(line, -1) {
			ends = append(ends, m[1])
		}
	}
	return strings.Join(out, "")
}

// rcRedirect matches a > or >> into a shell rc file under home.
func rcRedirect(cfg *config.Config, home string) *regexp.Regexp {
	alts := make([]string, 0, len(cfg.RCFiles))
	for _, rc := range cfg.RCFiles {
		alts = append(alts, regexp.QuoteMeta(strings.TrimPrefix(rc, "~/")))
	}
	if len(alts) == 0 {
		return nil
	}
	return regexp.MustCompile(`>+[[:space:]]*(\$HOME|\$\{HOME\}|~|` + regexp.QuoteMeta(home) + `)/(` + strings.Join(alts, "|") + `)([[:space:]]|$)`)
}

// resolveDir resolves dir (relative, or under ~ or $HOME) against base,
// physically when it exists, so it compares equal to git's toplevel.
func resolveDir(home, base, dir string) string {
	dir = fsx.Abs(base, guard.ExpandHome(home, dir))
	if resolved, err := filepath.EvalSymlinks(dir); err == nil {
		return resolved
	}
	return dir
}

// interpreters run a script piped into them: every shell, and the script
// runtimes.
var interpreters = func() map[string]bool {
	m := maps.Clone(shells)
	for _, name := range []string{"fish", "su", "node", "ruby", "perl", "php"} {
		m[name] = true
	}
	return m
}()

// interprets is whether name runs a script given to it.
func interprets(name string) bool { return interpreters[name] || strings.HasPrefix(name, "python") }

// fetchers download what they print.
var fetchers = nameSet("curl", "wget")

// fetchedCode blocks an interpreter reading what a fetcher downloads.
const fetchedCode = "piping network content into an interpreter"

// runsDownload blocks an interpreter, source, or . whose script is a
// download in a process substitution, bash <(curl x), or, with no script,
// whose input is one, bash < <(curl x).
func (c *command) runsDownload() error {
	if !interprets(c.name) && !isSource(c.name) {
		return nil
	}
	files := c.startFiles()
	if c.readsStdin() {
		files = append(files, values(c.inputs)...)
	} else if script, _ := c.script(); script != "" {
		files = append(files, script)
	}
	if slices.ContainsFunc(files, c.st.fetches) {
		return c.block(fetchedCode, "pipe-to-shell")
	}
	return nil
}

// processSubstitution is whether word is one, <(...) or zsh's =(...).
func processSubstitution(word string) bool {
	return strings.HasPrefix(word, "<(") || strings.HasPrefix(word, "=(")
}

// fetches is whether word is a process substitution that runs a fetcher.
func (st *state) fetches(word string) bool {
	return processSubstitution(word) && st.runsFetcher(strings.TrimSuffix(word[2:], ")"))
}

// runsFetcher is whether src, shell source, runs a fetcher.
func (st *state) runsFetcher(src string) bool {
	return slices.ContainsFunc(parseSource(src, st.h.Shell).segs, func(seg Segment) bool { return runsAny(seg.Calls, fetchers) })
}

// segment runs the per-command checks on every command of a pipeline.
func (st *state) segment(seg Segment) error {
	for _, flow := range seg.flows {
		if err := st.pipeToShell(flow); err != nil {
			return err
		}
		if err := st.remoteRemoval(flow); err != nil {
			return err
		}
		if err := st.pipedToRedis(flow); err != nil {
			return err
		}
	}
	st.dirToNetwork(seg)
	for ci, call := range seg.Calls {
		if err := st.redirects(call); err != nil {
			return err
		}
		if runsString(call.Words) {
			return st.h.Block(wrapReason(commandC), "interpreter-c-wrap")
		}
		if err := st.call(seg, ci, call); err != nil {
			return err
		}
	}
	return nil
}

// maxChecks caps the commands checked for every value their names may expand to,
// so a loop of such names can't outlast the hook. Past it, Check asks.
const maxChecks = 1 << 13

// call checks one command of seg, the ci-th, once per value its name may
// expand to; a plain name is checked once.
func (st *state) call(seg Segment, ci int, call Call) error {
	start := lead(call.Words)
	if start >= len(call.Words) {
		// A redirect with no command still reads its input: x=$(<.env).
		return (&command{st: st, inputs: call.Inputs}).reads()
	}
	if from, moved, _ := runsFrom([]dirs{st.dirs}, call.Words, st.folders); moved {
		was, may := st.dirs, st.may.ds
		defer func() { st.dirs, st.may.ds = was, may }()
		// Where it runs is only a guess for a check that passes a path.
		st.dirs = from[0]
		st.lost = true
		mayRun, _, full := runsFrom(may, call.Words, st.folders)
		st.may.ds, st.may.full = mayRun, st.may.full || full
	}
	// $(echo rm) -rf ~ names its command only at runtime, as does
	// sh <<< "$(echo rm -rf ~)" once its body is parsed.
	if raw := call.Words[start].Raw; strings.Contains(raw, "$(") || strings.Contains(raw, "`") {
		st.ask("the command name comes from a substitution, so guard-bash can't check it; confirm it", "computed-command")
	}
	if st.runsDownloaded(call.Words[start]) {
		st.ask("the command name comes from a download, so guard-bash can't check it; confirm it", "computed-command")
	}
	expansions := st.varFields(seg, call.Words[start])
	if len(expansions) == 0 {
		expansions = [][]string{nil}
	}
	plain := command{
		st: st, name: commandName(call.Words[start].Value), args: call.Words[start+1:], redirs: call.Redirs, inputs: call.Inputs, heredocs: call.Heredocs,
		rest: seg.Rest(ci, start), alone: !seg.piped() && !seg.subshell, shellString: call.shellString, movesShell: movesShell(seg, ci),
		assigns: call.runsWith(), env: call.envFor(len(call.Words)),
	}
	for _, fields := range expansions {
		if len(expansions) > 1 {
			st.checked++
		}
		if st.checked > maxChecks {
			*st.refsCut = true
			break
		}
		c := plain.as(fields)
		if err := c.check(); err != nil {
			return err
		}
	}
	return nil
}

// as is c with its name expanded to fields, one value of a variable: the
// shell splits an unquoted $R into the name and leading args. The parser
// never saw that name, so it read no -c string. With no fields c keeps its
// name.
func (c command) as(fields []string) command {
	if len(fields) > 0 {
		lifted := make([]Word, 0, len(fields)-1+len(c.args))
		for _, f := range fields[1:] {
			lifted = append(lifted, Word{Value: f, Raw: f, literal: true})
		}
		if len(lifted) > 0 {
			c.rest = " " + strings.Join(fields[1:], " ") + c.rest
		}
		c.name, c.args, c.shellString = commandName(fields[0]), append(lifted, c.args...), false
	}
	c.text = c.name + c.rest
	return c
}

// redirects blocks a write to a shell rc file, and asks before a write to
// the overlay or loose into the current directory: a bare name or ./name
// lands in the repo root in a project session. A subdir target
// (docs/report.md) is plausibly a deliverable.
func (st *state) redirects(call Call) error {
	for _, r := range call.Redirs {
		target := r.Target.Value
		// The quote-removed target: the whole-string regex misses >> "$HOME/.zshrc".
		// '$HOME/.zshrc' is a literal name in cwd, not the rc file.
		if !strings.HasPrefix(r.Target.Raw, "'") && guard.IsRCFile(st.cfg, st.home, target) {
			if err := st.h.Block(guard.RCWriteBlock, "rc-redirect"); err != nil {
				return err
			}
		}
		// &1 or &- duplicates or closes an fd; it names no file.
		if !strings.HasPrefix(target, "&") {
			st.askKitSwitch(target)
		}
		st.looseWrite(">", target)
	}
	return nil
}

// readonlyCall is true for a lone `kit <read-only subcommand>` call
// (kitcmd.ReadOnly). Plugins can't ship allow rules, so the hook allows
// them itself; settings deny and ask rules still win over a hook allow. No
// chaining, pipes, redirects, or substitutions that could smuggle in a
// second command: segs, the parse, holds one call, and the text none of
// their openers, since the parser keeps some as text (${x:-=(cmd)}). Every
// expansion is a plain one, as bash runs what ${x:$'a[\x24(cmd)]'} hides.
func readonlyCall(segs []Segment, cmd string) bool {
	if strings.ContainsAny(cmd, ";&|<>`\n") || strings.Contains(cmd, "$(") || strings.Contains(cmd, "=(") {
		return false
	}
	if len(segs) != 1 || len(segs[0].Calls) != 1 || segs[0].subshell {
		return false
	}
	call := segs[0].Calls[0]
	if len(call.Assigns) > 0 || len(call.Words) < 2 || call.Words[0].Value != "kit" || !kitcmd.ReadOnly(call.Words[1].Value) {
		return false
	}
	if slices.ContainsFunc(call.Words, func(w Word) bool { return !plainRefs.MatchString(w.Raw) || subscript.MatchString(w.Raw) }) {
		return false
	}
	return call.Words[1].Value != "git-base" || gitBaseFlagsSafe(call.Words[2:])
}

// plainRefs is text whose every $ starts a $NAME or ${NAME}, and subscript
// one an index follows, which zsh reads as arithmetic.
var (
	plainRefs = regexp.MustCompile(`^(?:[^$]|` + nameRef + `)*$`)
	subscript = regexp.MustCompile(nameRef + `\[`)
)

// statWidths is --stat with its widths and count, which only shape the output.
var statWidths = regexp.MustCompile(`^--stat=\d+(,\d+){0,2}$`)

// gitBaseFlagsSafe is false when `kit git-base` would hand git a flag that can
// write files (--output) or run programs (--ext-diff): only the flags the
// kit's own skills pass, and help, go through without a prompt. Words after
// -- are pathspecs git gets after its own -- (gitbase.Run).
func gitBaseFlagsSafe(words []Word) bool {
	for _, w := range words {
		switch v := w.Value; {
		case v == "--":
			return true
		case !w.literal && !programRef.MatchString(v) && strings.ContainsAny(w.Raw, "*?[{$"):
			// It may expand into a flag: {--output=x,--stat}, ${x:---output=x}.
			return false
		case !strings.HasPrefix(v, "-"):
		case len(v) > 1 && v[1] >= '0' && v[1] <= '9':
		case slices.Contains([]string{"--diff", "--log", "--stat", "--name-only", "--name-status", "--no-merges", "--oneline", "--shortstat", "--help", "-h"}, v),
			statWidths.MatchString(v):
		default:
			return false
		}
	}
	return true
}
