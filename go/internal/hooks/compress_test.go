package hooks

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/cache"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

const (
	// easyTop is a short top, which a plan and a report need.
	easyTop = "# Plan\n\n## TL;DR\n\n- **Result:** It works.\n- **Decide:** none\n- **Risks:** none\n- **Numbers:** 4 steps\n\n"
	// longList is one item past the limit.
	longList = "- a\n- b\n- c\n- d\n- e\n- f\n- g\n- h\n"
	hardRule = "rule  easy-read"
)

// route is one way a text is sent: what a message calls it, whether it needs a
// short top, and whether the next text there is a new one.
type route struct {
	where, then string
	top, rearm  bool
	send        func(t *testing.T, k *sandbox, text string) result
}

func scratchPath(k *sandbox, name string) string {
	return filepath.Join(k.home, "proj", ".claude", "scratch", name)
}

func planExit(k *sandbox, text string) map[string]any {
	return toolCall("ExitPlanMode", map[string]any{"plan": text, "planFilePath": filepath.Join(k.home, "proj", ".claude", "plans", "p.md")})
}

// routes are the five a hard-to-read text is held on.
var routes = map[string]route{
	"a plan": {"the plan p.md", "call ExitPlanMode again", true, false, func(t *testing.T, k *sandbox, text string) result {
		t.Helper()
		if read(t, k.paths.Overlay) == "" {
			k.set("")
		}
		return k.run("plan-dispatch", planExit(k, text))
	}},
	"a scratch report": {"impact-auth.md", "write the report again", true, false, func(_ *testing.T, k *sandbox, text string) result {
		return k.run("guard-dispatch", toolCall("Write", map[string]any{"file_path": scratchPath(k, "impact-auth.md"), "content": text}))
	}},
	"a scratch report a command writes": {"impact-auth.md", "write the report again", true, false, func(t *testing.T, k *sandbox, text string) result {
		t.Helper()
		path := scratchPath(k, "impact-auth.md")
		testutil.Write(t, path, text)
		return k.run("bash-reports", map[string]any{"hook_event_name": "PostToolUse", "session_id": "s", "tool_name": "Bash"}, path)
	}},
	"a connector post": {"the mcp__chat__send_message input", "send it again", false, true, func(_ *testing.T, k *sandbox, text string) result {
		return k.run("connector-dispatch", toolCall("mcp__chat__send_message", map[string]any{"channel": "C1", "text": text}))
	}},
	"a gh post": {"gh pr comment --body", "send it again", false, true, func(_ *testing.T, k *sandbox, text string) result {
		return k.run("check-post", toolCall("Bash", map[string]any{"command": "gh"}), text, "gh pr comment --body")
	}},
}

// set overlays one setting, with plan-critic off so a plan reaches the check.
func (k *sandbox) set(line string) {
	k.t.Helper()
	k.overlay("disabled_rules: [plan-critic]\n" + line + "\n")
}

func (r result) sentBack() bool { return r.Status == 2 || strings.Contains(r.Stdout, denied) }

func TestCheckCompressSendsAHardTextBackOnce(t *testing.T) {
	t.Parallel()
	for name, tt := range routes {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			k := newSandbox(t)
			hard := easyTop + "## Steps\n\n" + longList
			r := tt.send(t, k, hard)
			if !r.sentBack() {
				t.Fatalf("a hard text went through:\n%s", r.Output)
			}
			r.Has(t, tt.where+" is hard to read", "long list, 8 items", tt.then, hardRule)
			r.Lacks(t, "unchanged")
			if again := tt.send(t, k, hard); again.sentBack() {
				t.Errorf("the next text went back too:\n%s", again.Output)
			}
			if third := tt.send(t, k, hard); third.sentBack() != tt.rearm {
				t.Errorf("the third text sent back: %v, want %v", third.sentBack(), tt.rearm)
			}
		})
	}
}

func TestCheckCompressPassesAnEasyText(t *testing.T) {
	t.Parallel()
	packed := "Run `a`, `b`, `c`, and `d`. "
	for name, text := range map[string]string{
		"an easy text":                easyTop + "## Steps\n\nOne thing changed.\n",
		"two packed sentences":        easyTop + "## Steps\n\n" + packed + packed + "\n",
		"a blank text":                "\n",
		"a long list in a code block": easyTop + "```text\n" + longList + "```\n",
	} {
		for route, tt := range routes {
			t.Run(name+", as "+route, func(t *testing.T) {
				t.Parallel()
				if r := tt.send(t, newSandbox(t), text); r.sentBack() {
					t.Errorf("sent back:\n%s", r.Output)
				}
			})
		}
	}
}

