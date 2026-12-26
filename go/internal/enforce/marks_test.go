package enforce

import (
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/cache"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// A gate that changed files stays off until the user turns it on again,
// however long that takes.
func TestAMarkOutlivesThePrune(t *testing.T) {
	t.Parallel()
	cacheDir, root := t.TempDir(), t.TempDir()
	if err := AddMark(cacheDir, root, Gate{Dir: root, Body: "fmt"}, Mark{Label: "fmt"}); err != nil {
		t.Fatal(err)
	}
	cache.Prune(cacheDir, time.Now().Add(400*24*time.Hour))
	if got := len(Marks(cacheDir, root)); got != 1 {
		t.Errorf("%d marks after the prune, want 1", got)
	}
}

// A mark an older kit kept among the files that expire moves once it's read.
func TestAnOlderKitsMarkIsKept(t *testing.T) {
	t.Parallel()
	cacheDir, root := t.TempDir(), t.TempDir()
	old := filepath.Join(cacheDir, cache.Enforce, cache.RootKey(root)+".mutated.json")
	testutil.Write(t, old, `{"k": {"label": "fmt"}}`)
	for _, now := range []time.Time{time.Now(), time.Now().Add(400 * 24 * time.Hour)} {
		cache.Prune(cacheDir, now)
		if got := Marks(cacheDir, root); len(got) != 1 || got["k"].Label != "fmt" {
			t.Errorf("marks = %v, want the old one", got)
		}
	}
	if err := ResetMarks(cacheDir, root); err != nil {
		t.Fatal(err)
	}
	if got := Marks(cacheDir, root); len(got) != 0 {
		t.Errorf("marks after a reset: %v", got)
	}
}

// Two Stop hooks on one root, or Stop plus kit run-checks, mark at once;
// neither may lose the other's mark.
func TestConcurrentAddMarkKeepsEveryMark(t *testing.T) {
	t.Parallel()
	cacheDir, root := t.TempDir(), t.TempDir()
	const n = 32
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			g := Gate{Dir: root, Body: "fmt " + strconv.Itoa(i)}
			if err := AddMark(cacheDir, root, g, Mark{Label: g.Body}); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if got := len(Marks(cacheDir, root)); got != n {
		t.Errorf("%d marks, want %d", got, n)
	}
}
