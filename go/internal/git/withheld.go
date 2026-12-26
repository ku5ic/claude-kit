package git

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
)

// withheldMark opens what a snapshot holds in place of a file whose filter is
// off, which may keep a secret out of the repo. Its NUL makes git read it as
// binary, so no diff shows it.
const withheldMark = "\x00kit: this file's filter is off, so only a keyed hash of it is here\n"

// Withheld is whether blob, as a snapshot holds it, stands in for a file.
func Withheld(blob string) bool { return strings.HasPrefix(blob, withheldMark) }

// offFilters are the filters s's programs turn off.
func (s snapshotter) offFilters() []string {
	var names []string
	for _, set := range s.programs {
		if name, ok := strings.CutPrefix(set[0], "filter."); ok && strings.HasSuffix(name, ".clean") {
			names = append(names, strings.TrimSuffix(name, ".clean"))
		}
	}
	return names
}

// filtered is each regular file in the work tree, tracked or not ignored, whose
// filter is off.
func (s snapshotter) filtered() ([]string, error) {
	off := s.offFilters()
	if len(off) == 0 {
		return nil, nil
	}
	files, err := Paths(s.top, "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	if err != nil {
		return nil, err
	}
	cmd := Command(s.top, "check-attr", "-z", "--stdin", "filter")
	cmd.Stdin = strings.NewReader(strings.Join(files, "\x00"))
	listed, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	// Each file is its path, "filter", and a name, which may be empty.
	fields := strings.Split(strings.TrimSuffix(string(listed), "\x00"), "\x00")
	if len(files) > 0 && len(fields) != 3*len(files) {
		return nil, errors.New("git gave the filters of other files than it was asked for")
	}
	key := keyWithin(s.top)
	var out []string
	for attr := range slices.Chunk(fields, 3) {
		if len(attr) < 3 || !slices.Contains(off, attr[2]) || attr[0] == key {
			continue
		}
		if info, err := os.Lstat(filepath.Join(s.top, attr[0])); err == nil && info.Mode().IsRegular() {
			out = append(out, attr[0])
		}
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}

// withhold stages, for each of files that changed since index, or each with
// raw, a mark and a keyed hash in place of its content.
func (s snapshotter) withhold(files []string, run func(stdin []string, args ...string) (string, error)) error {
	if !s.raw {
		listed, err := run(nil, "ls-files", "-z", "--modified", "--others", "--exclude-standard")
		if err != nil {
			return err
		}
		changed := map[string]bool{}
		for path := range strings.SplitSeq(listed, "\x00") {
			changed[path] = true
		}
		files = slices.DeleteFunc(files, func(path string) bool { return !changed[path] })
	}
	if len(files) == 0 {
		return nil
	}
	dir, err := os.MkdirTemp("", "kit-withheld-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	key, err := hashKey()
	if err != nil {
		return err
	}
	blobs, modes := make([]string, len(files)), make([]string, len(files))
	for i, path := range files {
		blobs[i] = filepath.Join(dir, strconv.Itoa(i))
		if modes[i], err = writeHash(filepath.Join(s.top, path), blobs[i], key); err != nil {
			return err
		}
	}
	cmd := Command(s.top, "hash-object", "-w", "--no-filters", "--stdin-paths")
	cmd.Stdin = strings.NewReader(strings.Join(blobs, "\n") + "\n")
	out, err := cmd.Output()
	if err != nil {
		return err
	}
	ids := strings.Fields(string(out))
	if len(ids) != len(files) {
		return errors.New("git hashed fewer files than it was given")
	}
	entries := make([]string, len(files))
	for i, path := range files {
		entries[i] = modes[i] + " " + ids[i] + "\t" + path
	}
	_, err = run(entries, "update-index", "-z", "--index-info")
	return err
}

// writeHash writes to blob what stands in for file, hashed with key, and gives
// the mode git holds file with.
func writeHash(file, blob string, key []byte) (mode string, err error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(file)
	if err != nil {
		return "", err
	}
	mode = "100644"
	if info.Mode()&0o100 != 0 {
		mode = "100755"
	}
	mac := hmac.New(sha256.New, key)
	mac.Write(data)
	return mode, os.WriteFile(blob, fmt.Appendf(nil, "%s%x\n", withheldMark, mac.Sum(nil)), 0o600)
}

// processKey is the key of a process that keeps no index.
var processKey = sync.OnceValues(newKey)

func newKey() ([]byte, error) {
	key := make([]byte, 32)
	_, err := rand.Read(key)
	return key, err
}

// keyFile sits beside indexDir, not in it: the indexes are pruned after a day,
// and a new key would show every withheld file as changed.
func keyFile() string { return filepath.Join(filepath.Dir(indexDir), "withheld.key") }

// keyWithin is keyFile's path from top, "" when it's elsewhere. A snapshot of a
// home folder that is a repo would hold the key beside the hashes.
func keyWithin(top string) string {
	if indexDir == "" {
		return ""
	}
	rest, err := filepath.Rel(fsx.PhysicalPath(top), fsx.PhysicalPath(keyFile()))
	if err != nil || !filepath.IsLocal(rest) {
		return ""
	}
	return filepath.ToSlash(rest)
}

// hashKey is the key withheld files are hashed with, kept beside the indexes,
// never in a repo, so a short secret can't be guessed from its hash there.
func hashKey() ([]byte, error) {
	if indexDir == "" {
		return processKey()
	}
	file := keyFile()
	if key, err := os.ReadFile(file); err == nil && len(key) == 32 {
		return key, nil
	}
	key, err := newKey()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return nil, err
	}
	temp, err := os.CreateTemp(filepath.Dir(file), "withheld-*")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.Remove(temp.Name()) }()
	if _, err := temp.Write(key); err != nil {
		return nil, errors.Join(err, temp.Close())
	}
	if err := temp.Close(); err != nil {
		return nil, err
	}
	// Of two hooks that make one at once, the first wins.
	if err := os.Link(temp.Name(), file); err != nil && !errors.Is(err, os.ErrExist) {
		return nil, err
	}
	return os.ReadFile(file)
}
