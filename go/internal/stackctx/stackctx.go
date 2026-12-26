// Package stackctx builds what inject-context (SessionStart) and the
// SubagentStart hooks share: the cached stack report, and the required
// skills and the suggested ones, which the files and the declared
// dependencies map to. One derivation, so a subagent sees exactly the
// framing the main session does.
package stackctx

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/bashglob"
	"github.com/ku5ic/claude-kit/go/internal/cache"
	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/detect"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/gapfill"
	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/project"
	"github.com/ku5ic/claude-kit/go/internal/sources"
)

// cacheFile is <cache>/stack/<name>-<sha256(root)[:8]>.<tag>.txt: the root
// is hashed in so same-named projects elsewhere on disk can't collide.
func cacheFile(paths config.Paths, cfg *config.Config, name, root string) string {
	return filepath.Join(paths.CacheDir(), cache.Stack, name+"-"+rootKey(cfg, root)+".txt")
}

// rootKey is cache.RootKey(root) and the config's tag: the suffix every
// per-project cache file shares, so a config change starts fresh files.
func rootKey(cfg *config.Config, root string) string {
	return cache.RootKey(root) + "." + cfg.Tag
}

// configTime is the newest mtime of kit.yml, kit.d/ and each file in it,
// the overlay, and settings.json (the /config options): a cache older than
// it was built from a stale config. kit.d/'s own mtime counts a deleted file.
func configTime(paths config.Paths) int64 {
	newest := max(mtime(paths.Overlay), mtime(paths.Settings))
	for _, f := range paths.BaseFiles() {
		newest = max(newest, mtime(f))
	}
	if info, err := os.Stat(paths.BaseDir()); err == nil {
		newest = max(newest, info.ModTime().Unix())
	}
	return newest
}

// refresh regenerates the cache when it is missing, empty, or older than
// a language manifest at root, the config (kit.d/skills.yml's
// dependency_skills name what the report lists), or the gap-fill cache its package managers come
// from. Times compare in whole seconds, as stat(1) did, so a cache written
// in the same second as kit.yml still counts as fresh; gap-fill's answers,
// which land in the background moments after a session starts, compare in
// full. It reports whether it regenerated.
func refresh(paths config.Paths, cfg *config.Config, root, file string) bool {
	newest := configTime(paths)
	for _, lang := range sources.Languages {
		for _, name := range lang.Manifests {
			for _, path := range fsx.FilesIn(root, name) {
				newest = max(newest, mtime(path))
			}
		}
	}

	answered, _ := os.Stat(gapfill.CacheFile(paths.CacheDir(), root))
	if info, err := os.Stat(file); err == nil && info.Size() > 0 && info.ModTime().Unix() >= newest &&
		(answered == nil || !answered.ModTime().After(info.ModTime())) {
		return false
	}
	_ = fsx.WriteAtomic(file, []byte(detect.Report(cfg, root, paths.CacheDir())), 0o600)
	return true
}

func mtime(path string) int64 {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return 0
	}
	return info.ModTime().Unix()
}

// Context is what both context hooks derive for a project.
type Context struct {
	Report              string
	Required, Suggested []string
}

// Build refreshes root's stack cache and derives its report and skills.
func Build(paths config.Paths, cfg *config.Config, name, root, session string) Context {
	file := cacheFile(paths, cfg, name, root)
	fresh := refresh(paths, cfg, root, file)
	report, _ := os.ReadFile(file)
	c := Context{Report: string(report), Required: suggested(nil, cfg.GlobalSkills)}
	c.Suggested = suggested(c.Required, FileSkills(paths, cfg, root, session), cachedDependencySkills(cfg, root, file, fresh))
	return c
}

