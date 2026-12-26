package main

import (
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

func TestParseRunChecksArgs(t *testing.T) {
	t.Parallel()
	a, err := parseRunChecksArgs([]string{"--plan", "--all", "--only", "./services/api/", "--only", "packages/a/"})
	if err != nil || !a.plan || !a.all || !slices.Equal(a.only, []string{"services/api", "packages/a"}) {
		t.Errorf("--plan --all with --only repeated, paths cleaned: %+v, %v", a, err)
	}
	for want, args := range map[string][]string{
		`unknown argument "--plann"`:     {"--plann"},
		`unknown argument "--al"`:        {"--al"},
		"--only needs at least one":      {"--only"},
		"--plan must come before --only": {"--only", ".", "--plan"},
		"--all must come before --only":  {"--only", ".", "--all"},
		`unknown argument "-x"`:          {"--only", ".", "-x"},
		`unknown argument "extra"`:       {"--plan", "extra"},
	} {
		if _, err := parseRunChecksArgs(args); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %q", args, err, want)
		}
	}
}

// tmp is a physical temp dir, as git rev-parse reports paths.
func tmp(t *testing.T) string {
	t.Helper()
	return testutil.Physical(t, t.TempDir())
}

func mkdir(t *testing.T, dir string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func gitInit(t *testing.T, dir string) string {
	t.Helper()
	testutil.Git(t, mkdir(t, dir), "init", "-q", "-b", "main")
	return dir
}

// call runs one command's func from cwd with a throwaway kit home.
func call(t *testing.T, cmd func(*env, []string) int, cwd string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut strings.Builder
	e := &env{paths: config.Paths{ClaudeDir: filepath.Join(tmp(t), ".claude")}, stdout: &out, stderr: &errOut, cwd: cwd}
	code = cmd(e, args)
	return code, out.String(), errOut.String()
}

// sandbox points run at the real kit.yml and a throwaway HOME and
// CLAUDE_CONFIG_DIR. It sets env, so its tests can't be parallel.
func sandbox(t *testing.T) (home, configDir string) {
	t.Helper()
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	dir := tmp(t)
	home, configDir = filepath.Join(dir, "home"), filepath.Join(dir, "config")
	t.Setenv("CLAUDE_PLUGIN_ROOT", root)
	t.Setenv("CLAUDE_CONFIG_DIR", configDir)
	t.Setenv("HOME", home)
	return home, configDir
}

// runFrom is run with dir as the cwd and $PWD, as a shell's cd leaves them.
func runFrom(t *testing.T, dir string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	t.Chdir(dir)
	var out, errOut strings.Builder
	code = run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestScratchDirKindAndSlugPrintAReportPath(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		args []string
		file string // the report's name
	}{
		{"<kind> <slug> name the report", []string{"perf", "checkout-page"}, "perf-checkout-page"},
		{"<kind> alone leaves the slug out", []string{"deps"}, "deps"},
		{"the slug is made filename-safe", []string{"review", "feat/login page"}, "review-feat-login-page"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			repo := gitInit(t, filepath.Join(tmp(t), "repo"))
			code, stdout, stderr := call(t, cmdScratchDir, repo, tt.args...)
			want := filepath.Join(repo, ".claude/scratch", tt.file) + ".md\n"
			if code != 0 || stdout != want {
				t.Errorf("exit %d, stdout %q, want %q; stderr %q", code, stdout, want, stderr)
			}
		})
	}
}

func TestProjectRootCheckExitsByAnchoringAndPrintsNothing(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		setup func(t *testing.T, dir string) (cwd string)
		code  int
	}{
		{
			name: "inside a repo exits 0",
			setup: func(t *testing.T, dir string) string {
				return mkdir(t, filepath.Join(gitInit(t, filepath.Join(dir, "repo")), "src"))
			},
		},
		{
			name: "outside a repo, with a language manifest two levels up, exits 0",
			setup: func(t *testing.T, dir string) string {
				testutil.Put(t, dir, "proj/package.json", "")
				return mkdir(t, filepath.Join(dir, "proj/a/b"))
			},
		},
		{
			name:  "outside a repo with no manifest exits 1",
			setup: func(t *testing.T, dir string) string { return mkdir(t, filepath.Join(dir, "plain/a/b")) },
			code:  1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			code, stdout, stderr := call(t, cmdProjectRoot, tt.setup(t, tmp(t)), "--check")
			if code != tt.code || stdout != "" || stderr != "" {
				t.Errorf("exit %d, want %d; stdout %q, stderr %q", code, tt.code, stdout, stderr)
			}
		})
	}
}

