package rotate

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

const finishedPlan = "# Plan\n\n## Steps\n\n- [x] 1. One.\n- [X] 2. Two.\n"

// planProject is a registered repo under home, and its plans folder.
func planProject(t *testing.T, home string, paths config.Paths) (repo, plans string) {
	t.Helper()
	repo = filepath.Join(home, "proj")
	testutil.Git(t, home, "init", "-q", "-b", "main", repo)
	scratch := filepath.Join(repo, ".claude", "scratch")
	testutil.Mkdir(t, scratch)
	testutil.Write(t, paths.ScratchRegistry(), scratch+"\n")
	plans = filepath.Join(repo, ".claude", "plans")
	testutil.Mkdir(t, plans)
	return repo, plans
}

// putPlan writes a plan last changed age ago.
func putPlan(t *testing.T, path, body string, age time.Duration) {
	t.Helper()
	testutil.Write(t, path, body)
	testutil.Age(t, age, path)
}

func TestRunDeletesOnlyAFinishedPlanPast14Days(t *testing.T) {
	t.Parallel()
	const old = 15 * day
	tests := []struct {
		name  string
		body  string                                    // of a.md, 15 days old
		setup func(t *testing.T, repo, plans, a string) // after a.md is written
		gone  bool
	}{
		{name: "every box ticked", body: finishedPlan, gone: true},
		{name: "13 days old", body: finishedPlan, setup: func(t *testing.T, _, _, a string) { testutil.Age(t, 13*day, a) }},
		{name: "an open step", body: "## Steps\n\n- [x] 1. One.\n- [ ] 2. Two.\n"},
		{name: "an open box outside its steps", body: finishedPlan + "\n## Later\n\n- [ ] Tell the team.\n"},
		{name: "an open box in a numbered list", body: finishedPlan + "\n## Later\n\n1. [ ] Tell the team.\n"},
		{name: "an open box in a quote", body: finishedPlan + "\n> - [ ] Tell the team.\n"},
		{name: "an open box in a table", body: finishedPlan + "\n| [ ] | Tell the team |\n"},
		{name: "a box marked in progress", body: finishedPlan + "\n- [~] 3. Three.\n"},
		{name: "a box with nothing in it", body: finishedPlan + "\n- [] 3. Three.\n"},
		{name: "a box of two spaces", body: finishedPlan + "\n- [  ] 3. Three.\n"},
		{name: "a box holding a word", body: finishedPlan + "\n- [WIP] 3. Three.\n"},
		{name: "a box holding a word, then a colon", body: finishedPlan + "\n- [WIP]: Three.\n"},
		{name: "a box holding two words", body: finishedPlan + "\n- [in progress] 3. Three.\n"},
		{name: "a bold box holding a word", body: finishedPlan + "\n- **[TODO]** 3. Three.\n"},
		{name: "a box holding a word in a table", body: finishedPlan + "\n| 3 | [WIP] | Three |\n"},
		{name: "an open ballot box", body: finishedPlan + "\n- \u2610 3. Three.\n"},
		{name: "links in a list and a table", body: finishedPlan + "\n- [The docs](https://example.com)\n- [The spec][spec]\n\n| [A page](a.html) |\n\n[spec]: https://example.com\n", gone: true},
		{name: "Go's empty brackets in its text", body: finishedPlan + "\nReturns `[]string`.\n", gone: true},
		{name: "no boxes", body: "# Notes\n\nNothing to tick.\n"},
		{name: "ticked boxes only in an example", body: "# Notes\n\n```markdown\n- [x] 1. One.\n```\n"},
		{name: "a file that can't be read", body: finishedPlan, setup: func(t *testing.T, _, _, a string) {
			if err := os.Chmod(a, 0); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "an open plan names it", body: finishedPlan, setup: func(t *testing.T, _, plans, _ string) {
			testutil.Write(t, filepath.Join(plans, "b.md"), "Follows a.md.\n\n- [ ] 1. One.\n")
		}},
		{name: "a finished plan names it", body: finishedPlan, gone: true, setup: func(t *testing.T, _, plans, _ string) {
			testutil.Write(t, filepath.Join(plans, "b.md"), "Follows a.md.\n\n- [x] 1. One.\n")
		}},
		{name: "a plan beside it can't be read", body: finishedPlan, setup: func(t *testing.T, _, plans, _ string) {
			if err := os.Symlink(filepath.Join(plans, "nowhere"), filepath.Join(plans, "b.md")); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "git tracks it", body: finishedPlan, setup: func(t *testing.T, repo, _, a string) { testutil.Git(t, repo, "add", "-f", a) }},
		{name: "git ignores it", body: finishedPlan, gone: true, setup: func(t *testing.T, repo, _, _ string) {
			testutil.Write(t, filepath.Join(repo, ".gitignore"), ".claude/\n")
		}},
		{name: "no repo to ask", body: finishedPlan, setup: func(t *testing.T, repo, _, _ string) {
			if err := os.RemoveAll(filepath.Join(repo, ".git")); err != nil {
				t.Fatal(err)
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			home := physicalTemp(t)
			paths := kitHome(t, home)
			repo, plans := planProject(t, home, paths)
			a := filepath.Join(plans, "a.md")
			putPlan(t, a, tt.body, old)
			if tt.setup != nil {
				tt.setup(t, repo, plans, a)
			}
			rotate(t, paths, home)
			if gone := !exists(a); gone != tt.gone {
				t.Errorf("a.md gone %v, want %v", gone, tt.gone)
			}
			if logged := exists(rotateLog(paths)) && strings.Contains(testutil.Read(t, rotateLog(paths)), "deleted "+a+"\n"); logged != tt.gone {
				t.Errorf("rotate log lists a.md %v, want %v", logged, tt.gone)
			}
		})
	}
}

// Only a real .claude/plans of a project's own is looked at, and only the .md
// files directly in it.
func TestRunLeavesPlansOutsideAProjectsPlansFolder(t *testing.T) {
	t.Parallel()
	link := func(t *testing.T, to, from string) {
		t.Helper()
		if err := os.Symlink(to, from); err != nil {
			t.Fatal(err)
		}
	}
	tests := map[string]func(t *testing.T, home, plans string, paths config.Paths) (kept string){
		"a folder inside it": func(t *testing.T, _, plans string, _ config.Paths) string {
			return filepath.Join(plans, "done", "a.md")
		},
		"another kind of file": func(t *testing.T, _, plans string, _ config.Paths) string {
			return filepath.Join(plans, "a.txt")
		},
		"a linked plans folder": func(t *testing.T, home, plans string, _ config.Paths) string {
			if err := os.Remove(plans); err != nil {
				t.Fatal(err)
			}
			testutil.Mkdir(t, filepath.Join(filepath.Dir(plans), "elsewhere"))
			link(t, "elsewhere", plans)
			return filepath.Join(filepath.Dir(plans), "elsewhere", "a.md")
		},
		"a scratch folder outside .claude": func(t *testing.T, _, plans string, paths config.Paths) string {
			repo := filepath.Dir(filepath.Dir(plans))
			testutil.Mkdir(t, filepath.Join(repo, "scratch"))
			testutil.Write(t, paths.ScratchRegistry(), filepath.Join(repo, "scratch")+"\n")
			return filepath.Join(repo, "plans", "a.md")
		},
		"the config folder's own plans": func(t *testing.T, home, _ string, paths config.Paths) string {
			testutil.Git(t, home, "init", "-q")
			testutil.Write(t, paths.ScratchRegistry(), paths.ScratchHome()+"\n")
			return filepath.Join(paths.PlansHome(), "a.md")
		},
		"the default config folder's plans": func(t *testing.T, home, _ string, paths config.Paths) string {
			testutil.Git(t, home, "init", "-q")
			testutil.Mkdir(t, filepath.Join(home, ".claude", "scratch"))
			testutil.Write(t, paths.ScratchRegistry(), filepath.Join(home, ".claude", "scratch")+"\n")
			return filepath.Join(home, ".claude", "plans", "a.md")
		},
	}
	for name, setup := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			home := physicalTemp(t)
			paths := kitHome(t, filepath.Join(home, "other")) // so its plans aren't the default ones
			_, plans := planProject(t, home, paths)
			kept := setup(t, home, plans, paths)
			putPlan(t, kept, finishedPlan, 40*day)
			rotate(t, paths, home)
			if !exists(kept) {
				t.Errorf("%s was deleted", kept)
			}
		})
	}
}

