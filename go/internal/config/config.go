// Package config loads kit.yml and the user's overlay into one typed Config.
package config

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/lazyre"
)

// Config mirrors kit.yml. Every key kit.yml may hold is a field here, so a
// strict decode reports an unknown or misspelled key instead of dropping it.
type Config struct {
	GlobalSkills      []string          `yaml:"global_skills"`
	SkillFileMap      []SkillFileRule   `yaml:"skill_file_map"`
	DependencySkills  []DependencyRule  `yaml:"dependency_skills"`
	SkillTriggers     map[string]string `yaml:"skill_triggers"`
	RuleNotes         RuleNotes         `yaml:"rule_notes"`
	ProtectedBranches []string          `yaml:"protected_branches"`
	GlobalInstalls    []string          `yaml:"global_installs"`
	RootArtifactExts  []string          `yaml:"root_artifact_exts"`
	RCFiles           []string          `yaml:"rc_files"`
	SensitivePaths    []string          `yaml:"sensitive_paths"`
	LogMaxLines       int               `yaml:"log_max_lines"`
	DisabledRules     []string          `yaml:"disabled_rules"`
	ShadowRules       []string          `yaml:"shadow_rules"`

	GateDiscovery         GateDiscovery `yaml:"gate_discovery"`
	DenyFlags             []string      `yaml:"deny_flags"`
	GateEnv               []string      `yaml:"gate_env"`
	GateTimeout           int           `yaml:"gate_timeout"`
	ScratchDays           int           `yaml:"scratch_days"`
	ArchitectureDir       string        `yaml:"architecture_dir"`
	Receipt               string        `yaml:"receipt"`
	StepPause             string        `yaml:"step_pause"`
	GuardSkills           bool          `yaml:"guard_skills"`
	SanitizeTypography    bool          `yaml:"sanitize_typography"`
	Preset                string        `yaml:"preset"`
	UserPins              []string      `yaml:"user_pins"`
	DisabledTaskProviders []string      `yaml:"disabled_task_providers"`
	DisabledChecks        []string      `yaml:"disabled_checks"`

	EasyRead       string         `yaml:"easy_read"`
	SanitizeSkip   []string       `yaml:"sanitize_skip"`
	SkipDirs       []string       `yaml:"skip_dirs"`
	Tools          []string       `yaml:"tools"`
	LockfileGlobs  []string       `yaml:"lockfile_globs"`
	Classifier     []string       `yaml:"classifier"`
	OnEdit         []EditRule     `yaml:"on_edit"`
	Slop           Slop           `yaml:"slop"`
	Connectors     Connectors     `yaml:"connectors"`
	Attribution    Attribution    `yaml:"attribution"`
	Claims         Claims         `yaml:"claims"`
	WeakenedChecks WeakenedChecks `yaml:"weakened_checks"`
	PackageLookups PackageLookups `yaml:"package_lookups"`
	ChatBundle     ChatBundle     `yaml:"chat_bundle"`

	// OverlayIgnored is true when the overlay exists and none of it applies,
	// so a value here may not be the one the user set.
	OverlayIgnored bool `yaml:"-"`
	// OptionsIgnored is the same for the /config options, or for any one of
	// them.
	OptionsIgnored bool `yaml:"-"`
	// Tag is "merged" when an overlay or /config options were merged in,
	// else "base". Caches derived from the config carry it in their file
	// name, so deleting the overlay can't leave its derived state in use.
	Tag string `yaml:"-"`

	// From is the file a problem in the merged values is reported against:
	// kit.yml, the overlay, or settings.json. Exported so the on-disk cache
	// keeps it.
	From string `yaml:"-"`

	// KitNotes is the files the kit's own rule_notes name, before any
	// overlay. Exported so the on-disk cache keeps it.
	KitNotes []string `yaml:"-"`

	// OverlayInstalls counts the GlobalInstalls entries, at its end, that
	// the overlay added. Exported so the on-disk cache keeps it.
	OverlayInstalls int `yaml:"-"`

	// installs is GlobalInstalls compiled, once, by load.
	installs *installPatterns
}

