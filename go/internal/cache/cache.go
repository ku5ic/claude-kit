// Package cache is the kit's state dirs under <kit home>/cache: what each
// holds and how long a file there lives unmodified. SessionStart prunes
// them silently; scratch-rotate prunes and reports.
package cache

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
)

// The state dirs, by name.
const (
	SkillsLoaded = "skills-loaded"
	RulesLoaded  = "rules-loaded"
	SkillsNudged = "skills-nudged"
	RulesNoted   = "rules-noted"
	ADRNudged    = "adr-nudged"
	FileSkills   = "file-skills"
	PlanActive   = "plan-active"
	PlanCritic   = "plan-critic"
	PlanTicks    = "plan-ticks"
	Statusline   = "statusline"
	ReplyLimit   = "reply-limit"
	Slop         = "slop"
	Claims       = "claims"
	Cites        = "cites"
	Size         = "size"
	Compress     = "compress"
	Stack        = "stack"
	StopReports  = "stop-reports"
	StopRead     = "stop-read"
	ReviewReport = "review-report"
	TurnTree     = "turn-tree"
	Tokens       = "tokens"
	Packages     = "packages"
	Guard        = "guard"
	Enforce      = "enforce"
	FailOpen     = "fail-open"
	Cooldown     = "cooldown"
	SessionStart = "session-start"
	Base         = "base"
	Marks        = "marks"
	Indexes      = "indexes"
)

// Dir is one state dir: its name, what a file or folder in it is, and the
// days one lives unmodified.
type Dir struct {
	Name, What string
	Days       int
}

// Forever is the Days of a state dir only the user empties.
const Forever = math.MaxInt

// Dirs is every state dir the kit writes; one missing here is never pruned.
// Per-session markers last a day; a stack report is rebuilt cheaply when
// pruned, so it lasts until a project goes unused for a month. A base tree
// is a copy of the project, so it lasts a week.
var Dirs = []Dir{
	{SkillsLoaded, "skill-loaded marker(s)", 1},
	{RulesLoaded, "rules-gate marker(s)", 1},
	{SkillsNudged, "skill-nudged marker(s)", 1},
	{RulesNoted, "rule note marker(s)", 1},
	{ADRNudged, "ADR-nudged marker(s)", 1},
	{FileSkills, "file-skills cache(s)", 1},
	{PlanActive, "plan-active marker(s)", 1},
	{PlanCritic, "plan-critic marker(s)", 1},
	{PlanTicks, "plan step snapshot list(s)", 1},
	{Statusline, "statusline cache(s)", 1},
	{ReplyLimit, "reply-limit marker(s)", 1},
	{Slop, "unslop marker(s)", 1},
	{Claims, "claim-check marker(s)", 1},
	{Cites, "citation-check marker(s)", 1},
	{Size, "size-check marker(s)", 1},
	{Compress, "reading-check record(s)", 1},
	{Stack, "stack report(s)", 30},
	{Tokens, "design token index(es)", 30},
	{Packages, "found package list(s)", 1},
	{StopReports, "stop-checks and per-edit report(s)", 1},
	{StopRead, "Stop transcript read position(s)", 1},
	{ReviewReport, "review-report block marker(s)", 1},
	{TurnTree, "turn-start work tree snapshot(s)", 1},
	{Guard, "verifier and classifier run marker(s)", 1},
	{Enforce, "gap-fill verdict file(s)", 30},
	{Marks, "gate mark file(s)", Forever},
	{FailOpen, "fail-open notice marker(s)", 1},
	{Cooldown, "failed claude run cooldown file(s)", 1},
	{SessionStart, "session start folder(s)", 30},
	{Base, "git base tree(s) and check output(s)", 7},
	{Indexes, "work tree snapshot index(es)", 1},
}

// RootKey names a project's files in a state dir: its root hashed, so
// same-named projects elsewhere on disk can't collide.
func RootKey(root string) string {
	sum := sha256.Sum256([]byte(root))
	return hex.EncodeToString(sum[:])[:8]
}