// cachedDependencySkills is dependencySkills, cached beside the stack
// report at file: it costs a git ls-files and a parse of every subproject's
// manifests, and SubagentStart has a 5s timeout. The cache holds the skills,
// a blank line, then the subproject directories, one per line; it is
// rebuilt with the report, or once the git index, where a new subproject
// shows, or a file at the top of one of those directories, where the
// readers look, is newer.
func cachedDependencySkills(cfg *config.Config, root, file string, fresh bool) []string {
	deps := strings.TrimSuffix(file, ".txt") + ".deps.txt"
	if info, err := os.Stat(deps); err == nil && !fresh {
		data, _ := os.ReadFile(deps)
		skills, dirs, _ := strings.Cut(string(data), "\n\n")
		built := info.ModTime()
		changed := func(dir string) bool { return changedIn(dir, built) }
		if !newer(indexFile(root), built) && !slices.ContainsFunc(strings.Split(dirs, "\n"), changed) {
			return strings.Fields(skills)
		}
	}
	skills := dependencySkills(cfg, root)
	var dirs []string
	for _, sub := range project.Subprojects(root) {
		dirs = append(dirs, filepath.Join(root, sub))
	}
	_ = fsx.WriteAtomic(deps, []byte(strings.Join(skills, "\n")+"\n\n"+strings.Join(dirs, "\n")), 0o600)
	return skills
}

// changedIn is true when a file at the top of dir was modified after t.
func changedIn(dir string, t time.Time) bool {
	entries, _ := os.ReadDir(dir)
	return slices.ContainsFunc(entries, func(e fs.DirEntry) bool {
		info, err := e.Info()
		return err == nil && info.Mode().IsRegular() && info.ModTime().After(t)
	})
}

// indexFile is root's git index: .git/index, or where git says for a
// worktree.
func indexFile(root string) string {
	if fsx.IsDir(filepath.Join(root, ".git")) {
		return filepath.Join(root, ".git", "index")
	}
	path, _ := git.Line(root, "rev-parse", "--git-path", "index")
	return fsx.Abs(root, path)
}

// newer is true when path was modified after t.
func newer(path string, t time.Time) bool {
	info, err := os.Stat(path)
	return err == nil && info.ModTime().After(t)
}

// suggested is the skills of lists, deduped in first-seen order, leaving
// out the required ones.
func suggested(required []string, lists ...[]string) []string {
	var out []string
	for _, skill := range slices.Concat(lists...) {
		if skill != "" && !slices.Contains(required, skill) && !slices.Contains(out, skill) {
			out = append(out, skill)
		}
	}
	return out
}

// dependencySkills are the dependency_skills skills, in rule order, for
// the dependencies root's subprojects declare.
func dependencySkills(cfg *config.Config, root string) []string {
	declared := sources.Deps{}
	for _, sub := range project.Subprojects(root) {
		maps.Copy(declared, sources.Declared(filepath.Join(root, sub)))
	}
	var out []string
	for _, rule := range cfg.DependencySkills {
		if slices.ContainsFunc(rule.Deps, declared.Has) {
			out = append(out, rule.Skills...)
		}
	}
	return out
}

// FileSkills is the skill_file_map skills a file under root matches. The
// scan runs once per session and root; subagents read the cached result,
// as their SubagentStart hook has a 5s timeout. A kit.yml edit since the
// scan triggers a fresh one.
func FileSkills(paths config.Paths, cfg *config.Config, root, session string) []string {
	if root == "" {
		return nil
	}
	file := paths.SessionFile(cache.FileSkills, session, rootKey(cfg, root))
	if file != "" && mtime(file) >= configTime(paths) {
		if data, err := os.ReadFile(file); err == nil {
			return strings.Fields(string(data))
		}
	}
	skills := scanFileSkills(cfg, root)
	if file != "" {
		// Atomic: parallel SubagentStart hooks read it while one rewrites it.
		_ = fsx.WriteAtomic(file, []byte(strings.Join(skills, "\n")), 0o644)
	}
	return skills
}

// scanFileSkills matches skill_file_map against every file git lists under
// root, tracked or untracked and not ignored, or a capped walk outside a
// git work tree. A rule leaves the scan once it matches; the scan ends early
// only when every rule has.
func scanFileSkills(cfg *config.Config, root string) []string {
	rules := slices.Clone(cfg.SkillFileMap)
	var skills []string
	for _, path := range listFiles(cfg, root) {
		rules = slices.DeleteFunc(rules, func(rule config.SkillFileRule) bool {
			matched := FileMapSkills([]config.SkillFileRule{rule}, path)
			skills = append(skills, matched...)
			return len(matched) > 0
		})
		if len(rules) == 0 {
			break
		}
	}
	return skills
}

// walkCap bounds the non-git walk: a project without git is rarely large,
// and a home-sized tree must not stall a 5s hook.
const walkCap = 20000