type installPatterns struct {
	patterns []*regexp.Regexp
	bad      []Warning
}

// CheckKinds are the kinds of check gap-fill sorts a check into.
var CheckKinds = []string{"lint", "typecheck", "test", "format-check", "deadcode", "security"}

// CheckDisabled is true when disabled_checks names a gate: by a kind it
// checks ("lint"), or by its label as run-checks prints it ("lint
// (package.json: lint:css) [web]"). A label without its " [dir]" part
// names the gate in every subproject.
func (c *Config) CheckDisabled(kind, label string) bool {
	for _, d := range c.DisabledChecks {
		if d != "" && (d == kind || d == label || d == rootLabel(label)) {
			return true
		}
	}
	return false
}

// rootLabel is label without the " [dir]" run-checks appends for a subproject.
func rootLabel(label string) string {
	if i := strings.LastIndex(label, " ["); i >= 0 && strings.HasSuffix(label, "]") {
		return label[:i]
	}
	return label
}

// RuleEnforced reports whether rule blocks when it matches: neither disabled
// nor shadowed.
func (c *Config) RuleEnforced(rule string) bool {
	return !slices.Contains(c.DisabledRules, rule) && !slices.Contains(c.ShadowRules, rule)
}

// Rules are the slugs disabled_rules can name, besides slop- and a slop
// rule's id. TestRulesMatchTheCode holds it to the code's blocks; a slug
// from a table or a variable is added by hand.
var Rules = []string{
	"adr-nudge", "ai-attribution", "aws-ec2-terminate", "aws-s3-force-rb", "aws-s3-recursive-rm",
	"bash-edits", "bash-reports", "chat-slop", "checks-failed", "chmod-777", "chmod-broad-x", "citations", "claims", "commit-msg", "commit-wall-of-text",
	"device-write", "disk-tool", "docker-prune-all-force", "download-to-repo", "easy-read",
	"find-delete", "find-exec-rm", "fork-bomb",
	"gcloud-delete", "git-config-global", "git-dir-edit", "git-force-push", "git-no-verify",
	"git-push-protected", "git-reset-hard", "git-tree-discard", "global-installs-invalid",
	"interpreter-c-wrap", "keychain-delete", "kubectl-delete", "lockfile-edit", "mv-home",
	"pipe-to-shell", "pkg-global-install", "pkg-missing", "pkg-undeclared", "plan-changes", "plan-critic", "plan-done",
	"pm-mismatch", "psql-destructive", "rc-edit", "rc-inplace-edit", "rc-redirect", "redis-destructive",
	"review-checks", "review-pick", "review-report", "rm-recursive", "rules-gate", "scratch-rotate", "sensitive-read", "sensitive-write",
	"skills-gate", "skills-nudge", "slop", "slop-vocabulary", "staged-secret", "terraform-auto-approve", "terraform-destroy",
	"ui-undefined-token", "unapproved-commit", "unread-text", "weaken", "xargs-rm",
}

// AskRules are the slugs only an ask logs, for `kit stats --unused`. An ask
// can't be disabled, so disabled_rules can't name them. TestRulesMatchTheCode
// holds it to the code's asks.
var AskRules = []string{
	"ci-workflow", "commit-approval", "computed-command", "download-target", "gate-config",
	"git-add-credential", "git-clean", "git-history-loss", "git-push", "git-ref-delete", "guard-timeout", "hook-skip", "host-irreversible",
	"kit-git-base", "kit-switch", "loose-write", "lost-assertions", "network-sink", "other-home", "oversized-command", "package-add",
	"protected-delete", "root-artifact", "rsync-delete", "runner-fetch", "snapshot-rewrite", "trap-unplaced", "unparsed", "wide-search",
	"zsh-expansion",
}