// SessionPath is <cacheDir>/<kind>/<session>[-<part>...]: one session's
// file. "" for an empty session ID, or a session ID or part holding a path
// separator, which would land outside kind's dir: a part can come from a
// payload, as a tool name or an agent id does.
func SessionPath(cacheDir, kind, session string, parts ...string) string {
	if session == "" || slices.ContainsFunc(append([]string{session}, parts...), func(s string) bool { return strings.ContainsAny(s, `/\`) }) {
		return ""
	}
	return filepath.Join(cacheDir, kind, strings.Join(append([]string{session}, parts...), "-"))
}

// ReadOnlyBash is the marker the bash guard leaves for a session's command
// that only reads, so bash-edits can skip its work-tree snapshots: the
// command hashed, since both hooks see it and nothing else in common.
func ReadOnlyBash(cacheDir, session, command string) string {
	sum := sha256.Sum256([]byte(command))
	return SessionPath(cacheDir, Guard, session, "reads", hex.EncodeToString(sum[:])[:16])
}

// StopReport is where stop-checks keeps its last report for the repo at
// root, for kit explain stop.
func StopReport(cacheDir, root string) string {
	return filepath.Join(cacheDir, StopReports, RootKey(root))
}

// FullGateTree is where review-checks keeps the work tree snapshot its last
// full gate checked for the repo at root, so stop-checks skips that tree.
func FullGateTree(cacheDir, root string) string {
	return filepath.Join(cacheDir, StopReports, RootKey(root)+".full")
}

// StopPassTree is where stop-checks keeps the tree and gates of its last
// clean pass for the repo at root, so the same checks on that tree are
// skipped.
func StopPassTree(cacheDir, root string) string {
	return filepath.Join(cacheDir, StopReports, RootKey(root)+".pass")
}

// EditReport is where format-dispatch keeps its last report for the repo
// at root, for kit explain stop.
func EditReport(cacheDir, root string) string {
	return filepath.Join(cacheDir, StopReports, RootKey(root)+".edit")
}

// Older reports whether t is more than days whole days before now: the one
// expiry rule for state, scratch, worktrees, restore points, and gap-fill
// answers.
func Older(t time.Time, days int, now time.Time) bool {
	// Compared in days: that many hours overflow a Duration past 106,751.
	return now.Sub(t).Hours()/24 > float64(days)
}

// BaseTree is where a failed check's git base, the commit sha, is unpacked.
// The files beside it share its name.
func BaseTree(cacheDir, sha string) string { return filepath.Join(cacheDir, Base, sha) }

// Expired is every regular file and folder in dir Older than days, by its
// own time, the files first: a folder's marker file goes before it, so a
// prune that's killed leaves no marker for half a folder.
func Expired(dir string, days int, now time.Time) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var files, folders []string
	for _, e := range entries {
		info, err := e.Info()
		if err != nil || !Older(info.ModTime(), days, now) {
			continue
		}
		switch path := filepath.Join(dir, e.Name()); {
		case info.IsDir():
			folders = append(folders, path)
		case info.Mode().IsRegular():
			files = append(files, path)
		}
	}
	return append(files, folders...)
}

// Lock takes an exclusive lock on path, created with its directory if
// missing, waiting until ctx ends. unlock releases it.
func Lock(ctx context.Context, path string) (unlock func(), err error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	for {
		err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			return func() { _ = f.Close() }, nil // closing the file unlocks it
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) {
			_ = f.Close()
			return nil, err
		}
		select {
		case <-ctx.Done():
			_ = f.Close()
			return nil, ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
}

// Prune deletes what's expired in every state dir under cacheDir.
func Prune(cacheDir string, now time.Time) {
	for _, d := range Dirs {
		for _, path := range Expired(filepath.Join(cacheDir, d.Name), d.Days, now) {
			_ = os.RemoveAll(path)
		}
	}
}