// scratch_days sets nothing for plans: neither 0 nor a long window moves the
// 14 days.
func TestAPlansWindowIgnoresTheScratchWindow(t *testing.T) {
	t.Parallel()
	for _, days := range []int{0, 90} {
		home := physicalTemp(t)
		paths := kitHome(t, home)
		_, plans := planProject(t, home, paths)
		putPlan(t, filepath.Join(plans, "new.md"), finishedPlan, 13*day)
		putPlan(t, filepath.Join(plans, "old.md"), finishedPlan, 15*day)
		Run(paths, home, days, false, io.Discard, io.Discard)
		wantFiles(t, plans, []string{"old.md"}, []string{"new.md"})
	}
}

func TestDailyDeletesAFinishedPlan(t *testing.T) {
	t.Parallel()
	home := physicalTemp(t)
	paths := kitHome(t, home)
	_, plans := planProject(t, home, paths)
	putPlan(t, filepath.Join(plans, "a.md"), finishedPlan, 15*day)
	Daily(paths, home, 14, time.Now())
	wantFiles(t, plans, []string{"a.md"}, nil)
}

func TestADryRunListsAFinishedPlanAndKeepsIt(t *testing.T) {
	t.Parallel()
	home := physicalTemp(t)
	paths := kitHome(t, home)
	_, plans := planProject(t, home, paths)
	putPlan(t, filepath.Join(plans, "a.md"), finishedPlan, 15*day)
	var stdout strings.Builder
	Run(paths, home, 14, true, &stdout, io.Discard)
	wantFiles(t, plans, nil, []string{"a.md"})
	wantOutput(t, stdout.String(), []string{"would prune 1 finished plan(s) older than 14d from " + plans}, nil)
	testutil.Has(t, testutil.Read(t, rotateLog(paths)), "would-delete "+filepath.Join(plans, "a.md")+"\n")
}

// A git hook names its own repo and index to all it starts, where git would
// call a tracked plan untracked.
func TestRunKeepsPlansWhenTheEnvironmentNamesAnotherIndex(t *testing.T) {
	home := physicalTemp(t)
	paths := kitHome(t, home)
	repo, plans := planProject(t, home, paths)
	a := filepath.Join(plans, "a.md")
	putPlan(t, a, finishedPlan, 15*day)
	testutil.Git(t, repo, "add", "-f", a)
	t.Setenv("GIT_INDEX_FILE", filepath.Join(home, "empty-index"))
	rotate(t, paths, home)
	wantFiles(t, plans, nil, []string{"a.md"})
}
