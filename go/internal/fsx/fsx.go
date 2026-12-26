// Package fsx holds the filesystem helpers every layer shares: atomic
// writes, appends, file tests, physical paths, and walking up for a file.
// It imports nothing from the kit.
package fsx

import (
	"bytes"
	"errors"
	"io"
	"iter"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// WriteAtomic replaces path with data through a temp file in its directory,
// creating the directory, so a reader never sees a partial write; on any
// error path is untouched.
func WriteAtomic(path string, data []byte, perm os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	_, err = tmp.Write(data)
	// Rename only after every earlier step succeeded: a failed write must
	// leave path untouched.
	if err = errors.Join(err, tmp.Close()); err == nil {
		if err = os.Chmod(tmp.Name(), perm); err == nil {
			err = os.Rename(tmp.Name(), path)
		}
	}
	if err != nil {
		os.Remove(tmp.Name())
	}
	return err
}

// Append adds data to the end of path in one write, creating it, private to
// its owner as WriteAtomic's files are, and its directory.
func Append(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	return errors.Join(err, f.Close())
}

// CreateNew creates an empty file at path and its directory. When path is
// already there, the error is fs.ErrExist, so one of several callers wins.
func CreateNew(path string, perm os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, perm)
	if err != nil {
		return err
	}
	return f.Close()
}

// isPattern is whether FilesIn reads name as a pattern.
func isPattern(name string) bool { return strings.ContainsAny(name, "*?[") }