// listFiles is every file under root as an absolute path: git's list when
// root is a work tree, else a walk that skips hidden and skip_dirs dirs,
// stopping at walkCap files.
func listFiles(cfg *config.Config, root string) []string {
	var files []string
	if rel, err := git.Files(root); err == nil {
		for _, file := range rel {
			files = append(files, filepath.Join(root, file))
		}
		return files
	}
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return nil
		case d.IsDir() && path != root && (strings.HasPrefix(d.Name(), ".") || slices.Contains(cfg.SkipDirs, d.Name())):
			return filepath.SkipDir
		case d.IsDir():
			return nil
		case len(files) >= walkCap:
			return filepath.SkipAll
		}
		files = append(files, path)
		return nil
	})
	return files
}

// ReadReferences is what every hook that names a skill says of its
// references. No hook checks that they were read.
const ReadReferences = `Loading a skill isn't enough. Its SKILL.md mostly points at reference files, and the rules are in those files, so read each one its "Before | Read" table names before the work it covers.`

// EveryReference tells who loads the required skills to read every reference
// they link.
const EveryReference = ReadReferences + " For each skill named here, read every one of them as soon as the skill loads, whatever the task.\n"

// RequiredBlock is the <required-skills> block, "" when there are none.
func (c Context) RequiredBlock(gated bool, references string) string {
	if len(c.Required) == 0 {
		return ""
	}
	return RequiredText("This session's rules are in these skills: "+ToLoad(c.Required, gated), references)
}

// RequiredText is a <required-skills> block saying text, then references,
// which is EveryReference, or "" for a reader told elsewhere what to read.
func RequiredText(text, references string) string {
	return "\n<required-skills>\n" + text + "\n" + references + "</required-skills>\n"
}

// ToLoad names skills and how they load. It names the rules gate's denial
// only when gated, so it never states a consequence that won't follow.
func ToLoad(skills []string, gated bool) string {
	how := "Each loads through the Skill tool."
	if gated {
		how = "The rules gate denies every other tool call until each loads through the Skill tool, or without it a Read of its SKILL.md."
	}
	return strings.Join(skills, ", ") + ". " + how
}

// SuggestedBlock is the <suggested-skills> block, "" when there are none:
// each skill with what it covers, its skill_triggers line, when it has one.
func SuggestedBlock(cfg *config.Config, suggested []string) string {
	if len(suggested) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n<suggested-skills>\n" + ReadReferences + "\nLoad the skill before the first edit it covers:\n")
	for _, skill := range suggested {
		b.WriteString(skill)
		if covers := cfg.SkillTriggers[skill]; covers != "" {
			b.WriteString(": " + covers)
		}
		b.WriteString("\n")
	}
	if SkillsEnforced(cfg) {
		b.WriteString("Patterns skills are also enforced automatically: the first edit to a matching file type will be blocked until the relevant skill is loaded.\n")
	}
	b.WriteString("</suggested-skills>\n")
	return b.String()
}

// SkillsEnforced reports whether guard-skills is on: guard_skills in the
// config or CLAUDE_GUARD_SKILLS=1, an opt-in personal policy.
func SkillsEnforced(cfg *config.Config) bool {
	return (cfg != nil && cfg.GuardSkills) || os.Getenv("CLAUDE_GUARD_SKILLS") == "1"
}

// FileMapSkills is every skill a skill_file_map rule matching path gives,
// deduped: an "on: basename" rule tests the base name, "on: path" the full
// path.
func FileMapSkills(rules []config.SkillFileRule, path string) []string {
	var out []string
	for _, rule := range rules {
		var target string
		switch rule.On {
		case "basename":
			target = filepath.Base(path)
		case "path":
			target = path
		default:
			continue
		}
		if !bashglob.MatchAny(rule.Globs, target) {
			// An extension's case varies (Main.GO on a case-insensitive disk); a name's doesn't.
			ext := filepath.Ext(target)
			lower := strings.ToLower(ext)
			if lower == ext || !bashglob.MatchAny(rule.Globs, strings.TrimSuffix(target, ext)+lower) {
				continue
			}
		}
		for _, skill := range rule.Skills {
			if skill != "" && !slices.Contains(out, skill) {
				out = append(out, skill)
			}
		}
	}
	return out
}
