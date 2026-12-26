// Package hooks implements each Claude Code hook as a hook.Check.
package hooks

import (
	"bytes"
	"cmp"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/cache"
	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/guard"
	"github.com/ku5ic/claude-kit/go/internal/hook"
	"github.com/ku5ic/claude-kit/go/internal/kitlog"
	"github.com/ku5ic/claude-kit/go/internal/layout"
	"github.com/ku5ic/claude-kit/go/internal/project"
	"github.com/ku5ic/claude-kit/go/internal/sources"
	"github.com/ku5ic/claude-kit/go/internal/stackctx"
)

var ciWorkflows = regexp.MustCompile(`\.github/workflows/.*\.ya?ml$`)

// GuardEdit blocks reads and writes of credential files and writes to other
// risky paths, regardless of permission rules. Plugins can't ship
// settings.json deny rules, so for a plugin install this is the only
// credential-read protection. PreToolUse for Read, Grep, Edit, Write,
// MultiEdit.
func GuardEdit(h *hook.Hook) error {
	if h.Payload.Err != nil {
		return h.Payload.Err
	}
	// Without kit.yml nothing is configured: nothing matches, every check fails open.
	cfg := cmp.Or(h.Config(), &config.Config{})
	tool := h.Payload.String(hook.KeyToolName)
	if tool == "Grep" {
		return guardSearch(h, cfg)
	}
	path := h.Payload.FilePath()
	if path == "" {
		return nil
	}
	return guardPath(h, cfg, tool, path, tool == "Read")
}

// GuardWrites gives each path a Bash command writes the path rules an Edit
// gets. bashguard finds the paths; the two meet in cmd/kit.
func GuardWrites(h *hook.Hook, paths []string) error {
	cfg := cmp.Or(h.Config(), &config.Config{})
	for _, p := range paths {
		if err := guardPath(h, cfg, "Bash", p, false); err != nil {
			return err
		}
	}
	return nil
}

// guardPath is guard-edit's rules for one path tool reads, or else writes:
// a credential file outside scratch blocks either way, and a write to a lockfile, .git, an
// rc file, a CI workflow, or a kit switch blocks or asks.
func guardPath(h *hook.Hook, cfg *config.Config, tool, path string, reading bool) error {
	h.SetContext(layout.KV("path", path))
	if guard.SensitiveOutsideScratch(cfg, h.Paths, h.Home, path) {
		reason, rule := "writing a credential or key file is not permitted", "sensitive-write"
		if reading {
			reason, rule = guard.ReadBlock, "sensitive-read"
		}
		if err := h.Block(reason, rule); err != nil {
			return err
		}
	}

	if reading {
		return nil
	}
	return guardWrite(h, cfg, tool, path)
}

// guardWrite is guardPath's rules for a write, by any name of path's file: a
// lockfile, .git, or an rc file blocks, and a CI workflow, a gate config, a
// kit switch, or a new report at the repo root asks.
func guardWrite(h *hook.Hook, cfg *config.Config, tool, path string) error {
	names := fsx.Names(path)
	if slices.ContainsFunc(names, func(name string) bool { return guard.IsGuardedLockfile(cfg, name) }) && !h.Paths.InScratch(path, true) {
		if err := h.Block("lockfile edit\n"+layout.KV("do", "use the package manager"), "lockfile-edit"); err != nil {
			return err
		}
	}
	if guard.InGitDir(names) {
		if err := h.Block(guard.GitDirBlock, "git-dir-edit"); err != nil {
			return err
		}
	}
	if guard.IsRCFile(cfg, h.Home, path) {
		if err := h.Block(guard.RCWriteBlock, "rc-edit"); err != nil {
			return err
		}
	}
	askWrite(h, cfg, tool, path, names)
	return nil
}

// askWrite asks before a write to path, known by names, that changes what
// runs (a CI workflow, a gate's config), names a kit switch, or drops a new
// report at the repo root.
func askWrite(h *hook.Hook, cfg *config.Config, tool, path string, names []string) {
	if guard.AnyMatches(ciWorkflows, names) {
		h.Ask("this is a CI workflow, which changes what runs on every push; confirm the change", "ci-workflow")
	} else if tasks := gateTasks(h, cfg, path); len(tasks) > 0 {
		h.Ask("this edit changes what kit's gates run at Stop and in the full gate, with no permission prompt: "+strings.Join(tasks, ", ")+"; confirm the change", "gate-config")
	}
	if what := guard.KitSwitch(h.Paths, h.Payload.Cwd(), path); what != "" {
		h.Ask(guard.KitSwitchAsk(what), "kit-switch")
	}
	if tool == "Write" && newRootArtifact(cfg, path) {
		h.Ask("a new "+filepath.Base(path)+" at the repo root; skills/kit-rules/reference/tooling.md section 3 puts a report at the path `kit scratch-dir <kind> <slug>` prints, and a log in the session's scratchpad. Confirm only if it belongs in the repo", "root-artifact")
	}
}

