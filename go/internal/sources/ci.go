package sources

import (
	"cmp"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
)

const gitlabCI = ".gitlab-ci.yml"

// githubWorkflows matches GitHub Actions' workflow files, from the root.
const githubWorkflows = ".github/workflows/*.y*ml"

// maxDepth bounds how deep GitLab extends: chains are followed.
const maxDepth = 8

var nonWord = regexp.MustCompile(`[^A-Za-z0-9]+`)

// ciEntries reads the root's GitHub Actions workflows and GitLab CI config
// for the shell steps a local run could repeat, each an entry: its file
// (relative to the root), its name (the GitLab job, or GitHub's job/step,
// the step by its position when unnamed), the directory it runs in
// (relative), its literal env, and its script. Whole jobs are dropped
// when they need what a laptop doesn't have or shouldn't use (services, a
// container, OIDC, a deployment environment, secrets in their env, a
// login action, a deny-listed name), and steps when they use an action, a
// non-sh shell, secrets, or a CI expression.
func ciEntries(cfg *config.Config, root string) []Entry {
	workflows, _ := filepath.Glob(filepath.Join(root, githubWorkflows))
	sort.Strings(workflows)
	steps := make([]Entry, 0, len(workflows))
	for _, file := range workflows {
		steps = append(steps, githubSteps(cfg, root, file)...)
	}
	steps = append(steps, gitlabSteps(cfg, root, filepath.Join(root, gitlabCI))...)
	return steps
}

func readYAML(file string) map[string]any {
	return Decode[map[string]any](file, yaml.Unmarshal)
}

func githubSteps(cfg *config.Config, root, file string) []Entry {
	doc := readYAML(file)
	jobs, _ := doc["jobs"].(map[string]any)
	// Workflow-level permissions, env, and defaults hold for every job.
	if !permissionsOK(doc["permissions"]) {
		return nil
	}
	workflowEnv, ok := literalEnv(doc["env"])
	if !ok {
		return nil
	}
	workflowDir, workflowShell := runDefaults(doc)
	rel := fsx.Rel(root, file)
	var out []Entry
	for _, id := range slices.Sorted(maps.Keys(jobs)) {
		job, _ := jobs[id].(map[string]any)
		if job == nil || !githubJobOK(cfg, id, job) {
			continue
		}
		jobEnv, ok := literalEnv(job["env"])
		if !ok {
			continue
		}
		jobEnv = append(slices.Clone(workflowEnv), jobEnv...)
		jobDir, jobShell := runDefaults(job)
		jobDir, jobShell = cmp.Or(jobDir, workflowDir), cmp.Or(jobShell, workflowShell)
		// A Windows runner's default shell is pwsh.
		if jobShell == "" && strings.Contains(strings.ToLower(str(job["runs-on"])), "windows") {
			jobShell = "pwsh"
		}
		steps, _ := job["steps"].([]any)
		for i, s := range steps {
			step, _ := s.(map[string]any)
			if st, ok := githubStep(cfg, step, jobDir, jobShell); ok {
				st.File, st.Env = rel, append(slices.Clone(jobEnv), st.Env...)
				st.Name = id + "/" + cmp.Or(str(step["name"]), strconv.Itoa(i+1))
				out = append(out, st)
			}
		}
	}
	return out
}

// githubStep is one workflow step as an entry (its File, Name, and the
// job's env left to the caller), or false for a step a local run can't
// repeat.
func githubStep(cfg *config.Config, step map[string]any, jobDir, jobShell string) (Entry, bool) {
	run, _ := step["run"].(string)
	if step == nil || run == "" || step["uses"] != nil || strings.Contains(run, "${{") || deniedName(cfg, str(step["name"])) {
		return Entry{}, false
	}
	if shell := cmp.Or(str(step["shell"]), jobShell); shell != "" && shell != "bash" && shell != "sh" {
		return Entry{}, false
	}
	env, ok := literalEnv(step["env"])
	dir := cmp.Or(str(step["working-directory"]), jobDir)
	if !ok || strings.Contains(dir, "${{") {
		return Entry{}, false
	}
	return Entry{Source: "github-actions", Dir: filepath.Clean(dir), Env: env, Body: Body{Text: run}}, true
}

// githubJobOK is false for a job a local run must not, or can't, repeat.
func githubJobOK(cfg *config.Config, id string, job map[string]any) bool {
	for _, key := range []string{"services", "container", "environment", "uses"} {
		if job[key] != nil {
			return false
		}
	}
	if !permissionsOK(job["permissions"]) || deniedName(cfg, id) || deniedName(cfg, str(job["name"])) {
		return false
	}
	steps, _ := job["steps"].([]any)
	for _, s := range steps {
		step, _ := s.(map[string]any)
		uses := str(step["uses"])
		if uses != "" && slices.ContainsFunc(cfg.GateDiscovery.DenyActions, func(a string) bool { return strings.HasPrefix(uses, a) }) {
			return false
		}
	}
	return true
}

// permissionsOK is false for write-all or an OIDC token (id-token: write),
// which a job uses to reach a cloud or a registry.
func permissionsOK(v any) bool {
	switch p := v.(type) {
	case string:
		return p != "write-all"
	case map[string]any:
		return p["id-token"] != "write"
	}
	return true
}

// runDefaults is a workflow's or job's defaults.run working-directory and
// shell.
func runDefaults(m map[string]any) (dir, shell string) {
	defaults, _ := m["defaults"].(map[string]any)
	run, _ := defaults["run"].(map[string]any)
	return str(run["working-directory"]), str(run["shell"])
}

