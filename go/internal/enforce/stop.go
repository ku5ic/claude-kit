package enforce

import (
	"cmp"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/bashglob"
	"github.com/ku5ic/claude-kit/go/internal/classify"
	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/sources"
)

// Stop plans the checks the Stop hook runs on files, the turn's edits: the
// project's pre-commit, lint-staged, and lefthook checks, then, for each
// file and kind none of those checks, the file form of the full gate's
// check of that kind whose globs match it. Fixers never run here: they ran
// on each edit. A file the repo ignores, a deleted one, and one outside the
// root don't count. The cache answers; only when it lacks a verdict, a
// check changed mid-session, and o.Ask allows, is the classifier asked.
func Stop(cfg *config.Config, o Options, files []string) Plan {
	p := Plan{Root: o.Root}
	files = stopFiles(o.Root, files)
	if len(files) == 0 {
		return p
	}
	ask := o.Ask
	o.Ask = false
	b, _ := fullGate(cfg, o)
	// Asking reads every config file in the repo, so a full cache skips it.
	if ask && b.facts.Unclassified() > 0 {
		o.Ask = true
		b, _ = fullGate(cfg, o)
	}
	p.Classifier = b.facts.Usage
	full := b.gates
	b.gates, b.planned = nil, map[string]bool{}
	checked := b.hookChecks(files)
	for i := range full {
		full[i].FileForm = quickTest(full[i].FileForm)
	}
	// The least filtered form first: a marker subset or a coverage run
	// has more arguments than the plain run of its tool, and loses its
	// files to it.
	slices.SortStableFunc(full, func(a, b Gate) int { return len(strings.Fields(a.FileForm)) - len(strings.Fields(b.FileForm)) })
	formed := map[string]map[string][]string{}
	for _, g := range full {
		b.fileForm(g, files, checked, formed)
	}
	b.unclassified(func(e sources.Entry) bool {
		src := sources.SourceOf(e.Source)
		return (e.Stage == "" || e.Stage == "pre-commit") && (!src.GitHook || src.PreCommit != nil)
	})
	b.settle(o.CacheDir)
	p.Gates, p.Unclassified = b.gates, b.skipped
	return p
}

// stopFiles is files, physical and absolute, that exist under root and that
// the repo doesn't ignore, each once.
func stopFiles(root string, files []string) []string {
	var kept []string
	for _, f := range files {
		if f = fsx.PhysicalPath(f); fsx.Within(root, f) && fsx.IsFile(f) && !slices.Contains(kept, f) {
			kept = append(kept, f)
		}
	}
	ignored := git.Ignored(root, kept)
	return slices.DeleteFunc(kept, func(f string) bool { return ignored[f] })
}

// hookChecks plans the git-hook managers' pre-commit checks on files, and
// returns, per file, the kinds they check it for.
func (b *builder) hookChecks(files []string) map[string][]string {
	checked := map[string][]string{}
	for _, e := range b.entries {
		v, why := b.verdict(e)
		kinds := kindsOf(v)
		if why != "" || v.Role != "check" || !atPreCommit(e) {
			continue
		}
		g := Gate{Label: label(kinds, e.File+": "+e.Name, "."), Kinds: kinds, Dir: filepath.Join(b.root, e.Dir), Env: e.Env, Verdict: v.String()}
		if g.Body, g.Files = hookRun(e, g.Dir, files); len(g.Files) == 0 {
			continue
		}
		g.Body = quickTest(g.Body)
		b.add(g)
		for _, f := range g.Files {
			checked[f] = append(checked[f], kinds...)
		}
	}
	return checked
}

// hookRun is how a git-hook manager's entry e, run from dir, runs on files:
// its body and the files it takes, every one when the tool filters them
// itself; a source no hook manager runs takes none.
func hookRun(e sources.Entry, dir string, files []string) (body string, taken []string) {
	run := sources.SourceOf(e.Source).PreCommit
	if run == nil {
		return "", nil
	}
	body, all := run(e)
	if all {
		return body, files
	}
	return body, matching(files, dir, e.Files)
}

// atPreCommit is true for an entry git's pre-commit hook runs: one staged
// there, or one whose source puts an unstaged entry there.
func atPreCommit(e sources.Entry) bool {
	return cmp.Or(e.Stage, sources.SourceOf(e.Source).DefaultStage) == "pre-commit"
}

// fileForm plans full gate g's file form on the files under its directory
// its globs match, each file only for the kinds no hook checks it for and
// no earlier form of the same tool covers, and records the form in formed,
// per file and dir, tool, and kind.
func (b *builder) fileForm(g Gate, files []string, checked map[string][]string, formed map[string]map[string][]string) {
	if g.Skip != "" || g.FileForm == "" || len(g.Globs) == 0 {
		return
	}
	// A script or relative binary is its dir's own: npm run lint in web/
	// is another script than the root's.
	tool := g.Dir + "\x00" + formTool(g.FileForm)
	var mine []string
	for _, f := range matching(files, g.Dir, g.Globs) {
		if slices.ContainsFunc(g.Kinds, func(k string) bool {
			return !slices.Contains(checked[f], k) && !slices.ContainsFunc(formed[f][tool+":"+k], func(earlier string) bool { return covers(earlier, g.FileForm) })
		}) {
			mine = append(mine, f)
		}
	}
	if len(mine) > 0 {
		b.add(Gate{Label: g.Label, Kinds: g.Kinds, Dir: g.Dir, Env: g.Env, Body: g.FileForm, Verdict: g.Verdict, Files: mine})
	}
	for _, f := range mine {
		if formed[f] == nil {
			formed[f] = map[string][]string{}
		}
		for _, k := range g.Kinds {
			formed[f][tool+":"+k] = append(formed[f][tool+":"+k], g.FileForm)
		}
	}
}