// guardSearch blocks a Grep that can read a credential file. Its root is
// tool_input.path, else cwd, which is also what a relative path joins. Only
// a path given blocks for a "~/" entry under it: a pathless Grep in ~ is the
// common case, not a reach for ~/.ssh.
func guardSearch(h *hook.Hook, cfg *config.Config) error {
	root := searchRoot(h)
	glob := h.Payload.String(hook.KeyInputGlob)
	h.SetContext(layout.KV("path", root) + "\n" + layout.KV("glob", glob))
	if guard.SearchFindsSensitive(cfg, h.Paths, h.Home, root, glob, h.Payload.String(hook.KeyInputPath) != "") {
		return h.Block("searching a credential or key file is not permitted", "sensitive-read")
	}
	// With a glob that matches every basename, a loose .env or *.pem under
	// root is searched. Inside the project, where Grep needs no prompt,
	// exclude them; the allow keeps auto mode from denying the rewrite.
	// Outside, the gap stays, and a payload with no tool_input has nothing
	// to rewrite.
	input := h.Payload.Object(hook.KeyToolInput)
	if excluded, ok := withExclusion(glob, guard.SensitiveExclusion(cfg)); ok && root != "" && input != nil {
		if top, anchored := project.Root(h.Payload.Cwd()); anchored && fsx.Within(top, fsx.PhysicalPath(filepath.Clean(root))) {
			input = maps.Clone(input)
			input["glob"] = excluded
			h.UpdateInput(input)
			h.Allow(guard.ExcludedAllow("a Grep"))
		}
	}
	return nil
}

// withExclusion is glob with exclude ("!{.env,*.pem}") applied, and
// whether glob matched a credential basename that needs it: no glob, one
// of only * and /, or a brace alternative of them stands for exclude; a
// negative glob gets exclude's entries beside its own alternatives.
func withExclusion(glob, exclude string) (string, bool) {
	entries, ok := strings.CutPrefix(exclude, "!{")
	if !ok {
		return "", false
	}
	entries = strings.TrimSuffix(entries, "}")
	if negated, ok := strings.CutPrefix(glob, "!"); ok {
		own, ok := alternatives(negated)
		return "!{" + strings.Join(own, ",") + "," + entries + "}", ok && negated != ""
	}
	matchesAll := func(g string) bool { return strings.Trim(g, "*/") == "" }
	if alternatives, ok := strings.CutPrefix(glob, "{"); ok {
		return exclude, slices.ContainsFunc(strings.Split(strings.TrimSuffix(alternatives, "}"), ","), matchesAll)
	}
	return exclude, matchesAll(glob)
}

// alternatives is glob with its brace groups expanded, so they can share
// one {...} with other entries: *.{js,ts} is *.js and *.ts. A nested group,
// a stray brace, or a comma outside a group isn't expanded: ok is false.
func alternatives(glob string) (out []string, ok bool) {
	open := strings.IndexByte(glob, '{')
	if open < 0 {
		return []string{glob}, !strings.ContainsAny(glob, "},")
	}
	end := strings.IndexByte(glob[open:], '}') + open
	if end < open || strings.ContainsAny(glob[:open], "},") || strings.Contains(glob[open+1:end], "{") {
		return nil, false
	}
	rests, ok := alternatives(glob[end+1:])
	if !ok {
		return nil, false
	}
	for alt := range strings.SplitSeq(glob[open+1:end], ",") {
		for _, rest := range rests {
			out = append(out, glob[:open]+alt+rest)
		}
	}
	return out, true
}

// searchRoot is where a Grep searches: tool_input.path, else cwd, which is
// also what a relative path joins.
func searchRoot(h *hook.Hook) string {
	cwd := h.Payload.Cwd()
	root := guard.ExpandHome(h.Home, cmp.Or(h.Payload.String(hook.KeyInputPath), cwd))
	if root != "" && !filepath.IsAbs(root) {
		root = filepath.Join(cwd, root)
	}
	return root
}

