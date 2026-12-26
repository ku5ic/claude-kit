package bashguard

import (
	"cmp"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/cache"
	"github.com/ku5ic/claude-kit/go/internal/classify"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/hook"
	"github.com/ku5ic/claude-kit/go/internal/layout"
	"github.com/ku5ic/claude-kit/go/internal/proc"
	"github.com/ku5ic/claude-kit/go/internal/resolve/kittool"
)

// MarkCommits is the PreToolUse step that notes, once a turn, the newest
// entry of HEAD's reflog in each repo a Bash command may commit in, the one
// it runs in and each its git calls name, since a cherry-pick, am, revert,
// or rebase commits as git commit does. ScanCommits reads what the reflog
// gains. The turn-tree hook clears the marks, so a commit the user makes
// between turns is never charged to Claude.
func MarkCommits(h *hook.Hook) error {
	markCommits(h, func(cmd string) []string {
		segs, _ := parseAll(cmd, h.Shell)
		var dirs []string
		for _, c := range pinnedCalls(h, cmd, segs).calls {
			if c.repo != "" {
				dirs = append(dirs, c.repo)
			}
		}
		return dirs
	})
	return nil
}

// MarkLate is MarkCommits for a command the guards ran out of time on. It
// never parses the command, since that may be what took the time.
func MarkLate(h *hook.Hook) {
	markCommits(h, func(cmd string) []string { return textDirs(cmd, h.Home, h.Payload.Cwd()) })
}

// markCommits marks the repo h's command runs in and each of named, the
// directories its git calls name.
func markCommits(h *hook.Hook, named func(cmd string) []string) {
	p := h.Payload
	if p.Err != nil || p.String(hook.KeyToolName) != "Bash" || h.DryRun || markedReadOnly(h) {
		return
	}
	dirs := append([]string{resolveDir(h.Home, "/", p.Cwd())}, named(p.String(hook.KeyInputCommand))...)
	slices.Sort(dirs[1:]) // the repo it runs in stays first, for a mark cut short
	dirs = slices.Compact(dirs)
	for _, dir := range dirs {
		mark := commitMark(h, cache.RootKey(dir))
		if mark == "" || fsx.IsFile(mark) {
			continue
		}
		markDir(mark, dir, dirs)
	}
}

// textWord and textGap are a shell word and the space before one, as text.
const (
	textWord = `(?:[^\s"'\\;&|<>()]|\\.|"(?:[^"\\]|\\.)*"|'[^']*')+`
	textGap  = `(?:[ \t]|\\\n)+`
)

var (
	// movesText is git and the options before its subcommand, or a cd or pushd
	// with its options and folder.
	movesText = regexp.MustCompile(`\bgit(?:` + textGap + `(?:-[Cc]` + textGap + textWord + `|-` + textWord + `))+` +
		`|\b(?:cd|pushd)(?:` + textGap + `-` + textWord + `)*` + textGap + textWord)
	textWords = regexp.MustCompile(textWord)
	// quoting is each quoted part of a word, its text in a group.
	quoting = regexp.MustCompile(`'([^']*)'|"((?:[^"\\]|\\.)*)"|\\(.)`)
)

// textDirs is each directory a git -C, a cd, or a pushd in cmd names, run from
// cwd, read from the text alone. One an expansion other than ~ or $HOME names is
// left out. Text doesn't show where a subshell ends, so a name is read from the
// last cd's folder, or from cwd when only that has it.
func textDirs(cmd, home, cwd string) []string {
	var dirs []string
	at := cwd
	for _, call := range movesText.FindAllString(cmd, -1) {
		words := textWords.FindAllString(call, -1)
		for i, w := range words {
			words[i] = quoting.ReplaceAllString(w, "$1$2$3")
		}
		isGit := words[0] == "git"
		name := words[len(words)-1]
		if isGit {
			_, _, name = classify.GitSubcommand(words[1:])
		}
		if name == "" || strings.HasPrefix(name, "-") {
			continue
		}
		dir, fromCwd := resolveDir(home, at, name), resolveDir(home, cwd, name)
		if !fsx.IsDir(dir) && (fsx.IsDir(fromCwd) || slices.Contains(dirs, fromCwd)) {
			dir = fromCwd
		}
		if strings.ContainsAny(dir, "$`") {
			continue
		}
		dirs = append(dirs, dir)
		if !isGit {
			at = dir
		}
	}
	return dirs
}

// markedReadOnly is whether the bash guard marked h's command as one that
// only reads.
func markedReadOnly(h *hook.Hook) bool {
	return fsx.IsFile(cache.ReadOnlyBash(h.Paths.CacheDir(), h.Payload.SessionID(), h.Payload.String(hook.KeyInputCommand)))
}

