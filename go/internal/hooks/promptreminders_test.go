package hooks

import (
	"strings"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// The precedence mod opens the system prompt with the same note, in a copy of
// its own, since a mod can't read the binary's text.
func TestTheSystemPromptOpensWithTheClaimsNote(t *testing.T) {
	t.Parallel()
	mod := testutil.Read(t, "../../../mods/precedence/index.ts")
	note, _, _ := strings.Cut(checkClaims, " (skills/")
	if !strings.Contains(mod, `"`+note+`."`) {
		t.Errorf("mods/precedence/index.ts doesn't hold the note:\n%s", note)
	}
}

func TestPromptReminders(t *testing.T) {
	t.Parallel()
	prompt := func(k *sandbox, text string) result {
		return k.run("prompt-reminders", map[string]any{"hook_event_name": "UserPromptSubmit", "session_id": "s1", "prompt": text})
	}
	for name, wants := range map[string][]string{
		"checked claims": {"check every claim in it against what proves it", "A command that ran proves nothing",
			"at the end of its sentence or table row, as its `file:line`, command, or URL", "skills/kit-rules/reference/evidence.md section 1"},
		"a text a busy reader can skim": {"Write for a reader who skims", "A shorter text, a commit, or a PR comment stays plain",
			"Give each sentence one idea", "Never cut a fact they need", "skills/kit-rules/reference/output.md sections 1 and 5"},
		"a security change to be attacked before it's done": {"list every other form that reaches the same result and run them as one table",
			"must ask or block, never pass", "skills/kit-rules/reference/verify.md"},
		"no AI tells": {"Before you send a reply", "a colon joining two clauses", "AI vocabulary", "bold inside a sentence"},
	} {
		t.Run("every prompt asks for "+name, func(t *testing.T) {
			t.Parallel()
			k := newSandbox(t)
			for _, p := range []string{"go", "/verify this branch", "explain the cache in detail"} {
				prompt(k, p).Has(t, wants...)
			}
		})
	}
	for name, tc := range map[string]struct {
		overlay string
		tells   bool
	}{
		"no required skills":     {"global_skills: []\n", true},
		"slop off for files":     {"disabled_rules: [slop]\n", true},
		"chat-slop off for chat": {"disabled_rules: [chat-slop]\n", false},
	} {
		t.Run("the reminder about AI tells, with "+name, func(t *testing.T) {
			t.Parallel()
			k := newSandbox(t)
			k.overlay(tc.overlay)
			r := prompt(k, "go")
			r.Has(t, "Before you write anything")
			if got := strings.Contains(r.Output, "Before you send a reply"); got != tc.tells {
				t.Errorf("reminds about AI tells = %v, want %v:\n%s", got, tc.tells, r.Output)
			}
		})
	}
	t.Run("claims in disabled_rules drops the claims note alone", func(t *testing.T) {
		t.Parallel()
		k := newSandbox(t)
		k.overlay("disabled_rules: [claims]\n")
		r := prompt(k, "go")
		r.Lacks(t, "Before you write anything")
		r.Has(t, "Write for a reader who skims")
	})
}