func TestCheckCompressWantsATopOnlyInAPlanOrReport(t *testing.T) {
	t.Parallel()
	for name, tt := range routes {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := tt.send(t, newSandbox(t), "One thing changed.\n")
			if r.sentBack() != tt.top {
				t.Fatalf("sent back: %v, want %v:\n%s", r.sentBack(), tt.top, r.Output)
			}
			if tt.top {
				r.Has(t, "no short top", "Result, Decide, Risks, Numbers")
			}
		})
	}
}

func TestCheckCompressLeavesTheseAlone(t *testing.T) {
	t.Parallel()
	hard := longList
	write := func(name string) func(k *sandbox) result {
		return func(k *sandbox) result {
			return k.run("guard-dispatch", toolCall("Write", map[string]any{"file_path": scratchPath(k, name), "content": hard}))
		}
	}
	post := func(input map[string]any) func(k *sandbox) result {
		return func(k *sandbox) result {
			return k.run("connector-dispatch", toolCall("mcp__site__publish_page", input))
		}
	}
	for name, send := range map[string]func(k *sandbox) result{
		"an agent's hand-back":       func(k *sandbox) result { return k.run("handback-dispatch", handback("a1", hard)) },
		"an agent's closing message": func(k *sandbox) result { return k.run("subagent-dispatch", subagentStop("a1", hard, false)) },
		"a PR draft":                 write("pr-description-x.md"),
		"a runbook":                  write("runbook-x.md"),
		"brainstorm notes":           write("brainstorm-x.md"),
		"a report's raw file":        write("impact-auth/impact-raw.md"),
		"a source doc": func(k *sandbox) result {
			return k.run("guard-dispatch", toolCall("Write", map[string]any{"file_path": filepath.Join(k.home, "proj", "docs", "impact-x.md"), "content": hard}))
		},
		"a connector read": func(k *sandbox) result {
			return k.run("connector-dispatch", toolCall("mcp__chat__search_messages", map[string]any{"query": hard}))
		},
		"a page's HTML":               post(map[string]any{"title": "Counts", "content": "<!DOCTYPE html>\n<style>\nbody { a: 1 }\n</style>\n" + strings.Repeat("word ", 90)}),
		"a post's JSON":               post(map[string]any{"rows": `{"a": "` + strings.Repeat("word ", 90) + `"}`}),
		"a post's JSON array":         post(map[string]any{"blocks": ` [{"a": "` + strings.Repeat("word ", 90) + `"}]`}),
		"many short fields in a post": post(map[string]any{"rows": strings.Fields(strings.Repeat("one-cell ", 400))}),
		"the text an edit matches":    post(map[string]any{"edits": []any{map[string]any{"old_text": strings.Repeat("word ", 90), "new_text": "Short."}}}),
		"a query":                     post(map[string]any{"query": "select " + strings.Repeat("a, ", 90) + "b from t"}),
		"a diagram's source":          post(map[string]any{"mermaidSyntax": "flowchart LR\n" + strings.Repeat("a[one step] --> b[the next step]\n", 20)}),
		"a post of short lines":       post(map[string]any{"text": strings.Repeat("One more line that the reader sees by itself.\n", 12)}),
		"a post of bullet characters": post(map[string]any{"text": "What changed today\n" + strings.Repeat("\u2022 One more line that the reader sees by itself, as an item.\n", 6)}),
		"the rule turned off": func(k *sandbox) result {
			k.overlay("disabled_rules: [easy-read]\n")
			return write("impact-auth.md")(k)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if r := send(newSandbox(t)); strings.Contains(r.Output, "hard to read") {
				t.Errorf("sent back:\n%s", r.Output)
			}
		})
	}
}

// A post opening with a tag that isn't a page still gets read: a mention, a
// link in Slack's form, and a PR template's comment.
func TestCheckCompressReadsAPostThatOnlyOpensLikeMarkup(t *testing.T) {
	t.Parallel()
	for _, open := range []string{"<@U123> look", "<https://a.example/x|the run>", "<!-- what changed -->", "[the run](https://a.example/x)"} {
		r := newSandbox(t).run("connector-dispatch", toolCall("mcp__chat__send_message", map[string]any{"text": open + "\n\n" + longList}))
		r.Denied(t)
		r.Has(t, "long list, 8 items")
	}
}