// unknownDisables names the disabled_checks, disabled_rules, and shadow_rules
// entries that
// can name nothing, so a typo doesn't silently disable nothing. A
// disabled_checks entry with a space is a gate label, and which gates have
// it depends on the project.
func (c *Config) unknownDisables() []error {
	var errs []error
	for _, d := range c.DisabledChecks {
		if !strings.Contains(d, " ") && !slices.Contains(CheckKinds, d) {
			errs = append(errs, fmt.Errorf("disabled_checks: %q is no check kind (%s) or gate label", d, strings.Join(CheckKinds, ", ")))
		}
	}
	for _, l := range []struct {
		key   string
		rules []string
	}{{"disabled_rules", c.DisabledRules}, {"shadow_rules", c.ShadowRules}} {
		for _, d := range l.rules {
			id, slop := strings.CutPrefix(d, "slop-")
			known := slices.Contains(Rules, d) || slop && slices.ContainsFunc(c.Slop.Rules, func(r SlopRule) bool { return r.ID == id })
			switch {
			case !known:
				errs = append(errs, fmt.Errorf("%s: %q is no rule; kit explain prints a block's rule", l.key, d))
			case slop && l.key == "shadow_rules":
				errs = append(errs, fmt.Errorf("%s: %q shadows nothing; the slop guards block as one rule, slop", l.key, d))
			}
		}
	}
	return errs
}

// dropEmptyEditCmds removes the on_edit run entries with no cmd and names
// each, so a rule left with none never replaces an earlier rule's chain.
func (c *Config) dropEmptyEditCmds() []error {
	var errs []error
	for r := range c.OnEdit {
		rule := &c.OnEdit[r]
		var kept []EditCommand
		for i, cmd := range rule.Run {
			if strings.TrimSpace(cmd.Cmd) == "" {
				errs = append(errs, fmt.Errorf("on_edit: the rule for %q has a run entry with no cmd (entry %d of %d); it's dropped", rule.Globs, i+1, len(rule.Run)))
				continue
			}
			kept = append(kept, cmd)
		}
		rule.Run = kept
	}
	return errs
}

// InstallPatterns is global_installs compiled, and a warning naming the
// file of each pattern that doesn't compile: guard-bash blocks every
// command while one is there. A Config load built is compiled once; any
// other, per call.
func (c *Config) InstallPatterns(p Paths) ([]*regexp.Regexp, []Warning) {
	if c.installs == nil {
		return c.compileInstalls(p)
	}
	return c.installs.patterns, c.installs.bad
}

func (c *Config) compileInstalls(p Paths) (patterns []*regexp.Regexp, bad []Warning) {
	fromOverlay := len(c.GlobalInstalls) - c.OverlayInstalls
	for i, expr := range c.GlobalInstalls {
		re, err := regexp.Compile(expr)
		if err != nil {
			file := p.Base
			if i >= fromOverlay {
				file = p.Overlay
			}
			bad = append(bad, Warning{file, fmt.Errorf("global_installs: %q doesn't compile, so guard-bash blocks every command: %w", expr, err)})
			continue
		}
		patterns = append(patterns, re)
	}
	return patterns, bad
}

// IsTest is whether file, by its path from the repo root, is a test: one
// skill_file_map gives test-patterns.
func (c *Config) IsTest(file string) bool {
	return slices.ContainsFunc(c.SkillFileMap, func(rule SkillFileRule) bool {
		return slices.Contains(rule.Skills, "test-patterns") && rule.Matches(file)
	})
}

// startupFolder is a variable that names a folder a shell reads startup files
// in, the folder it stands in for, and the files it moves, all when nil.
type startupFolder struct {
	name, from string
	files      []string
}

// moved is each of entries, from rc_files, that f moves, by its path from there.
func (f startupFolder) moved(entries []string) []string {
	var files []string
	for _, entry := range entries {
		if file, ok := strings.CutPrefix(entry, f.from); ok && (f.files == nil || slices.Contains(f.files, file)) {
			files = append(files, file)
		}
	}
	return files
}