// FilesIn is each regular file in dir that name names, sorted. A name
// holding *, ?, or [ is a filepath.Match pattern, such as *.csproj.
func FilesIn(dir, name string) []string {
	if !isPattern(name) {
		if path := filepath.Join(dir, name); IsFile(path) {
			return []string{path}
		}
		return nil
	}
	entries, _ := os.ReadDir(dir)
	var out []string
	for _, e := range entries {
		if ok, _ := filepath.Match(name, e.Name()); ok && IsFile(filepath.Join(dir, e.Name())) {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	return out
}

// IsFile is true for an existing regular file, or a link to one.
func IsFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// SameDir is whether a and b are one folder on disk, however each is spelled.
func SameDir(a, b string) bool {
	infoA, errA := os.Stat(a)
	infoB, errB := os.Stat(b)
	return errA == nil && errB == nil && os.SameFile(infoA, infoB)
}

// ReadRegular is os.ReadFile for a regular file, or a link to one. A repo
// can hold a link to a pipe or a device, whose read never ends.
func ReadRegular(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, &os.PathError{Op: "read", Path: path, Err: errors.New("not a regular file")}
	}
	return os.ReadFile(path)
}

// ReadArg is the text a command's file argument names, from cwd on, or
// stdin's for "-".
func ReadArg(cwd, file string, stdin io.Reader) (string, error) {
	if file == "-" {
		data, err := io.ReadAll(stdin)
		return string(data), err
	}
	data, err := ReadRegular(Abs(cwd, file))
	return string(data), err
}

// IsExecutable is true for an existing non-directory with an execute bit.
func IsExecutable(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir() && info.Mode()&0o111 != 0
}

// IsDir is true for an existing directory.
func IsDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// IsLink reports whether path itself is a symlink.
func IsLink(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode()&os.ModeSymlink != 0
}

// maxLinks is how many symlinks in a row are followed, so a loop of them ends.
const maxLinks = 40

// PhysicalPath follows a symlink at path itself, then resolves its
// directory. Works for paths that don't exist yet.
func PhysicalPath(path string) string {
	for range maxLinks {
		target, err := os.Readlink(path)
		if err != nil {
			break
		}
		if !filepath.IsAbs(target) {
			target = filepath.Join(filepath.Dir(path), target)
		}
		path = target
	}
	dir, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err != nil {
		return path
	}
	return filepath.Join(dir, filepath.Base(path))
}

// ResolvedParent is path with the deepest existing ancestor of its
// directory resolved, and path's own last element left as it is, link or
// not.
func ResolvedParent(path string) string {
	dir := filepath.Dir(path)
	for d := dir; ; d = filepath.Dir(d) {
		if resolved, err := filepath.EvalSymlinks(d); err == nil {
			return filepath.Join(resolved, Rel(d, dir), filepath.Base(path))
		}
		if d == filepath.Dir(d) {
			return path
		}
	}
}

// Names are the paths that name path's file: path as written, path with its
// directory's symlinks resolved, and each path a symlink at its end leads
// to. A relative path has no other name.
func Names(path string) []string {
	names := []string{filepath.Clean(path)}
	if !filepath.IsAbs(path) {
		return names
	}
	for range maxLinks {
		name := resolvedDir("/" + strings.Trim(path, "/"))
		if name != names[len(names)-1] {
			names = append(names, name)
		}
		target, err := os.Readlink(name)
		if err != nil {
			break
		}
		if path = target; !filepath.IsAbs(path) {
			path = filepath.Dir(name) + "/" + target
		}
	}
	return names
}

// Final is the last of path's Names: where a write to path lands.
func Final(path string) string {
	names := Names(path)
	return names[len(names)-1]
}

// resolvedDir is ResolvedParent of path before Clean: a ".." after a
// symlink goes up from where the link leads, as the system reads it.
func resolvedDir(path string) string {
	if dir, err := filepath.EvalSymlinks(path[:strings.LastIndex(path, "/")+1]); err == nil {
		return filepath.Join(dir, filepath.Base(path))
	}
	return ResolvedParent(filepath.Clean(path))
}

// OnDisk is rel, a path from root, with each name as its folder lists it: a disk
// that folds case opens package.json as PACKAGE.json too. A name that isn't
// there stays as written.
func OnDisk(root, rel string) string {
	path := ""
	for name := range strings.SplitSeq(rel, "/") {
		path = filepath.Join(path, listedName(filepath.Join(root, path), name))
	}
	return path
}

// listedName is name as dir lists the file it opens, name itself when nothing is
// there or dir can't be read.
func listedName(dir, name string) string {
	entries, _ := os.ReadDir(dir)
	if slices.ContainsFunc(entries, func(e os.DirEntry) bool { return e.Name() == name }) {
		return name
	}
	opened, err := os.Lstat(filepath.Join(dir, name))
	if err != nil {
		return name
	}
	for _, e := range entries {
		if held, err := e.Info(); err == nil && os.SameFile(opened, held) {
			return e.Name()
		}
	}
	return name
}

// Rel is path relative to root, "." for root itself.
func Rel(root, path string) string {
	if path == root {
		return "."
	}
	return strings.TrimPrefix(path, root+"/")
}

// LineCount is how many lines data has, a last one with no newline included.
func LineCount(data []byte) int {
	n := bytes.Count(data, []byte("\n"))
	if len(data) > 0 && data[len(data)-1] != '\n' {
		n++
	}
	return n
}

// Within reports whether path is dir or below it. Both must be clean.
func Within(dir, path string) bool {
	return path == dir || strings.HasPrefix(path, strings.TrimSuffix(dir, "/")+"/")
}

// Abs is path, cleaned, made absolute against dir when it's relative.
func Abs(dir, path string) string {
	if !filepath.IsAbs(path) {
		return filepath.Join(dir, path)
	}
	return filepath.Clean(path)
}

// FindUp returns the first dir/name for each dir from start up to and
// including stop, never above it; "" when none exists. A start outside stop
// is checked on its own. A pattern name matches files as FilesIn does.
func FindUp(start, stop string, names ...string) string {
	for dir := range Up(start, stop) {
		for _, name := range names {
			if isPattern(name) {
				if matches := FilesIn(dir, name); len(matches) > 0 {
					return matches[0]
				}
				continue
			}
			candidate := filepath.Join(dir, name)
			if _, err := os.Lstat(candidate); err == nil {
				return candidate
			}
		}
	}
	return ""
}

// RepoRoot is the repo holding path, found by walking up for .git along the
// physical path, as git walks it, "" outside one. Not git rev-parse: hooks
// run this for every command and edit, and an exec costs more.
func RepoRoot(path string) string {
	if dotGit := FindUp(PhysicalPath(path), "/", ".git"); dotGit != "" {
		return filepath.Dir(dotGit)
	}
	return ""
}

// Up yields each dir from start up to and including stop, never above it.
// A start outside stop is yielded on its own.
func Up(start, stop string) iter.Seq[string] {
	return func(yield func(string) bool) {
		for dir := start; yield(dir); dir = filepath.Dir(dir) {
			if dir == stop || dir == "/" || !Within(stop, dir) {
				return
			}
		}
	}
}