var (
	goTest   = regexp.MustCompile(`(?:^|[\s;&|(])go test\s`)
	raceFlag = regexp.MustCompile(`\s-race(?:=true)?(\s|$)`)
)

// quickTest is body with go test's race detector off, which slows the tests
// several times over, so Stop leaves it to the full gate and CI. It saves no
// result either: go rereads each file the tests opened to save one, which took
// minutes, and the edited packages' tests have to run again anyway.
func quickTest(body string) string {
	if !goTest.MatchString(body) {
		return body
	}
	body = raceFlag.ReplaceAllString(body, "$1")
	if strings.Contains(body, " -count") {
		return body
	}
	return goTest.ReplaceAllString(body, "$0-count=1 ")
}

// selectors take a value and pick which tests a form runs (pytest -m unit,
// -k name, --deselect id, go test -run name); --cov and its options add a
// coverage run.
var selectors = []string{"-m", "-k", "--deselect", "-run"}

// covers is true when earlier, a form of the same tool and kind, runs every
// check form does: every word of earlier is in form, and form's words past
// earlier's are only selectors and coverage options. Any other (eslint
// --max-warnings 0) checks more, and an earlier with a selector of its own
// (pytest -m unit) runs fewer.
func covers(earlier, form string) bool {
	have, words := strings.Fields(earlier), strings.Fields(form)
	if slices.ContainsFunc(have, func(w string) bool { return !slices.Contains(words, w) }) {
		return false
	}
	var extra []string
	for _, w := range words {
		if !slices.Contains(have, w) {
			extra = append(extra, w)
		}
	}
	for i := 0; i < len(extra); i++ {
		name, _, attached := strings.Cut(extra[i], "=")
		switch {
		case strings.HasPrefix(name, "--cov"):
		case slices.Contains(selectors, name):
			if !attached {
				i++
			}
		default:
			return false
		}
	}
	return true
}

// formTool is the tool a file form runs: its first word past VAR=value
// words, a wrapper (env), and a tool runner (npx, uv run), by base name.
// pytest -m unit and pytest --cov are both pytest; pylint and ruff check
// are two tools. A task reference is its task: npm run lint and npm run
// lint:css are two tools.
func formTool(form string) string {
	words := strings.Fields(form)
	for len(words) > 1 && (strings.Contains(words[0], "=") || slices.Contains(classify.Grammar.Wrappers, words[0])) {
		words = words[1:]
	}
	for _, r := range classify.Grammar.ToolRunners {
		if n := len(strings.Fields(r)); len(words) > n && strings.Join(words[:n], " ") == r {
			return filepath.Base(words[n])
		}
	}
	// After the runners: pnpm exec is one, and pnpm alone a task reference.
	for _, ref := range classify.Grammar.References {
		if f := strings.Fields(ref.Words); len(words) >= len(f) && slices.Equal(words[:len(f)], f) {
			if name := classify.RefName(ref, words[len(f):]); ref.Task == "" && name != "" {
				f = append(f, name)
			}
			return strings.Join(f, " ")
		}
	}
	if len(words) == 0 {
		return ""
	}
	return filepath.Base(words[0])
}

// matching is the files under dir that globs match, as git-hook managers
// match them: relative to dir, a glob without a slash matching the base
// name, with {a,b} alternatives. No globs match every file under dir.
func matching(files []string, dir string, globs []string) []string {
	var out []string
	for _, f := range files {
		if !fsx.Within(dir, f) {
			continue
		}
		rel := fsx.Rel(dir, f)
		if len(globs) == 0 || slices.ContainsFunc(globs, func(glob string) bool { return globMatch(glob, rel) }) {
			out = append(out, f)
		}
	}
	return out
}

func globMatch(glob, rel string) bool {
	alts, _ := bashglob.Braces(strings.TrimPrefix(glob, "./")) // a config glob past the cap matches by the alternatives kept
	for _, pattern := range alts {
		switch {
		case !strings.Contains(pattern, "/"):
			if bashglob.Match(pattern, filepath.Base(rel)) {
				return true
			}
		case globDirs(pattern, rel):
			return true
		}
	}
	return false
}

// globDirs matches rel against pattern with each "**/" also matching no
// directory, tried collapsed one at a time.
func globDirs(pattern, rel string) bool {
	if bashglob.Match(pattern, rel) {
		return true
	}
	for i := 0; ; {
		j := strings.Index(pattern[i:], "**/")
		if j < 0 {
			return false
		}
		i += j
		if (i == 0 || pattern[i-1] == '/') && globDirs(pattern[:i]+pattern[i+3:], rel) {
			return true
		}
		i += 3
	}
}