// ScanCommits runs gitleaks on every commit HEAD's reflog gained since
// MarkCommits, or since the last scan, in each repo marked this turn. What
// landed is read from git, so no form of command hides it. A commit only
// checked out or merged from history already there isn't new, and a pulled
// one is. PostToolUse for Bash, and Stop, for a command that failed or ran
// on in the background. A command that only reads is skipped, so a commit
// made in the background during one waits for the next scan.
func ScanCommits(h *hook.Hook) error {
	return scanCommits(h, scanDeadline(time.Now(), git.Deadline()))
}

// scanCommits is ScanCommits, starting no gitleaks run past deadline.
func scanCommits(h *hook.Hook, deadline time.Time) error {
	atStop := h.Payload.String(hook.KeyHookEventName) == "Stop"
	if h.Payload.Err != nil || h.DryRun || !atStop && markedReadOnly(h) {
		return nil
	}
	gitleaks, err := kittool.Path("gitleaks")
	pattern := commitMark(h, "*")
	if err != nil || pattern == "" {
		return nil
	}
	marks, _ := filepath.Glob(pattern)
	var found, unread []string
	var saves []func()
	for _, mark := range marks {
		l := landedSince(mark)
		leaky, failed, skipped, done := l.read(h, gitleaks, deadline, atStop)
		if done {
			saves = append(saves, func() { saveMark(mark, l.dir, l.newest, l.known, skipped) })
			unread = append(unread, failed...)
		}
		// Two marks may be one repo's, from its top and from a subdirectory.
		if line := l.top + ": " + strings.Join(leaky, ", "); len(leaky) > 0 && !slices.Contains(found, line) {
			found = append(found, line)
		}
	}
	// A mark moves on only once what it found is ready to report, so a
	// hook killed before then leaves its commits to the next scan.
	for _, save := range saves {
		save()
	}
	return reportLanded(h, found, unread)
}

// reportLanded blocks on found, a line for each repo with the commits that
// hold a secret, and names unread, the commits gitleaks couldn't scan.
func reportLanded(h *hook.Hook, found, unread []string) error {
	missed := "gitleaks couldn't scan " + strings.Join(unread, ", ") + ", so check it by hand"
	if len(found) == 0 {
		if len(unread) > 0 {
			h.Notify("kit scan-commits: " + missed)
		}
		return nil
	}
	if len(unread) > 0 {
		found = append(found, missed)
	}
	return h.Block("gitleaks flagged a secret in a commit this turn made or brought in\n"+strings.Join(found, "\n")+"\n"+
		layout.KV("do", "if this turn made the commit, take the secret out of the file, then amend or redo the commit before anything is pushed")+"\n"+
		layout.KV("else", "leave a commit someone else made as it is, such as one a pull brought in")+"\n"+
		layout.KV("then", "tell the user, who has to rotate the secret if it's real and was pushed"), "staged-secret")
}

// commitMark is the turn's mark file for the directory whose cache.RootKey
// is key; "" without a session.
func commitMark(h *hook.Hook, key string) string {
	return h.Paths.SessionFile(cache.TurnTree, h.Payload.SessionID(), "commits", key)
}

// markDir saves mark for dir as its reflog and refs are now. A directory
// the command has yet to make takes the repo of the nearest one there is,
// and with none, the refs of every repo in dirs, the command's own: a new
// worktree of one starts from its history.
func markDir(mark, dir string, dirs []string) {
	at := dir
	for !fsx.IsDir(at) && at != filepath.Dir(at) {
		at = filepath.Dir(at)
	}
	newest := ""
	if entries := reflog(at, 1); len(entries) > 0 {
		newest = entries[0]
	}
	known := tips(at)
	if len(known) == 0 {
		for _, d := range dirs {
			known = append(known, tips(d)...)
		}
	}
	saveMark(mark, dir, newest, known, nil)
}

// tips is each commit a ref or HEAD holds in the repo at dir, HEAD's own
// for when it's detached.
func tips(dir string) []string {
	shas, _ := git.Lines(dir, "show-ref", "--head", "--hash")
	return shas
}

// saveMark records in mark a directory, the newest entry of its HEAD reflog
// that needs no scan, known, commits whose history needs none either (the
// tips at the mark, and what each scan since has read), and pending, commits
// a scan's budget left for the next.
func saveMark(mark, dir, newest string, known, pending []string) {
	_ = fsx.WriteAtomic(mark, []byte(strings.Join([]string{dir, newest, strings.Join(known, "\n"), strings.Join(pending, "\n")}, "\x00")), 0o600)
}