func TestCheckCompressWaitsForThePlansReview(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	first := k.run("plan-dispatch", planExit(k, longList))
	first.Denied(t)
	first.Has(t, criticAsk)
	first.Lacks(t, "hard to read")
	second := k.run("plan-dispatch", planExit(k, longList))
	second.Denied(t)
	second.Has(t, "hard to read")
}

func TestCheckCompressNamesTheFirstFew(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	r := k.run("connector-dispatch", toolCall("mcp__chat__send_message", map[string]any{"text": strings.Repeat("Run `a`, `b`, `c`, and `d`.\n\n", 12)}))
	r.Denied(t)
	r.Has(t, "line 1", "line 15", "4 more")
	r.Lacks(t, "line 17")
}

// A text sent back twice at most: once for how it reads, and once more when its
// rewrite lost a fact.
func TestCheckCompressSendsBackARewriteThatLostFacts(t *testing.T) {
	t.Parallel()
	const (
		hard, lost, passes = "hard to read", "lost", ""

		first   = easyTop + "It took 88 s in `a.go`.\n\n" + longList
		kept    = easyTop + "It took 88 s in `a.go`.\n"
		dropped = easyTop + "It was slow.\n"
		leftOut = dropped + "\n## Left out\n\n- 88 s in `a.go`, from an old run\n"
	)
	type step struct{ text, want string }
	for name, steps := range map[string][]step{
		"a rewrite that kept each fact":     {{first, hard}, {kept, passes}},
		"a rewrite that lost two":           {{first, hard}, {dropped, lost}, {kept, passes}},
		"a rewrite that lost them twice":    {{first, hard}, {dropped, lost}, {dropped, passes}},
		"facts named as left out":           {{first, hard}, {leftOut, passes}},
		"facts named as left out when told": {{first, hard}, {dropped, lost}, {leftOut, passes}},
		"the same text again":               {{first, hard}, {first, passes}},
		"an easy text cut later":            {{kept, passes}, {dropped, passes}},
	} {
		for route, tt := range routes {
			t.Run(name+", as "+route, func(t *testing.T) {
				t.Parallel()
				k := newSandbox(t)
				for i, s := range steps {
					r := tt.send(t, k, s.text)
					if r.sentBack() != (s.want != "") {
						t.Fatalf("text %d sent back: %v, want %q:\n%s", i+1, r.sentBack(), s.want, r.Output)
					}
					r.Has(t, s.want)
					if s.want == lost {
						r.Has(t, tt.where+" lost 2 fact(s)", "number", "88", "code", "a.go", tt.then, hardRule)
						r.Lacks(t, "unchanged")
						// Only a document has room for what it left out.
						if strings.Contains(r.Output, "Left out") != tt.top {
							t.Errorf("offers a Left out list: %v, want %v:\n%s", !tt.top, tt.top, r.Output)
						}
					}
				}
			})
		}
	}
	t.Run("a section cut after the rewrite passed", func(t *testing.T) {
		t.Parallel()
		for name, tt := range routes {
			if k := newSandbox(t); tt.top {
				tt.send(t, k, first)
				tt.send(t, k, kept)
				if r := tt.send(t, k, dropped); r.sentBack() {
					t.Errorf("%s: sent back:\n%s", name, r.Output)
				}
			}
		}
	})
}

