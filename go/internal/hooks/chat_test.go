package hooks

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/kitlog"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

func chatStop(reply string) map[string]any {
	return map[string]any{"hook_event_name": "Stop", "session_id": "s", "last_assistant_message": reply}
}

var chatPrompt = map[string]any{"hook_event_name": "UserPromptSubmit", "session_id": "s", "prompt": "next"}

func TestChatSlop(t *testing.T) {
	t.Parallel()
	t.Run("a tell in a reply is named on the next prompt, once", func(t *testing.T) {
		t.Parallel()
		k := newSandbox(t)
		k.run("chat-slop", chatStop("Done. "+tell)).Empty(t)
		r := k.run("chat-slop", chatPrompt)
		r.Want(t, 0)
		r.Has(t, `The last reply held AI tells: \"I hope this helps\" -> cut it`, "A synonym keeps the tell", "slop-patterns")
		k.run("chat-slop", chatPrompt).Empty(t)
	})
	t.Run("tells from every Stop before the prompt are named, each once", func(t *testing.T) {
		t.Parallel()
		k := newSandbox(t)
		k.run("chat-slop", chatStop(tell))
		k.run("chat-slop", chatStop("You're absolutely right. "+tell))
		r := k.run("chat-slop", chatPrompt)
		r.Has(t, "absolutely right")
		if n := strings.Count(r.Output, "I hope this helps"); n != 1 {
			t.Errorf("named %d times, want 1:\n%s", n, r.Output)
		}
	})
	for _, tc := range []struct{ name, reply string }{
		{"a clean reply", "The parser drops the last line; fixed in parse.go."},
		{"a quoted tell", `The rule bans "I hope this helps".`},
		{"a tell in a code span", "Matches `I hope this helps`."},
		{"a dense tier 3 passage", dense},
	} {
		t.Run("nothing to correct after "+tc.name, func(t *testing.T) {
			t.Parallel()
			k := newSandbox(t)
			k.run("chat-slop", chatStop(tc.reply)).Empty(t)
			k.run("chat-slop", chatPrompt).Empty(t)
		})
	}
	for rule, off := range map[string]bool{"chat-slop": true, "slop": false} {
		t.Run(fmt.Sprintf("disabled_rules: [%s] turns the note off: %t", rule, off), func(t *testing.T) {
			t.Parallel()
			k := newSandbox(t)
			k.overlay("disabled_rules: [" + rule + "]\n")
			k.run("chat-slop", chatStop(tell)).Empty(t)
			r := k.run("chat-slop", chatPrompt)
			if off {
				r.Empty(t)
				return
			}
			r.Has(t, "The last reply held AI tells")
		})
	}
	t.Run("every hit is logged", func(t *testing.T) {
		t.Parallel()
		k := newSandbox(t)
		k.run("chat-slop", chatStop(dense+" "+tell))
		log := read(t, k.paths.LogFile(kitlog.Guards))
		for _, want := range []string{"slop-vocabulary", "slop-hope-helps", "chat reply"} {
			if !strings.Contains(log, want) {
				t.Errorf("guards log lacks %s:\n%s", want, log)
			}
		}
	})
}

// A reply is on screen before Stop runs, so a reference in it that doesn't
// resolve is corrected on the next prompt, in context the user never sees.
func TestChatClaims(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	dir := repo(t, t.TempDir())
	testutil.Put(t, dir, "src/stop.go", "a\nb\n")
	reply := func(text string) map[string]any {
		p := chatStop(text)
		p["cwd"] = dir
		return p
	}
	k.overlay("claims:\n  timeout: 240\n")
	k.run("chat-claims", reply("See `src/stop.go:40`.")).Empty(t)
	r := k.run("chat-claims", chatPrompt)
	r.Has(t, "src/stop.go:40", "Open your next reply with the corrected fact")
	r.Lacks(t, "systemMessage")
	k.run("chat-claims", chatPrompt).Empty(t)
	k.run("chat-claims", reply("See `src/stop.go:2`.")).Empty(t)
	k.run("chat-claims", chatPrompt).Empty(t)
	for only, corrected := range map[string]bool{"": true, "chat": true, "post, chat": true, "post": false} {
		k.overlay("claims:\n  timeout: 240\n  only: [" + only + "]\n")
		k.run("chat-claims", reply("See `src/stop.go:40`."))
		if got := strings.Contains(k.run("chat-claims", chatPrompt).Output, "src/stop.go:40"); got != corrected {
			t.Errorf("only: [%s] corrected the reply: %t, want %t", only, got, corrected)
		}
		k.run("prompt-reminders", chatPrompt).Has(t, "Before you write anything")
	}
}

