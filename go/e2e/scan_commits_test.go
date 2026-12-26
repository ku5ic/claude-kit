package e2e

import (
	"path/filepath"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// The dispatchers mark a repo before a Bash command and scan the commits it
// gained after it, or at the turn's end for a command that failed. A new
// turn clears the mark, so the user's own commit between turns is theirs.
func TestACommitIsScannedAfterItLands(t *testing.T) {
	t.Parallel()
	const cmd = `git add *.js && git commit -m "feat: add foo"`
	const found = "gitleaks flagged a secret in a commit"
	for _, tc := range []struct {
		name  string
		after []string // the hooks that run once the commit is made
		found bool
	}{
		{"after the command", []string{"bash-edits"}, true},
		{"at the end of the turn", []string{"stop-dispatch"}, true},
		{"not after the next prompt", []string{"prompt-dispatch", "bash-edits"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			k := guardCommitStubbed(t, 0)
			dir := testutil.Physical(t, t.TempDir())
			testutil.Git(t, dir, "init", "-q")
			testutil.GitID(t, dir, "commit", "-q", "--allow-empty", "-m", "base")
			payload := func(event string) map[string]any {
				return map[string]any{"hook_event_name": event, "session_id": "s1", "cwd": dir, "tool_name": "Bash",
					"tool_input": map[string]any{"command": cmd}, "prompt": "go", "stop_hook_active": false}
			}
			k.Hook("bash-dispatch", payload("PreToolUse")).Want(t, 0)
			testutil.Put(t, dir, "a.js", "x")
			testutil.Git(t, dir, "add", "a.js")
			testutil.GitID(t, dir, "commit", "-qm", "feat: add foo")

			leaky := t.TempDir()
			Stub(t, filepath.Join(leaky, "gitleaks"), "exit 1\n")
			k.PrependPath(leaky)
			events := map[string]string{"bash-edits": "PostToolUse", "stop-dispatch": "Stop", "prompt-dispatch": "UserPromptSubmit"}
			for i, name := range tc.after {
				r := k.Hook(name, payload(events[name]))
				if tc.found && i == len(tc.after)-1 {
					r.Want(t, 2)
					r.Has(t, found)
				} else {
					r.Lacks(t, found)
				}
			}
		})
	}
}