func TestCheckCompressComparesOnlyARewrite(t *testing.T) {
	t.Parallel()
	const hard = "The deploy took 88 s on the staging cluster today.\n\n" + longList
	send := func(k *sandbox, session, text string) result {
		p := toolCall("mcp__chat__send_message", map[string]any{"text": text})
		p["session_id"] = session
		return k.run("connector-dispatch", p)
	}
	t.Run("another session's post", func(t *testing.T) {
		t.Parallel()
		k := newSandbox(t)
		send(k, "s1", hard).Denied(t)
		send(k, "s2", "The deploy took long on the staging cluster today.").Allowed(t)
	})
	t.Run("a post on something else, and then the rewrite", func(t *testing.T) {
		t.Parallel()
		k := newSandbox(t)
		send(k, "s", hard).Denied(t)
		send(k, "s", "Lunch moved upstairs, bring your badge.").Allowed(t)
		send(k, "s", "The deploy took long on the staging cluster today.").Has(t, "lost 1 fact(s)", "88")
	})
	t.Run("a hard post on something else", func(t *testing.T) {
		t.Parallel()
		k := newSandbox(t)
		send(k, "s", hard).Denied(t)
		send(k, "s", "Lunch moved upstairs, bring your badge.\n\n"+strings.ReplaceAll(longList, "- ", "* menu ")).Has(t, "hard to read")
	})
	t.Run("a shorter rewrite is still the same post", func(t *testing.T) {
		t.Parallel()
		k := newSandbox(t)
		send(k, "s", "The deploy took 88 s. "+strings.Repeat("Nobody had seen that before, whichever cluster they looked at. ", 8)).Denied(t)
		send(k, "s", "The deploy took long.").Has(t, "lost 1 fact(s)", "88")
	})
	t.Run("a post with no word to compare", func(t *testing.T) {
		t.Parallel()
		k := newSandbox(t)
		send(k, "s", hard).Denied(t)
		send(k, "s", "OK :)").Allowed(t)
	})
	t.Run("a post with no word to compare, sent again", func(t *testing.T) {
		t.Parallel()
		k := newSandbox(t)
		send(k, "s", longList).Denied(t)
		send(k, "s", longList).Allowed(t)
	})
	t.Run("a like post with facts of its own", func(t *testing.T) {
		t.Parallel()
		k := newSandbox(t)
		send(k, "s", hard).Denied(t)
		send(k, "s", "The deploy took 45 s on the staging cluster today.").Allowed(t)
	})
	t.Run("two posts sent back, and then both rewrites", func(t *testing.T) {
		t.Parallel()
		k := newSandbox(t)
		send(k, "s", hard).Denied(t)
		send(k, "s", "Lunch moved upstairs to room 12, bring your badge.\n\n"+longList).Has(t, "hard to read")
		send(k, "s", "The deploy took long on the staging cluster today.").Has(t, "lost 1 fact(s)", "88")
		send(k, "s", "Lunch moved upstairs, bring your badge.").Has(t, "lost 1 fact(s)", "12")
		send(k, "s", "The deploy took 88 s on the staging cluster today.").Allowed(t)
		send(k, "s", "Lunch moved upstairs to room 12, bring your badge.").Allowed(t)
	})
	t.Run("tickets from one template", func(t *testing.T) {
		t.Parallel()
		k := newSandbox(t)
		ticket := func(title, text string) result {
			return k.run("connector-dispatch", toolCall("mcp__tracker__save_issue", map[string]any{"title": title, "description": text}))
		}
		ticket("Login is slow", "The page needs work, it takes 88 s.\n\n"+longList).Denied(t)
		ticket("Logout is slow", "The page needs work.").Allowed(t)
		r := ticket("Signup is slow", "The page needs work.\n\n"+longList)
		r.Has(t, "hard to read")
		r.Lacks(t, "lost")
		ticket("Login is slow", "The page needs work.").Has(t, "lost 1 fact(s)", "88")
	})
	t.Run("an edit, one of several", func(t *testing.T) {
		t.Parallel()
		k := newSandbox(t)
		path := scratchPath(k, "impact-auth.md")
		testutil.Write(t, path, easyTop+"It took 88 s.\n")
		edit := func(old, text string) result {
			return k.run("guard-dispatch", toolCall("Edit", map[string]any{"file_path": path, "old_string": old, "new_string": text}))
		}
		edit("It took 88 s.\n", "It took 88 s.\n\n"+longList).Has(t, "hard to read")
		edit("It took 88 s.\n", "It was slow.\n").Allowed(t)
		k.run("guard-dispatch", toolCall("Write", map[string]any{"file_path": path, "content": easyTop + "It was slow.\n"})).Has(t, "lost 1 fact(s)", "88")
	})
	t.Run("a page's markup holds no fact", func(t *testing.T) {
		t.Parallel()
		k := newSandbox(t)
		page := func(text, width string) result {
			return k.run("connector-dispatch", toolCall("mcp__site__publish_page", map[string]any{"note": text, "page": "<p style=\"width: " + width + "\">x</p>"}))
		}
		page(hard, "640").Denied(t)
		page("The deploy took 88 s on the staging cluster today.", "320").Allowed(t)
	})
}

// The record holds the text that went back, so only its user can read it, and a
// closed one holds none.
func TestCheckCompressKeepsItsRecordPrivate(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	send := func(text string) result { return routes["a scratch report"].send(t, k, text) }
	send(easyTop + longList).Denied(t)
	files, _ := filepath.Glob(filepath.Join(k.paths.CacheDir(), cache.Compress, "*"))
	if len(files) != 1 {
		t.Fatalf("records: %v", files)
	}
	info, err := os.Stat(files[0])
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("mode %v, %v", info.Mode(), err)
	}
	send(easyTop).Allowed(t)
	if data := read(t, files[0]); strings.Contains(data, "It works") {
		t.Errorf("a closed record holds the text: %s", data)
	}
}