// The kit reads its cwd from $PWD, so an unanchored root is the logical
// path, not the physical one (macOS: /var -> /private/var).
func TestProjectRootUnanchoredPrintsTheLogicalPWD(t *testing.T) {
	sandbox(t)
	dir := mkdir(t, filepath.Join(t.TempDir(), "plain/a/b"))
	code, stdout, stderr := runFrom(t, dir, "project-root")
	if code != 0 || stdout != dir+"\n" {
		t.Errorf("exit %d, stdout %q, want %q; stderr %q", code, stdout, dir, stderr)
	}
}

// A folder that is no project holds other projects, and their sessions print
// only with --all. A repo inside a project is a project of its own, and a
// linked worktree isn't.
func TestSessionsKeepsToTheProjectItRunsIn(t *testing.T) {
	_, configDir := sandbox(t)
	parent := tmp(t)
	app, other := gitInit(t, filepath.Join(parent, "app")), gitInit(t, filepath.Join(parent, "other"))
	inner := gitInit(t, filepath.Join(app, "vendor/inner"))
	testutil.Put(t, app, "tree/.git", "gitdir: ../.git/worktrees/tree\n")
	all := map[string]string{"app": app, "other": other, "parent": parent, "inner": inner, "tree": filepath.Join(app, "tree"), "gone": filepath.Join(app, "deleted/dir")}
	for name, cwd := range all {
		folder := regexp.MustCompile(`[^A-Za-z0-9]`).ReplaceAllString(cwd, "-")
		testutil.Put(t, configDir, "projects/"+folder+"/s.jsonl",
			`{"type":"user","timestamp":"2026-12-24T10:00:00Z","cwd":"`+cwd+`","message":{"role":"user","content":"needle `+name+`"}}`+"\n")
	}
	link := filepath.Join(tmp(t), "link")
	if err := os.Symlink(parent, link); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name, cwd string
		args      []string
		code      int
		want      []string // the sessions that print
		stderr    string
	}{
		{"no project", parent, nil, 1, nil, "no project here; --all searches every project's sessions"},
		{"a link to no project", link, nil, 1, nil, "no project here"},
		{"no project, with --all", parent, []string{"--all"}, 0, []string{"app", "gone", "inner", "other", "parent", "tree"}, ""},
		{"a project", app, nil, 0, []string{"app", "gone", "tree"}, ""},
		{"a repo inside a project", inner, nil, 0, []string{"inner"}, ""},
	} {
		code, stdout, stderr := runFrom(t, tt.cwd, append([]string{"sessions", "needle"}, tt.args...)...)
		var got []string
		for _, name := range slices.Sorted(maps.Keys(all)) {
			if strings.Contains(stdout, "needle "+name) {
				got = append(got, name)
			}
		}
		if code != tt.code || !slices.Equal(got, tt.want) || !strings.Contains(stderr, tt.stderr) {
			t.Errorf("%s: exit %d, printed %q, want %d and %q; stderr %q", tt.name, code, got, tt.code, tt.want, stderr)
		}
	}
}

// Help, version, and completion need no paths, so they answer where none
// resolve.
func TestHelpAndVersionNeedNoHome(t *testing.T) {
	sandbox(t)
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	t.Setenv("HOME", "")
	for _, c := range []struct{ arg, want string }{
		{"version", version + "\n"},
		{"--version", version + "\n"},
		{"--help", "git-base"},
		{"help", "the base ref of this checkout"},
		{"completion bash", "-F _kit kit"},
	} {
		code, stdout, stderr := runFrom(t, tmp(t), strings.Fields(c.arg)...)
		if code != 0 || !strings.Contains(stdout, c.want) {
			t.Errorf("kit %s: exit %d, stdout %q lacks %q; stderr %q", c.arg, code, stdout, c.want, stderr)
		}
	}
}

