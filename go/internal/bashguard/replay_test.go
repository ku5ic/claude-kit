package bashguard

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// replayRow is one command from the false-positive mining of 2026-11-27 and
// the decision it should get.
type replayRow struct {
	Class string `json:"class"`
	Step  int    `json:"step"`
	Shell string `json:"shell"`
	Cwd   string `json:"cwd"`
	Cmd   string `json:"cmd"`
	Want  string `json:"want"`
}

// Each mined false positive, and the true positive beside it, gets the
// decision its row names, so a fixed false positive can't come back. The
// rows run in a repo of their own: a checkout under a scratch folder would
// have every path in it judged as scratch.
func TestFalsePositivesReplay(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	root := gitRepo(t, filepath.Join(testutil.Physical(t, t.TempDir()), "kit"), "main")
	k.root = root // bin/kit counts as the kit only in its own checkout
	// A cd into either counts only once it surely worked.
	testutil.Mkdir(t, filepath.Join(root, ".claude", "scratch"))
	testutil.Mkdir(t, filepath.Join(root, "go"))
	fill := strings.NewReplacer("{root}", root, "{home}", k.home).Replace
	for i, raw := range strings.Split(strings.TrimSpace(testutil.Read(t, "testdata/false-positives.jsonl")), "\n") {
		var row replayRow
		if err := json.Unmarshal([]byte(raw), &row); err != nil {
			t.Fatalf("row %d: %v", i+1, err)
		}
		cwd := root
		if row.Cwd != "" {
			cwd = fill(row.Cwd)
		}
		k.shell = row.Shell
		if got := k.hook("", cwd, fill(row.Cmd)).verdict(); got != row.Want {
			t.Errorf("row %d (%s, step %d): got %s want %s: %s", i+1, row.Class, row.Step, got, row.Want, row.Cmd)
		}
	}
}