func TestCheckCompressPassesOnARecordItCannotRead(t *testing.T) {
	t.Parallel()
	for name, tt := range routes {
		k := newSandbox(t)
		tt.send(t, k, easyTop+longList)
		files, _ := filepath.Glob(filepath.Join(k.paths.CacheDir(), cache.Compress, "*"))
		if len(files) != 1 {
			t.Fatalf("%s: records: %v", name, files)
		}
		testutil.Write(t, files[0], "sent-back")
		if r := tt.send(t, k, easyTop+"It was slow.\n"); r.sentBack() {
			t.Errorf("%s: sent back:\n%s", name, r.Output)
		}
	}
}

func TestCheckCompressLogsATextResentUnchanged(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	send := routes["a plan"].send
	send(t, k, longList)
	send(t, k, longList)
	if log := read(t, k.paths.LogFile("guards")); strings.Count(log, `"event":"resent"`) != 1 {
		t.Errorf("want one resent event:\n%s", log)
	}
}

// One deny names every reason a plan goes back for, and another check's reason
// can be a fact to cut.
func TestCheckCompressLetsAnotherCheckCutAFact(t *testing.T) {
	t.Parallel()
	const hard, fixed = easyTop + "The loader is at src/gone.go:9.\n\n" + longList, easyTop + "The loader is gone.\n"
	exit := func(k *sandbox, dir, text string) result {
		p := planExit(k, text)
		p["cwd"] = dir
		return k.run("plan-dispatch", p)
	}
	t.Run("a citation that doesn't resolve", func(t *testing.T) {
		t.Parallel()
		k := newSandbox(t)
		k.overlay("disabled_rules: [plan-critic]\n")
		dir := repo(t, t.TempDir())
		testutil.Put(t, dir, "src/a.go", "package a\n")
		exit(k, dir, hard).Has(t, "hard to read", "don't resolve")
		exit(k, dir, fixed).Allowed(t)
	})
	t.Run("a claim nothing confirms", func(t *testing.T) {
		t.Parallel()
		k := newSandbox(t)
		k.verifier("disabled_rules: [plan-critic, citations]\n", claim)
		dir := t.TempDir()
		exit(k, dir, easyTop+claim+" It took 88 s.\n\n"+longList).Has(t, "hard to read", "nothing in the session confirms")
		exit(k, dir, easyTop+"Foo was renamed.\n").Allowed(t)
	})
	t.Run("a claim in a plan that reads well leaves the next one to be read", func(t *testing.T) {
		t.Parallel()
		k := newSandbox(t)
		k.verifier("disabled_rules: [plan-critic, citations]\n", claim)
		dir := t.TempDir()
		exit(k, dir, easyTop+claim).Lacks(t, "hard to read")
		exit(k, dir, easyTop+longList).Has(t, "hard to read")
	})
}

// With a word budget set, the two checks take turns on one text. Neither may ask
// again for what it asked, or for what the other had cut.
func TestCheckCompressAndCheckSizeAskOnceEach(t *testing.T) {
	t.Parallel()
	const (
		size, hard, passes = "rule  size", "hard to read", ""

		short = "It took 88 s in all.\n\n" + longList
		grown = "It took 88 s in all. It all took 88 s. It all took 88 s. It all took 88 s. It all took 88 s.\n"
		cut   = "It took long in all.\n"
	)
	long := strings.ReplaceAll(longList, "- ", "- one more ")
	type step struct{ text, want string }
	for name, steps := range map[string][]step{
		"one text over both limits":         {{long, size}, {long, hard}, {long, passes}},
		"a rewrite that grew, and then cut": {{short, hard}, {grown, passes}, {cut, passes}},
	} {
		for route, tt := range routes {
			if tt.top {
				continue
			}
			t.Run(name+", as "+route, func(t *testing.T) {
				t.Parallel()
				k := newSandbox(t)
				k.set("size_budgets: {post: 16}\nreply_slack: none")
				for i, s := range steps {
					r := tt.send(t, k, s.text)
					if r.sentBack() != (s.want != "") {
						t.Fatalf("text %d sent back: %v, want %q:\n%s", i+1, r.sentBack(), s.want, r.Output)
					}
					r.Has(t, s.want)
				}
			})
		}
	}
	t.Run("a report cut for its length", func(t *testing.T) {
		t.Parallel()
		k := newSandbox(t)
		k.set("size_budgets: {scratch: 30}\nreply_slack: none")
		send := func(text string) result {
			return k.run("guard-dispatch", toolCall("Write", map[string]any{"file_path": scratchPath(k, "explore-x.md"), "content": easyTop + text}))
		}
		send(short).Has(t, hard)
		send(grown).Has(t, size)
		send(cut).Allowed(t)
	})
}