func TestChatCompress(t *testing.T) {
	t.Parallel()
	const head = "The last reply was hard to read: "
	packed := strings.Repeat("Run `a`, `b`, `c`, and `d` now. ", 3)
	const tenWords = "The gate reads one short file for each new step.\n\n"
	for name, tc := range map[string]struct{ reply, want string }{
		"packed sentences":          {packed, `packed sentence, 7 words with 4 names and numbers`},
		"a long block":              {strings.Repeat("The gate reads one file for each step. ", 8), "long block, 64 words"},
		"a long list":               {longList, "long list, 8 items"},
		"301 words with no heading": {strings.Repeat(tenWords, 30) + "Done.", "no heading for 301 words"},
		"400 words with bold inside sentences": {strings.Repeat("The gate reads **one short file** for each new step.\n\n", 40),
			"no heading for 400 words"},
	} {
		t.Run(name+" is named on the next prompt, once", func(t *testing.T) {
			t.Parallel()
			k := newSandbox(t)
			k.run("chat-compress", chatStop(tc.reply)).Empty(t)
			r := k.run("chat-compress", chatPrompt)
			r.Want(t, 0)
			r.Has(t, head, tc.want, "skills/kit-rules/reference/output.md sections 1 and 5")
			r.Lacks(t, "systemMessage")
			k.run("chat-compress", chatPrompt).Empty(t)
		})
	}
	for name, reply := range map[string]string{
		"an easy reply":                  "The parser drops the last line. I fixed it in `parse.go`.",
		"one packed sentence":            "Run `a`, `b`, `c`, and `d` now. Then stop. Then go.",
		"a long list in a code block":    "```text\n" + longList + "```",
		"a table":                        strings.Repeat("| `a` | `b` | `c` | `d` |\n", 12),
		"300 words with no heading":      strings.Repeat(tenWords, 30),
		"400 words under bold lines":     strings.Repeat("**What the gate reads**\n\n"+strings.Repeat(tenWords, 20), 2),
		"a reply with no text":           "",
		"a long reply that reads easily": strings.Repeat("## Part\n\nThe gate reads one file for each step.\n\n", 200),
	} {
		t.Run("nothing to say after "+name, func(t *testing.T) {
			t.Parallel()
			k := newSandbox(t)
			k.run("chat-compress", chatStop(reply)).Empty(t)
			k.run("chat-compress", chatPrompt).Empty(t)
		})
	}
	t.Run("only the first few are named", func(t *testing.T) {
		t.Parallel()
		k := newSandbox(t)
		k.run("chat-compress", chatStop(strings.Repeat(longList+"\nAnd:\n\n", 12)+packed))
		if n := strings.Count(k.run("chat-compress", chatPrompt).Output, "long list"); n == 0 || n > shownCauses {
			t.Errorf("named %d lists", n)
		}
	})
	t.Run("disabled_rules: [easy-read] turns it off", func(t *testing.T) {
		t.Parallel()
		k := newSandbox(t)
		k.overlay("disabled_rules: [easy-read]\n")
		k.run("chat-compress", chatStop(longList))
		k.run("chat-compress", chatPrompt).Empty(t)
	})
}