// newRootArtifact is true for a file that doesn't exist yet, directly in a
// repo's toplevel, with a root_artifact_exts extension.
func newRootArtifact(cfg *config.Config, path string) bool {
	ext := strings.TrimPrefix(filepath.Ext(path), ".")
	if !slices.Contains(cfg.RootArtifactExts, ext) || fsx.IsFile(path) {
		return false
	}
	dir := fsx.PhysicalPath(filepath.Dir(path))
	return dir == git.Toplevel(dir)
}

// gateTasks is each task, as "file: name", that this edit of path adds to
// a file the gates read, or gives another command. A Bash write has no
// content to compare, so it names none.
func gateTasks(h *hook.Hook, cfg *config.Config, path string) []string {
	if h.Payload.String(hook.KeyToolName) == "Bash" {
		return nil // before git.Toplevel, which can start git for each path
	}
	dir := fsx.PhysicalPath(filepath.Dir(path))
	root := git.Toplevel(dir)
	if root == "" {
		return nil
	}
	rel, err := filepath.Rel(root, filepath.Join(dir, filepath.Base(path)))
	if err != nil {
		return nil
	}
	rel = fsx.OnDisk(root, rel)
	manifest := gateFile(rel)
	if manifest == "" {
		return nil
	}
	before, after, ok := written(h.Payload, path)
	if !ok {
		return nil
	}
	var out []string
	for _, name := range sources.ChangedTasks(cfg, manifest, before, after) {
		out = append(out, filepath.ToSlash(rel)+": "+name)
	}
	return out
}

// gateFile is rel as the gates spell a file they read, "" for one they don't.
// Where the disk folds case they open a makefile, or a MAKEFILE, as Makefile,
// the first spelling they try.
func gateFile(rel string) string {
	folded := guard.FoldCase(rel)
	for _, provider := range sources.TaskProviders {
		for _, manifest := range provider.Manifests {
			if dir, ok := strings.CutSuffix("/"+folded, "/"+guard.FoldCase(manifest)); ok {
				return strings.TrimPrefix(dir+"/"+manifest, "/")
			}
		}
	}
	for _, name := range []string{rel, folded} {
		if sources.Reads(name) {
			return name
		}
	}
	return ""
}

// GuardSkills blocks edits of mapped file types until the patterns skill
// skill_file_map requires is loaded this session: one extra round trip per
// skill set, by design, and one more after each compaction. Reads are never
// gated.
func GuardSkills(h *hook.Hook) error {
	if h.Payload.Err != nil {
		return h.Payload.Err
	}
	if !slices.Contains(filePathTools, h.Payload.String(hook.KeyToolName)) {
		return nil
	}
	if missing := unloadedSkills(h, []string{h.Payload.FilePath()}, nil); len(missing) > 0 {
		h.Deny("this edit needs "+strings.Join(missing, ", ")+" loaded\n"+layout.KV("do", "load it via the Skill tool, then retry the edit. "+stackctx.ReadReferences), "skills-gate")
	}
	return nil
}

// unloadedSkills is the skills skill_file_map gives paths that this session
// hasn't loaded, less each skip reports true for, read from the skills log
// once; none for a scratch file or a session the cache can't name.
func unloadedSkills(h *hook.Hook, paths []string, skip func(skill string) bool) []string {
	session := h.Payload.SessionID()
	cfg := h.Config()
	if h.Paths.SessionFile(cache.SkillsLoaded, session) == "" || cfg == nil {
		return nil
	}
	marker := func(skill string) string { return h.Paths.SessionFile(cache.SkillsLoaded, session, skill) }
	var toCheck []string
	for _, path := range paths {
		if path == "" || h.Paths.IsScratch(path) {
			continue
		}
		for _, skill := range stackctx.FileMapSkills(cfg.SkillFileMap, path) {
			if slices.Contains(toCheck, skill) || skip != nil && skip(skill) {
				continue
			}
			if _, err := os.Stat(marker(skill)); err != nil {
				toCheck = append(toCheck, skill)
			}
		}
	}
	if len(toCheck) == 0 {
		return nil
	}
	return notLoaded(h, session, toCheck, marker)
}

// notLoaded is the skills of toCheck the session's skills log doesn't show
// loaded; each it does show gets its marker, so the log is read once per
// skill. A missing or unreadable log fails open: none.
func notLoaded(h *hook.Hook, session string, toCheck []string, marker func(string) string) []string {
	// A subagent's load counts for the whole session here.
	loaded, err := loadedSkills(h.Paths.LogFile(kitlog.Skills), session, nil)
	if err != nil {
		return nil
	}
	missing := notIn(h, loaded, toCheck)
	for _, skill := range toCheck {
		if !slices.Contains(missing, skill) {
			_ = fsx.WriteAtomic(marker(skill), nil, 0o644)
		}
	}
	return missing
}