// Each easy_read level sends back a text the level below it lets through.
func TestEasyReadSetsHowStrictTheCheckIs(t *testing.T) {
	t.Parallel()
	// packed is 3 packed sentences among so many.
	packed := func(sentences int) string {
		return strings.Repeat("Run `a`, `b`, `c`, and `d` now.\n\n", 3) + strings.Repeat("Then it stops there.\n\n", sentences-3)
	}
	const fact = "It took 88 s.\n\n"
	// levels are in order, the least strict first.
	levels := []string{"off", "light", "standard", "strict"}
	for name, tc := range map[string]struct {
		text string
		from string // the least strict level that sends it back, "" for none
		top  bool   // lacks a short top, so it's tried as a plan alone
	}{
		"over 1 in 4 packed":  {text: packed(8), from: "light"},
		"over 1 in 5 packed":  {text: packed(12), from: "standard"},
		"over 1 in 10 packed": {text: packed(16), from: "strict"},
		"fewer":               {text: packed(30)},
		"a long list":         {text: longList, from: "standard"},
		"a long block":        {text: strings.Repeat("The gate reads one file for each step. ", 8), from: "standard"},
		"waste words":         {text: "In order to fix this, we actually had to add a cache. It is basically a very simple map.\n", from: "standard"},
		"no short top":        {text: "One thing changed.\n", from: "light", top: true},
	} {
		for route, tt := range routes {
			if tc.top && !tt.top {
				continue
			}
			t.Run(name+", as "+route, func(t *testing.T) {
				t.Parallel()
				for i, level := range levels {
					k := newSandbox(t)
					text := easyTop + "## Steps\n\n" + tc.text
					if tc.top {
						text = tc.text
					}
					k.set("easy_read: " + level)
					r := tt.send(t, k, text)
					if want := tc.from != "" && i >= slices.Index(levels, tc.from); r.sentBack() != want {
						t.Errorf("%s: sent back %v, want %v:\n%s", level, r.sentBack(), want, r.Output)
					}
				}
			})
		}
	}
	t.Run("light names a long list beside what sends the text back", func(t *testing.T) {
		t.Parallel()
		k := newSandbox(t)
		k.set("easy_read: light")
		routes["a plan"].send(t, k, longList).Has(t, "no short top", "long list, 8 items")
	})
	t.Run("light sends back a rewrite that lost a fact", func(t *testing.T) {
		t.Parallel()
		for name, tt := range routes {
			k := newSandbox(t)
			k.set("easy_read: light")
			tt.send(t, k, easyTop+"## Steps\n\n"+fact+packed(8)).Has(t, "hard to read")
			if r := tt.send(t, k, easyTop+"## Steps\n\nIt was slow. Run it now. Then it stops there.\n"); !r.sentBack() {
				t.Errorf("%s: a lost fact went through:\n%s", name, r.Output)
			}
		}
	})
	t.Run("off stops the chat note, and standard doesn't", func(t *testing.T) {
		t.Parallel()
		for level, named := range map[string]bool{"off": false, "light": false, "standard": true, "strict": true} {
			k := newSandbox(t)
			k.overlay("easy_read: " + level + "\n")
			k.run("chat-compress", chatStop(longList))
			if r := k.run("chat-compress", chatPrompt); strings.Contains(r.Output, "hard to read") != named {
				t.Errorf("%s: named %v, want %v", level, !named, named)
			}
		}
	})
	t.Run("a preset picks the level of its name", func(t *testing.T) {
		t.Parallel()
		for preset, back := range map[string]bool{"light": false, "standard": true, "strict": true} {
			k := newSandbox(t)
			k.set("preset: " + preset)
			r := routes["a connector post"].send(t, k, longList)
			if r.sentBack() != back {
				t.Errorf("%s: sent back %v, want %v:\n%s", preset, r.sentBack(), back, r.Output)
			}
		}
		k := newSandbox(t)
		k.set("preset: strict")
		if r := routes["a connector post"].send(t, k, packed(15)); !r.sentBack() {
			t.Errorf("strict let 3 packed of 15 through:\n%s", r.Output)
		}
	})
}