var startupFolders = []startupFolder{
	{"ZDOTDIR", "~/", []string{".zshenv", ".zprofile", ".zshrc", ".zlogin", ".zlogout"}},
	{"XDG_CONFIG_HOME", "~/.config/", nil},
	{"XDG_DATA_HOME", "~/.local/share/", nil},
}

// startupFiles are the variables that name a startup file themselves.
var startupFiles = []string{"ENV", "BASH_ENV"}

// StartupVars is the value getenv has for each variable that moves a shell's
// startup files, by name.
func StartupVars(getenv func(string) string) map[string]string {
	vars := map[string]string{}
	for _, folder := range startupFolders {
		vars[folder.name] = getenv(folder.name)
	}
	for _, name := range startupFiles {
		vars[name] = getenv(name)
	}
	return vars
}

// AddStartupPlaces adds to rc_files each place vars, from StartupVars, and
// ~/.zshenv move a startup file to, by its path and as "$NAME/file". Load
// leaves them out, because its cache would keep them after either changes.
func (c *Config) AddStartupPlaces(home string, vars map[string]string) {
	entries := slices.Clone(c.RCFiles)
	add := func(place string) {
		if !slices.Contains(c.RCFiles, place) {
			c.RCFiles = append(c.RCFiles, place)
		}
	}
	for _, folder := range startupFolders {
		values := []string{vars[folder.name]}
		if folder.name == "ZDOTDIR" {
			values = append(values, zshenvFolders(home)...)
		}
		for _, value := range values {
			path := expandHome(home, value)
			if !filepath.IsAbs(path) {
				continue
			}
			for _, file := range folder.moved(entries) {
				add(underHome(home, path) + "/" + file)
				add("$" + folder.name + "/" + file)
			}
		}
	}
	for _, name := range startupFiles {
		path := expandHome(home, vars[name])
		// /dev/null turns the file off, and any command may write there.
		if info, err := os.Stat(path); !filepath.IsAbs(path) || err == nil && !info.Mode().IsRegular() {
			continue
		}
		add(underHome(home, path))
		add("$" + name)
	}
}

// expandHome is value with home in place of a ~ or $HOME it starts with.
func expandHome(home, value string) string {
	for _, prefix := range []string{"~", "$HOME", "${HOME}"} {
		if rest, ok := strings.CutPrefix(value, prefix); ok && (rest == "" || rest[0] == '/') {
			return home + rest
		}
	}
	return value
}

// underHome is path, absolute, as an rc_files entry: from "~" when it's in
// home by any of home's names.
func underHome(home, path string) string {
	path = filepath.Clean(path)
	for _, name := range fsx.Names(home) {
		if fsx.Within(name, path) {
			return "~" + strings.TrimPrefix(path, strings.TrimSuffix(name, "/"))
		}
	}
	return path
}

// maxZshenv caps the bytes read of ~/.zshenv, since every hook call reads it.
const maxZshenv = 64 << 10

// zdotdirSet is a ZDOTDIR= and its value, quotes included.
var zdotdirSet = lazyre.New(`\bZDOTDIR=((?:"[^"]*"|'[^']*'|\\.|[^\s;&|"'\\])*)`)

// zshenvFolders are the values ~/.zshenv gives ZDOTDIR, none when there's no
// such file to read. One it computes stays as written, so it names no folder.
func zshenvFolders(home string) []string {
	path := filepath.Join(home, ".zshenv")
	if !filepath.IsAbs(path) || !fsx.IsFile(path) {
		return nil
	}
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer file.Close()
	text, _ := io.ReadAll(io.LimitReader(file, maxZshenv)) // on an error, what was read still counts
	var folders []string
	for line := range strings.Lines(string(text)) {
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		for _, set := range zdotdirSet().FindAllStringSubmatch(line, -1) {
			folders = append(folders, strings.NewReplacer(`"`, "", "'", "", `\`, "").Replace(set[1]))
		}
	}
	return folders
}
