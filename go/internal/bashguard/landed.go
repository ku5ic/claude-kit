package bashguard

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/cache"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/hook"
	"github.com/ku5ic/claude-kit/go/internal/layout"
	"github.com/ku5ic/claude-kit/go/internal/resolve/kittool"
)

// MarkCommits is the PreToolUse step that notes, once a turn, the newest
// entry of HEAD's reflog in each repo a Bash command may commit in, the one
// it runs in and each a git commit of its names. ScanCommits reads what the reflog
// gains. The turn-tree hook clears the marks, so a commit the user makes
// between turns is never charged to Claude.
func MarkCommits(h *hook.Hook) error {
	p := h.Payload
	if p.Err != nil || p.String(hook.KeyToolName) != "Bash" || h.DryRun {
		return nil
	}
	cmd := p.String(hook.KeyInputCommand)
	if fsx.IsFile(cache.ReadOnlyBash(h.Paths.CacheDir(), p.SessionID(), cmd)) {
		return nil
	}
	dirs := []string{resolveDir(h.Home, "/", p.Cwd())}
	segs, _ := parseAll(cmd, h.Shell)
	for _, c := range pinnedCalls(h, cmd, segs).calls {
		if c.sub == "commit" && c.repo != "" {
			dirs = append(dirs, c.repo)
		}
	}
	for _, dir := range dirs {
		mark := commitMark(h, cache.RootKey(dir))
		if mark == "" || fsx.IsFile(mark) {
			continue
		}
		markDir(mark, dir)
	}
	return nil
}

// ScanCommits runs gitleaks on every commit HEAD's reflog gained since
// MarkCommits, or since the last scan, in each repo marked this turn. What
// landed is read from git, so no form of command hides it. A commit only
// checked out, merged, or pulled isn't new. PostToolUse for Bash, and Stop,
// for a command that failed or ran on in the background.
func ScanCommits(h *hook.Hook) error {
	if h.Payload.Err != nil || h.DryRun {
		return nil
	}
	gitleaks, err := kittool.Path("gitleaks")
	pattern := commitMark(h, "*")
	if err != nil || pattern == "" {
		return nil
	}
	marks, _ := filepath.Glob(pattern)
	atStop := h.Payload.String(hook.KeyHookEventName) == "Stop"
	var found, unread []string
	for _, mark := range marks {
		l := landedSince(mark)
		leaky, failed := l.scan(h, gitleaks)
		// Commits gitleaks read none of wait for the next scan, until Stop.
		if l.newest != "" && (len(l.commits) == 0 || len(failed) < len(l.commits) || atStop) {
			saveMark(mark, l.dir, l.newest)
			unread = append(unread, failed...)
		}
		// Two marks may be one repo's, from its top and from a subdirectory.
		if line := l.top + ": " + strings.Join(leaky, ", "); len(leaky) > 0 && !slices.Contains(found, line) {
			found = append(found, line)
		}
	}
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
	return h.Block("gitleaks flagged a secret in a commit this turn made\n"+strings.Join(found, "\n")+"\n"+
		layout.KV("do", "take the secret out of the file, then amend or redo the commit before anything is pushed")+"\n"+
		layout.KV("then", "tell the user, who has to rotate the secret if it's real and was pushed"), "staged-secret")
}

// commitMark is the turn's mark file for the directory whose cache.RootKey
// is key; "" without a session.
func commitMark(h *hook.Hook, key string) string {
	return h.Paths.SessionFile(cache.TurnTree, h.Payload.SessionID(), "commits", key)
}

// markDir saves mark for dir as its reflog is now. A directory the command
// has yet to make takes the repo of the nearest one there is.
func markDir(mark, dir string) {
	at := dir
	for !fsx.IsDir(at) && at != filepath.Dir(at) {
		at = filepath.Dir(at)
	}
	newest := ""
	if entries := reflog(at, 1); len(entries) > 0 {
		newest = entries[0]
	}
	saveMark(mark, dir, newest)
}

// saveMark records in mark a directory and the newest entry of its HEAD
// reflog that needs no scan.
func saveMark(mark, dir, newest string) {
	_ = fsx.WriteAtomic(mark, []byte(dir+"\x00"+newest), 0o600)
}

// fewEntries is how much of a reflog landedSince reads before all of it.
const fewEntries = 20

// moves are the reflog actions that bring in no commit of this turn's own.
// Any other action, a name git doesn't use included, made one.
var moves = []string{"checkout:", "reset:", "merge ", "pull", "clone:", "Branch:",
	"rebase (start)", "rebase (pick)", "rebase (finish)", "rebase (abort)"}

// isMove is whether action is one of moves. A rebase or a pull that goes on
// after a conflict commits what was staged to resolve it.
func isMove(action string) bool {
	return !strings.Contains(action, "(continue)") && slices.ContainsFunc(moves, func(m string) bool { return strings.HasPrefix(action, m) })
}

// landed is the commits made in the repo at top since its mark was saved,
// newest first. dir is the directory marked, and newest the reflog's newest
// entry.
type landed struct {
	dir, top, newest string
	commits          []string
}

// scan is each of l's commits that holds a secret, or the lot when one run
// finds one in them, and each gitleaks can't read. A commit it can't read
// fails that run, so then each gets its own.
func (l landed) scan(h *hook.Hook, gitleaks string) (leaky, failed []string) {
	if len(l.commits) == 0 {
		return nil, nil
	}
	leak, ran := leaks(h, gitleaks, "", l.logOpts(l.commits), l.top)
	switch {
	case leak:
		return l.commits, nil
	case ran:
		return nil, nil
	case len(l.commits) == 1:
		return nil, l.commits
	}
	for _, sha := range l.commits {
		one := []string{sha}
		if leak, ran := leaks(h, gitleaks, "", l.logOpts(one), l.top); leak {
			leaky = append(leaky, sha)
		} else if !ran {
			failed = append(failed, sha)
		}
	}
	return leaky, failed
}

// landedSince is what landed since mark was saved. Every commit is new in a
// repo made since, whose reflog lacks the entry the mark holds.
func landedSince(mark string) landed {
	data, _ := os.ReadFile(mark)
	dir, newest, ok := strings.Cut(string(data), "\x00")
	if !ok {
		return landed{}
	}
	entries := reflog(dir, fewEntries)
	at := slices.Index(entries, newest)
	if at < 0 && len(entries) == fewEntries {
		entries = reflog(dir, -1)
		at = slices.Index(entries, newest)
	}
	if at >= 0 {
		entries = entries[:at]
	}
	if len(entries) == 0 {
		return landed{}
	}
	l := landed{dir: dir, top: cmp.Or(git.Toplevel(dir), dir), newest: entries[0]}
	for _, entry := range entries {
		sha, rest, _ := strings.Cut(entry, " ")
		_, action, _ := strings.Cut(rest, " ")
		if !isMove(action) && !slices.Contains(l.commits, sha) {
			l.commits = append(l.commits, sha)
		}
	}
	return l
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

// reflog is the newest n entries, all for -1, of HEAD's reflog in the repo
// holding dir, each its commit, time, and action; none outside any or before
// the first commit.
func reflog(dir string, n int) []string {
	entries, _ := git.Lines(dir, "log", "--walk-reflogs", "--date=unix", "--format=%H %gd %gs", "-n", strconv.Itoa(n), "HEAD")
	return entries
}
