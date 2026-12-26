package gapfill

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/guard"
	"github.com/ku5ic/claude-kit/go/internal/sources"
)

// view is what the model sees of the project besides its entries: its
// file names, shallowest first, the text of its config files, and its
// lockfile directories. Key names the facts answered for it.
type view struct {
	Files        []string          `json:"files"`
	Contents     map[string]string `json:"contents"`
	LockfileDirs []lockDir         `json:"lockfile_dirs"`
	Key          string            `json:"-"`
}

// lockDir is a directory with a lockfile, or a package.json naming its
// packageManager.
type lockDir struct {
	Dir            string   `json:"dir"`
	Lockfiles      []string `json:"lockfiles,omitempty"`
	PackageManager string   `json:"package_manager,omitempty"`
}

const (
	maxFiles     = 300
	maxFileBytes = 8 << 10
	maxContents  = 64 << 10
)

// configExts are the structured formats tools keep their config and
// dependencies in.
var configExts = []string{".json", ".toml", ".yaml", ".yml", ".ini", ".cfg", ".mod"}

// readView reads root for the model. Contents hold the entries' own
// config files, then each config-format file and root dotfile at the root
// or beside a lockfile: what states a tool or a dependency. Source files
// never do, so editing one never asks again: the key covers the entries,
// the contents, and the lockfile directories, not the file list.
func readView(cfg *config.Config, root string, entries []sources.Entry) view {
	files, err := git.Files(root)
	if err != nil || len(files) == 0 {
		files = topLevel(root)
	}
	slices.SortStableFunc(files, func(a, b string) int { return cmp.Compare(strings.Count(a, "/"), strings.Count(b, "/")) })
	p := view{Files: files[:min(len(files), maxFiles)], LockfileDirs: lockDirs(cfg, root, files)}
	p.Contents = readContents(cfg, root, viewCandidates(entries, files, p.LockfileDirs))
	p.Key = viewKey(entries, p.Contents, p.LockfileDirs)
	return p
}

// viewCandidates is the files whose contents the view may hold: the
// entries' own, then each config-format file and root dotfile at the root
// or in a lockfile's directory.
func viewCandidates(entries []sources.Entry, files []string, dirs []lockDir) []string {
	var candidates []string
	for _, e := range entries {
		candidates = append(candidates, e.File)
	}
	evidenceDirs := make([]string, 0, 1+len(dirs))
	evidenceDirs = append(evidenceDirs, ".")
	for _, d := range dirs {
		evidenceDirs = append(evidenceDirs, d.Dir)
	}
	for _, f := range files {
		dir, name := filepath.Dir(f), filepath.Base(f)
		if slices.Contains(evidenceDirs, dir) && (slices.Contains(configExts, filepath.Ext(name)) || dir == "." && strings.HasPrefix(name, ".")) {
			candidates = append(candidates, f)
		}
	}
	return candidates
}

// readContents is each candidate's text, once, within the size caps; a
// lockfile, a binary, an unreadable file, or one the model may not see
// (sendable) is left out.
func readContents(cfg *config.Config, root string, candidates []string) map[string]string {
	contents, total := map[string]string{}, 0
	for _, f := range candidates {
		if _, seen := contents[f]; seen || f == "" || guard.IsGuardedLockfile(cfg, f) {
			continue
		}
		if !sendable(cfg, root, f) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, f))
		if err != nil || len(data) > maxFileBytes || total+len(data) > maxContents || git.IsBinary(data) {
			continue
		}
		contents[f] = string(data)
		total += len(data)
	}
	return contents
}

// sendable is true for a regular file of root, within the size cap, that
// holds no credentials by its name or by its target's. Root stands in for
// the home folder too, so a project's .npmrc counts as ~/.npmrc does.
func sendable(cfg *config.Config, root, f string) bool {
	physical, err := filepath.EvalSymlinks(root)
	if err != nil {
		return false
	}
	target, err := filepath.EvalSymlinks(filepath.Join(root, f))
	if err != nil || !fsx.Within(physical, target) {
		return false
	}
	info, err := os.Stat(target)
	return err == nil && info.Mode().IsRegular() && info.Size() <= maxFileBytes &&
		!guard.IsSensitive(cfg, root, filepath.Join(root, f)) && !guard.IsSensitive(cfg, physical, target)
}

// viewKey is the view's cache key: the prompt version, the entries, the
// contents, and the lockfile directories.
func viewKey(entries []sources.Entry, contents map[string]string, dirs []lockDir) string {
	keys := make([]string, 0, 1+len(entries))
	keys = append(keys, promptVersion)
	for _, e := range entries {
		keys = append(keys, Key(e))
	}
	slices.Sort(keys)
	facts, _ := json.Marshal(struct {
		Keys     []string
		Contents map[string]string
		Dirs     []lockDir
	}{keys, contents, dirs})
	sum := sha256.Sum256(facts)
	return hex.EncodeToString(sum[:8])
}

// topLevel is root's own file names, for a project outside git.
func topLevel(root string) []string {
	entries, _ := os.ReadDir(root)
	var out []string
	for _, e := range entries {
		if e.Type().IsRegular() {
			out = append(out, e.Name())
		}
	}
	return out
}

// lockDirs groups files' lockfiles by directory, and adds each directory
// whose package.json names a packageManager, the root first.
func lockDirs(cfg *config.Config, root string, files []string) []lockDir {
	var out []lockDir
	index := map[string]int{}
	add := func(dir string) *lockDir {
		if i, ok := index[dir]; ok {
			return &out[i]
		}
		index[dir] = len(out)
		out = append(out, lockDir{Dir: dir, PackageManager: sources.JSONValue(filepath.Join(root, dir, "package.json"), ".packageManager")})
		return &out[len(out)-1]
	}
	if pm := sources.JSONValue(filepath.Join(root, "package.json"), ".packageManager"); pm != "" {
		add(".")
	}
	for _, f := range files {
		if guard.IsGuardedLockfile(cfg, f) {
			d := add(filepath.Dir(f))
			d.Lockfiles = append(d.Lockfiles, filepath.Base(f))
		}
	}
	return out
}