// scanBudget is how long one scan spends in gitleaks before it leaves the
// rest for the next one: well under the 300-second timeout of the
// PostToolUse hook it shares with bash-edits.
const scanBudget = 120 * time.Second

// scanDeadline is when a scan begun at now starts no more gitleaks runs: at
// the end of its budget, or one run short of hookEnd, the hook's own end,
// when that comes first, so the hook is never killed before it reports.
func scanDeadline(now, hookEnd time.Time) time.Time {
	end := now.Add(scanBudget)
	if !hookEnd.IsZero() && hookEnd.Add(-proc.Quick).Before(end) {
		return hookEnd.Add(-proc.Quick)
	}
	return end
}

// fewEntries is how much of a reflog entriesSince reads before all of it.
const fewEntries = 20

// moves are the reflog actions that make no commit of their own, only bring
// in what their target holds. Any other action, a name git doesn't use
// included, made a commit.
var moves = []string{"checkout:", "reset:", "merge ", "pull", "clone:", "Branch:",
	"rebase (start)", "rebase (pick)", "rebase (finish)", "rebase (abort)"}

// isMove is whether action is one of moves. A rebase or a pull that goes on
// after a conflict commits what was staged to resolve it.
func isMove(action string) bool {
	return !strings.Contains(action, "(continue)") && slices.ContainsFunc(moves, func(m string) bool { return strings.HasPrefix(action, m) })
}

// landed is the commits that reached HEAD in the repo at top since its mark
// was saved. dir is the directory marked, newest the reflog's newest entry,
// "" when nothing landed, and known the mark's known commits plus these. err
// is why git couldn't list them.
type landed struct {
	dir, top, newest string
	commits, known   []string
	err              error
}

// read is scan's answer and whether the mark can move past l. Commits
// gitleaks read none of, or git couldn't list, wait for the next scan until
// Stop, which names them.
func (l landed) read(h *hook.Hook, gitleaks string, deadline time.Time, atStop bool) (leaky, failed, skipped []string, done bool) {
	switch {
	case l.newest == "":
		return nil, nil, nil, false
	case l.err != nil:
		return nil, []string{"what landed in " + l.top}, nil, atStop
	}
	leaky, failed, skipped = l.scan(h, gitleaks, deadline)
	if atStop {
		return leaky, append(failed, skipped...), nil, true
	}
	return leaky, failed, skipped, len(l.commits) == 0 || len(failed)+len(skipped) < len(l.commits)
}

// scan is each of l's commits that holds a secret, each gitleaks can't read,
// and each it had no time for before deadline.
func (l landed) scan(h *hook.Hook, gitleaks string, deadline time.Time) (leaky, failed, skipped []string) {
	for chunk := range slices.Chunk(l.commits, scanChunk) {
		if time.Now().After(deadline) {
			skipped = append(skipped, chunk...)
			continue
		}
		chunkLeaky, chunkFailed, chunkSkipped := l.scanSome(h, gitleaks, chunk, deadline)
		leaky, failed, skipped = append(leaky, chunkLeaky...), append(failed, chunkFailed...), append(skipped, chunkSkipped...)
	}
	return leaky, failed, skipped
}

// scanChunk is how many commits one gitleaks run reads, so a run of a big
// pull fits its timeout and its argument list.
const scanChunk = 50

// scanSome is scan of commits: all in one run, then each alone when that run
// finds a secret or fails, since it names no commit. When the run found one,
// those left at deadline count as leaky, and so do all of them when none
// leaks alone, so a known leak still blocks. A partial clone may fetch here:
// gitleaks exits 0 when a pulled blob is missing, which would hide its leak.
func (l landed) scanSome(h *hook.Hook, gitleaks string, commits []string, deadline time.Time) (leaky, failed, skipped []string) {
	leak, ran := leaks(h, gitleaks, l.top, "", l.logOpts(commits))
	switch {
	case ran && !leak:
		return nil, nil, nil
	case len(commits) == 1 && leak:
		return commits, nil, nil
	case len(commits) == 1:
		return nil, commits, nil
	}
	for i, sha := range commits {
		if time.Now().After(deadline) {
			if leak {
				return append(leaky, commits[i:]...), failed, nil
			}
			return leaky, failed, commits[i:]
		}
		if holds, ran := leaks(h, gitleaks, l.top, "", l.logOpts([]string{sha})); holds {
			leaky = append(leaky, sha)
		} else if !ran {
			failed = append(failed, sha)
		}
	}
	if leak && len(leaky) == 0 {
		return commits, nil, nil
	}
	return leaky, failed, nil
}