// A subcommand's -h or --help prints its own usage line and runs nothing:
// scratch-dir once printed a report path named --help.md.
func TestASubcommandsHelpPrintsItsUsageLine(t *testing.T) {
	sandbox(t)
	t.Setenv("HOME", "")
	for _, c := range []struct{ arg, want string }{
		{"scratch-dir --help", "  scratch-dir [kind [slug]]  scratch directory, or a report path in it\n"},
		{"stats --help", "  stats [--rule r] [--since days] [--unused]\n"},
		{"blast-radius -h", "  blast-radius <file> [symbol]\n"},
	} {
		code, stdout, stderr := runFrom(t, tmp(t), strings.Fields(c.arg)...)
		if code != 0 || !strings.HasPrefix(stdout, c.want) || strings.Contains(stdout, "usage: kit <command>") || stderr != "" {
			t.Errorf("kit %s: exit %d, stdout %q, want it to open with %q; stderr %q", c.arg, code, stdout, c.want, stderr)
		}
	}
}

func TestScratchDirRefusesAKindThatIsAFlag(t *testing.T) {
	t.Parallel()
	repo := gitInit(t, filepath.Join(tmp(t), "repo"))
	code, stdout, stderr := call(t, cmdScratchDir, repo, "-x")
	if code != 2 || stdout != "" || !strings.Contains(stderr, `"-x"`) {
		t.Errorf("exit %d, stdout %q, stderr %q; want exit 2, no path, and the flag named", code, stdout, stderr)
	}
}

func TestScratchDirFollowsClaudeConfigDir(t *testing.T) {
	home, configDir := sandbox(t)
	outside := mkdir(t, filepath.Join(tmp(t), "plain/a/b"))
	if _, stdout, _ := runFrom(t, outside, "scratch-dir"); stdout != filepath.Join(configDir, "scratch")+"\n" {
		t.Errorf("fallback %q, want under %s", stdout, configDir)
	}

	repo := gitInit(t, filepath.Join(home, "repo")) // only a dir under $HOME registers
	runFrom(t, repo, "scratch-dir")
	got, err := os.ReadFile(filepath.Join(configDir, "logs/scratch-registry.txt"))
	if want := filepath.Join(repo, ".claude/scratch") + "\n"; err != nil || string(got) != want {
		t.Errorf("registry %q, %v; want %q", got, err, want)
	}
	if _, err := os.Stat(filepath.Join(home, ".claude/logs/scratch-registry.txt")); err == nil {
		t.Error("registered under HOME despite CLAUDE_CONFIG_DIR")
	}
}