// loadedSkills streams skills.jsonl once for session's skill_file values,
// skipping inject-context's required-skill and suggested-skill markers:
// those mean "surfaced", not "loaded". With byAgent set, only lines whose
// agent_id it accepts count, and none before their last compaction; "" is
// the main session.
func loadedSkills(logPath, session string, byAgent func(string) bool) (map[string]bool, error) {
	if _, err := os.Stat(logPath); err != nil {
		return nil, err
	}
	loaded := map[string]bool{}
	err := eachSkillEntry(logPath, session, func(entry kitlog.Entry) {
		if byAgent != nil && !byAgent(entry.AgentID) {
			return
		}
		// A compaction drops what was loaded from context. Only the main
		// session's is logged, so it voids the main session's loads, and a
		// subagent's byAgent never sees it.
		if entry.Event == kitlog.EventCompacted && entry.AgentID == "" {
			clear(loaded)
		}
		if entry.SkillFile != nil && entry.Loads() {
			loaded[*entry.SkillFile] = true
			// A plugin's skills log as <plugin>:<skill>; kit.yml maps bare names.
			if _, skill, ok := strings.Cut(*entry.SkillFile, ":"); ok && !strings.Contains(skill, "/") {
				loaded[skill] = true
			}
		}
	})
	if err != nil {
		return nil, err
	}
	return loaded, nil
}

// eachSkillEntry streams the skills log's lines for session to fn, in
// order. The log is every session's, so a line is decoded only once it
// holds the session's id.
func eachSkillEntry(logPath, session string, fn func(kitlog.Entry)) error {
	quoted := []byte(`"` + session + `"`)
	return kitlog.Each(logPath, func(line []byte) {
		var entry kitlog.Entry
		if !bytes.Contains(line, quoted) || json.Unmarshal(line, &entry) != nil || entry.SessionID == nil || *entry.SessionID != session {
			return
		}
		fn(entry)
	})
}

// contentChecks judge what a write adds, for an Edit before it lands and
// for a Bash command's changes after (bash-edits).
var contentChecks = []hook.NamedCheck{
	{Name: "guard-slop", Check: GuardSlop}, {Name: "guard-weaken", Check: GuardWeaken},
	{Name: "guard-imports", Check: GuardImports}, {Name: "guard-tokens", Check: GuardTokens},
}

// filePathTools are transcript.EditTools minus NotebookEdit, the tools
// whose new text written reads; a notebook cell gets the path rules alone.
var filePathTools = []string{"Edit", "Write", "MultiEdit"}

// GuardDispatch runs guard-edit's, guard-slop's, guard-weaken's,
// guard-imports', guard-tokens', guard-skills' with guard_skills on,
// skills-nudge's on a read or with guard_skills off, adr-nudge's, rule-notes', and then
// check-compress's and verify-claims' checks against one payload read, each
// isolated so one failing open never skips the others. The skills gate is opt-in: blocking
// edits until a patterns skill loads is a personal policy, not a default.
func GuardDispatch(h *hook.Hook) int {
	checks := []hook.NamedCheck{{Name: "guard-edit", Check: GuardEdit}}
	edit := slices.Contains(filePathTools, h.Payload.String(hook.KeyToolName))
	if edit {
		checks = append(checks, contentChecks...)
	}
	enforced := stackctx.SkillsEnforced(h.Config())
	if enforced {
		checks = append(checks, hook.NamedCheck{Name: "guard-skills", Check: GuardSkills})
	}
	// The gate's deny already names the skill an edit needs.
	if !enforced || !edit {
		checks = append(checks, hook.NamedCheck{Name: "skills-nudge", Check: func(h *hook.Hook) error { return SkillsNudge(h, nil) }})
	}
	// The notes after the other context, since they wait when it leaves no room.
	checks = append(checks, hook.NamedCheck{Name: "adr-nudge", Check: ADRNudge},
		hook.NamedCheck{Name: "rule-notes", Check: func(h *hook.Hook) error { return RuleNotes(h, nil, nil) }})
	// Last, so a block from a cheap check saves its model run.
	checks = append(checks, hook.NamedCheck{Name: "check-compress", Check: CheckCompress}, hook.NamedCheck{Name: "verify-claims", Check: VerifyClaims})
	return hook.Run(h, checks...)
}