// landedSince is what landed since mark was saved. Every commit is new in a
// repo made since, whose reflog lacks the entry the mark holds, apart from
// what a clone started with.
func landedSince(mark string) landed {
	data, _ := os.ReadFile(mark)
	parts := strings.SplitN(string(data), "\x00", 4)
	if len(parts) < 4 {
		return landed{}
	}
	dir, newest, known, pending := parts[0], parts[1], strings.Fields(parts[2]), strings.Fields(parts[3])
	entries, whole := entriesSince(dir, newest)
	if len(entries) == 0 && len(pending) == 0 {
		return landed{}
	}
	l := landed{dir: dir, top: cmp.Or(git.Toplevel(dir), dir), newest: newest}
	if len(entries) > 0 {
		l.newest = entries[0]
	}
	var heads, picked []string
	made := map[string]bool{}
	for i, entry := range entries {
		sha, rest, _ := strings.Cut(entry, " ")
		_, action, _ := strings.Cut(rest, " ")
		// Only a repo's very first entry can be its clone.
		if whole && i == len(entries)-1 && strings.HasPrefix(action, "clone: from ") {
			known = append(known, sha)
		}
		if strings.Contains(action, "(pick)") {
			picked = append(picked, sha)
		}
		heads = append(heads, sha)
		made[sha] = made[sha] || !isMove(action)
	}
	l.known = slices.Concat(known, heads)
	brought, err := newCommits(l.top, heads, known)
	if err != nil {
		l.err = err
		return l
	}
	old := replayed(l.top, picked, known)
	brought = slices.DeleteFunc(brought, func(sha string) bool { return old[sha] })
	// What the turn's own entries made goes first, then what an earlier
	// budget left, so a scan whose budget runs out leaves commits a move
	// brought in.
	own := slices.DeleteFunc(slices.Clone(brought), func(sha string) bool { return !made[sha] })
	brought = slices.DeleteFunc(brought, func(sha string) bool { return made[sha] })
	l.commits = slices.Concat(own, pending, brought)
	return l
}

// newCommits is the commits heads hold that none of known does.
func newCommits(top string, heads, known []string) ([]string, error) {
	if len(heads) == 0 {
		return nil, nil
	}
	revs := slices.Clone(heads)
	for _, k := range known {
		revs = append(revs, "^"+k)
	}
	return revList(top, revs)
}

// replayed is which commits up to picked, the ones a rebase picked, make
// the same change as one known holds: a rebase gives an old commit a new
// SHA. When git can't say, none are, so the scan reads them all.
func replayed(top string, picked, known []string) map[string]bool {
	if len(picked) == 0 {
		return nil
	}
	var ranges []string
	for _, k := range known {
		for _, p := range picked {
			ranges = append(ranges, k+"..."+p)
		}
	}
	marked, _ := revList(top, ranges, "--cherry")
	old := map[string]bool{}
	for _, line := range marked {
		if sha, same := strings.CutPrefix(line, "="); same {
			old[sha] = true
		}
	}
	return old
}

// revList is git rev-list with options, of revs, given on stdin since there
// may be more than an argument list holds.
func revList(top string, revs []string, options ...string) ([]string, error) {
	list := git.Command(top, append([]string{"rev-list", "--ignore-missing", "--stdin"}, options...)...)
	list.Stdin = strings.NewReader(strings.Join(revs, "\n") + "\n")
	out, err := list.Output()
	return strings.Fields(string(out)), err
}

// logOpts is the git log options that show gitleaks commits. git shows
// nothing for a merge unless asked, and --remerge-diff, git 2.35's, shows
// only what the merge itself added.
func (l landed) logOpts(commits []string) string {
	opts := "--log-opts=--no-walk "
	merges, _ := git.Lines(l.top, append([]string{"rev-list", "--no-walk", "--min-parents=2"}, commits...)...)
	if len(merges) > 0 {
		opts += "--remerge-diff "
	}
	return opts + strings.Join(commits, " ")
}

// entriesSince is each entry of dir's reflog newer than newest. With none
// equal to newest it's all of them, and whole is true.
func entriesSince(dir, newest string) (entries []string, whole bool) {
	entries = reflog(dir, fewEntries)
	at := slices.Index(entries, newest)
	if at < 0 && len(entries) == fewEntries {
		entries = reflog(dir, -1)
		at = slices.Index(entries, newest)
	}
	if at >= 0 {
		return entries[:at], false
	}
	return entries, true
}

// reflog is the newest n entries, all for -1, of HEAD's reflog in the repo
// holding dir, each its commit, time, and action; none outside any or before
// the first commit.
func reflog(dir string, n int) []string {
	entries, _ := git.ReadLines(dir, "log", "--walk-reflogs", "--date=unix", "--format=%H %gd %gs", "-n", strconv.Itoa(n), "HEAD")
	return entries
}