func TestADRsListsTheAcceptedOnesThatCiteAPath(t *testing.T) {
	t.Parallel()
	root := tmp(t)
	mkdir(t, filepath.Join(root, ".git"))
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(mkdir(t, filepath.Join(root, "docs/adr")), name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("0001-a.md", "# 1. A\n\n## Status\n\nAccepted\n\n## Decision\n\nIn `src/api/`.\n")
	write("0002-b.md", "# 2. B\n\n## Status\n\nAccepted\n\n## Decision\n\nIn `src/ui/`.\n")
	write("0003-c.md", "# 3. C\n\n## Status\n\nProposed\n\n## Decision\n\nIn `src/api/`.\n")

	code, stdout, stderr := call(t, cmdADRs, root, "src/api/users.go")
	if want := "docs/adr/0001-a.md\t1. A\n"; code != 0 || stdout != want {
		t.Errorf("exit %d, stdout %q, want %q; stderr %q", code, stdout, want, stderr)
	}
	if _, all, _ := call(t, cmdADRs, root); strings.Count(all, "\n") != 2 {
		t.Errorf("with no path, want both accepted ADRs, got %q", all)
	}
	if code, _, stderr := call(t, cmdADRs, mkdir(t, filepath.Join(tmp(t), "x")), "f"); code != 1 || !strings.Contains(stderr, "no ADR folder") {
		t.Errorf("no ADR folder: exit %d, stderr %q", code, stderr)
	}
}

func TestPlanPrintsTheNextOpenStep(t *testing.T) {
	t.Parallel()
	root := gitInit(t, filepath.Join(tmp(t), "repo"))
	dir := filepath.Join(root, ".claude", "plans")
	if code, _, stderr := call(t, cmdPlan, root); code != 1 || !strings.Contains(stderr, "no plans folder of its own in "+root) {
		t.Errorf("no plans folder: exit %d, stderr %q", code, stderr)
	}

	put := func(name, text string, age time.Duration) string {
		t.Helper()
		testutil.Put(t, dir, name, text)
		file := filepath.Join(dir, name)
		if err := os.Chtimes(file, time.Time{}, time.Now().Add(-age)); err != nil {
			t.Fatal(err)
		}
		return file
	}
	done := put("plan-done.md", "## Steps\n- [x] 1. One\n- [x] 2. Two\n", 0)
	if code, stdout, _ := call(t, cmdPlan, root); code != 0 || stdout != "no plan in "+dir+" has an open step\n" {
		t.Errorf("only a finished plan: exit %d, %q", code, stdout)
	}
	older := put("plan-older.md", "## Steps\n- [ ] 1. Old\n", 2*time.Hour)
	newer := put("plan-newer.md", "## Steps\n\n### Ship\n- [x] 1. One\n- [ ] 2. Two\n  and more\n- [ ] 3. Three\n", time.Hour)
	notes := put("notes.md", "# Notes\n", 0)
	escapes := put("odd\x1b.md", "## Steps\n- [ ] 1. One\x1b]0;title\x07\n  \x1b[2Jtwo\n", 3*time.Hour)
	for _, tt := range []struct {
		args []string
		want string
	}{
		{nil, newer + "\nstep 2 of 3, at line 5, under \"Ship\"; 2 left\n\n- [ ] 2. Two\n  and more\n\nalso open:\n  " + older + "\n  " + strconv.Quote(escapes) + "\n"},
		{[]string{escapes}, strconv.Quote(escapes) + "\nstep 1 of 1, at line 2; 1 left\n\n- [ ] 1. One]0;title\n  [2Jtwo\n"},
		{[]string{".claude/plans/plan-older.md"}, older + "\nstep 1 of 1, at line 2; 1 left\n\n- [ ] 1. Old\n"},
		{[]string{done}, done + "\nno step is open; all 2 are ticked\n"},
		{[]string{notes}, notes + "\nno step is open; the plan has no checklist\n"},
	} {
		if code, stdout, stderr := call(t, cmdPlan, root, tt.args...); code != 0 || stdout != tt.want {
			t.Errorf("%v: exit %d, stdout\n%s\nwant\n%s\nstderr %q", tt.args, code, stdout, tt.want, stderr)
		}
	}
	for _, args := range [][]string{{"-x"}, {"a", "b"}} {
		if code, _, stderr := call(t, cmdPlan, root, args...); code != 2 || !strings.Contains(stderr, "plan [file]") {
			t.Errorf("%v: exit %d, stderr %q", args, code, stderr)
		}
	}
	if code, stdout, stderr := call(t, cmdPlan, root, "gone.md"); code != 1 || stdout != "" || !strings.Contains(stderr, "gone.md") {
		t.Errorf("a missing file: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

// Every project's plans land in the shared folder, so its newest one may be
// another project's. A project's own folder can be a link to it.
func TestPlanNeverReadsTheSharedFolder(t *testing.T) {
	t.Parallel()
	root := gitInit(t, filepath.Join(tmp(t), "repo"))
	claude := filepath.Join(tmp(t), ".claude")
	testutil.Put(t, claude, "plans/plan-other.md", "## Steps\n- [ ] 1. Theirs\n")
	for _, linked := range []bool{false, true} {
		if linked {
			mkdir(t, filepath.Join(root, ".claude"))
			if err := os.Symlink(filepath.Join(claude, "plans"), filepath.Join(root, ".claude", "plans")); err != nil {
				t.Fatal(err)
			}
		}
		var stdout, stderr strings.Builder
		code := cmdPlan(&env{paths: config.Paths{ClaudeDir: claude}, stdout: &stdout, stderr: &stderr, cwd: root}, nil)
		if code != 1 || stdout.Len() > 0 || !strings.Contains(stderr.String(), "no plans folder") {
			t.Errorf("linked %v: exit %d, stdout %q, stderr %q", linked, code, stdout.String(), stderr.String())
		}
	}
}