// gitlabReserved are .gitlab-ci.yml's top-level keys that aren't jobs.
var gitlabReserved = []string{"stages", "variables", "include", "default", "workflow", "image", "services", "before_script", "after_script", "cache", "pages"}

func gitlabSteps(cfg *config.Config, root, file string) []Entry {
	doc := readYAML(file)
	if doc == nil {
		return nil
	}
	// include: local files merge in first, so jobs can extend their templates.
	merged := map[string]any{}
	for _, inc := range gitlabLocalIncludes(doc["include"]) {
		maps.Copy(merged, readYAML(filepath.Join(root, strings.TrimPrefix(inc, "/"))))
	}
	maps.Copy(merged, doc)
	// Global variables, and default: services or id_tokens, hold for every
	// job that doesn't set its own.
	globalEnv, ok := literalEnv(merged["variables"])
	if !ok {
		return nil
	}
	def, _ := merged["default"].(map[string]any)
	rel := fsx.Rel(root, file)
	var out []Entry
	for _, name := range slices.Sorted(maps.Keys(merged)) {
		job, _ := merged[name].(map[string]any)
		if job == nil || strings.HasPrefix(name, ".") || slices.Contains(gitlabReserved, name) {
			continue
		}
		env, body, ok := gitlabJob(cfg, merged, def, name, gitlabExtend(merged, job, 0))
		if !ok {
			continue
		}
		env = append(slices.Clone(globalEnv), env...)
		out = append(out, Entry{Source: "gitlab-ci", File: rel, Name: name, Dir: ".", Env: env, Body: Body{Text: body}})
	}
	return out
}

// gitlabJob is job's own variables and script; false when a local run
// can't reproduce it: it needs services, tokens, an environment, secrets,
// or a trigger, its name is denied, or a variable or line isn't literal.
func gitlabJob(cfg *config.Config, merged, def map[string]any, name string, job map[string]any) ([]string, string, bool) {
	inherited := func(key string) any {
		if v := job[key]; v != nil {
			return v
		}
		if v := def[key]; v != nil {
			return v
		}
		return merged[key]
	}
	if inherited("services") != nil || inherited("id_tokens") != nil || job["environment"] != nil || job["secrets"] != nil || job["trigger"] != nil || deniedName(cfg, name) {
		return nil, "", false
	}
	env, ok := literalEnv(job["variables"])
	if !ok {
		return nil, "", false
	}
	// GitLab runs before_script and script in one shell, so a cd or an
	// export on one line holds for the next: they're one step.
	lines, ok := scriptLines(inherited("before_script"))
	script, ok2 := scriptLines(job["script"])
	if !ok || !ok2 || len(script) == 0 {
		return nil, "", false
	}
	return env, strings.Join(append(lines, script...), "\n"), true
}

// scriptLines is a GitLab script list; ok is false when a line uses a CI
// variable or is a !reference (a nested list, as yaml.v3 decodes it),
// which a local run can't reproduce.
func scriptLines(v any) ([]string, bool) {
	items, _ := v.([]any)
	var out []string
	for _, item := range items {
		s, isString := item.(string)
		if !isString || strings.Contains(s, "$CI_") {
			return nil, false
		}
		out = append(out, s)
	}
	return out, true
}

func gitlabLocalIncludes(v any) []string {
	var out []string
	add := func(item any) {
		switch item := item.(type) {
		case string:
			if !strings.Contains(item, "://") {
				out = append(out, item)
			}
		case map[string]any:
			if local := str(item["local"]); local != "" {
				out = append(out, local)
			}
		}
	}
	switch v := v.(type) {
	case []any:
		for _, item := range v {
			add(item)
		}
	default:
		add(v)
	}
	return out
}

// gitlabExtend resolves a job's extends: each template's keys apply first,
// the job's own keys last.
func gitlabExtend(doc, job map[string]any, depth int) map[string]any {
	var parents []string
	switch e := job["extends"].(type) {
	case string:
		parents = []string{e}
	case []any:
		for _, p := range e {
			if s, ok := p.(string); ok {
				parents = append(parents, s)
			}
		}
	}
	if len(parents) == 0 || depth >= maxDepth {
		return job
	}
	out := map[string]any{}
	for _, p := range parents {
		if parent, ok := doc[p].(map[string]any); ok {
			maps.Copy(out, gitlabExtend(doc, parent, depth+1))
		}
	}
	maps.Copy(out, job)
	delete(out, "extends")
	return out
}

// literalEnv is a CI env or variables map as K=V words; ok is false when any
// value is a secret or a CI expression, which a local run can't have.
func literalEnv(v any) ([]string, bool) {
	m, _ := v.(map[string]any)
	var out []string
	for _, k := range slices.Sorted(maps.Keys(m)) {
		value := str(m[k])
		if strings.Contains(value, "${{") || strings.Contains(value, "secrets.") || strings.Contains(value, "$CI_") {
			return nil, false
		}
		out = append(out, k+"="+value)
	}
	return out, true
}

// deniedName is true when a job or step name holds a deny_names word.
func deniedName(cfg *config.Config, name string) bool {
	for _, w := range nonWord.Split(strings.ToLower(name), -1) {
		if slices.Contains(cfg.GateDiscovery.DenyNames, w) {
			return true
		}
	}
	return false
}

func str(v any) string {
	switch v := v.(type) {
	case string:
		return v
	case nil:
		return ""
	default:
		b, _ := yaml.Marshal(v)
		return strings.TrimSpace(string(b))
	}
}
