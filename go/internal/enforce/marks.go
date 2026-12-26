package enforce

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/cache"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/sources"
)

// Mark is a gate the kit saw change files: its label, the paths it changed
// (from the root), and the restore point taken before that run.
type Mark struct {
	Label string   `json:"label"`
	Paths []string `json:"paths"`
	Ref   string   `json:"ref"`
}

// markLockWait bounds how long AddMark waits for another run's write.
const markLockWait = 5 * time.Second

// marksFile holds root's marks, by gate key, until ResetMarks or kit clean.
func marksFile(cacheDir, root string) string {
	return filepath.Join(cacheDir, cache.Marks, cache.RootKey(root)+".json")
}

// oldMarks ends the name of a marks file a kit before 0.15 kept among files
// that expire.
const oldMarks = ".mutated.json"

// AdoptOldMarks moves each root's old marks file to its marksFile, unless
// there's one already. It runs before a prune, which would delete an old one.
func AdoptOldMarks(cacheDir string) {
	olds, _ := filepath.Glob(filepath.Join(cacheDir, cache.Enforce, "*"+oldMarks))
	for _, old := range olds {
		file := filepath.Join(cacheDir, cache.Marks, strings.TrimSuffix(filepath.Base(old), oldMarks)+".json")
		if !fsx.IsFile(file) && os.MkdirAll(filepath.Dir(file), 0o755) == nil {
			_ = os.Rename(old, file)
		}
	}
}

// key names g among root's gates: where it runs and what it runs, as
// planned whole.
func (g Gate) key(root string) string {
	if g.markKey != "" {
		return g.markKey
	}
	sum := sha256.Sum256([]byte(fsx.Rel(root, g.Dir) + "\x00" + g.Body))
	return hex.EncodeToString(sum[:8])
}

// Marks is root's marks, by gate key.
func Marks(cacheDir, root string) map[string]Mark {
	AdoptOldMarks(cacheDir)
	m := sources.Decode[map[string]Mark](marksFile(cacheDir, root), json.Unmarshal)
	if m == nil {
		m = map[string]Mark{}
	}
	return m
}

// AddMark records that g changed files, so it never runs again until
// ResetMarks. The read-modify-write holds a lock: concurrent runs on one
// root would otherwise drop each other's marks.
func AddMark(cacheDir, root string, g Gate, m Mark) error {
	ctx, cancel := context.WithTimeout(context.Background(), markLockWait)
	defer cancel()
	unlock, err := cache.Lock(ctx, strings.TrimSuffix(marksFile(cacheDir, root), ".json")+".lock")
	if err != nil {
		return err
	}
	defer unlock()
	marks := Marks(cacheDir, root)
	marks[g.key(root)] = m
	data, err := json.Marshal(marks)
	if err != nil {
		return err
	}
	return fsx.WriteAtomic(marksFile(cacheDir, root), data, 0o644)
}

// ResetMarks forgets root's marks.
func ResetMarks(cacheDir, root string) error {
	if err := os.Remove(marksFile(cacheDir, root)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// skipMarked skips each gate root's marks name.
func skipMarked(gates []Gate, cacheDir, root string) {
	marks := Marks(cacheDir, root)
	for i := range gates {
		if m, ok := marks[gates[i].key(root)]; ok && gates[i].Skip == "" {
			gates[i].Skip = "changed " + strings.Join(m.Paths, ", ") + " when it last ran; kit gates reset lets it run again"
		}
	}
}
