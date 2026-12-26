package bashguard

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/bashglob"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/guard"
)

// WriteTargets is what cmd, run from cwd, writes, each path absolute, with
// any symlink in it left for the caller to follow: every
// > and >> target, a redirect alone and a compound command's included,
// and what writers and copiers name. A cd moves where the writes after it
// land; one ending a pipeline moves zsh but not bash, so each write after it
// counts in both directories. What a find, xargs, or fd in it runs counts too.
func WriteTargets(cmd, home, cwd, shell string) []string {
	w := nestedWrites(cmd, home, cwd, shell)
	out := make([]string, 0, len(w.out))
	for _, f := range w.out {
		out = append(out, f.written)
	}
	return out
}

// nestedWrites is the walk of cmd, run from cwd, and of what a find, xargs, or
// fd in it runs.
func nestedWrites(cmd, home, cwd, shell string) *writeWalk {
	w := newWriteWalk(cmd, home, cwd, shell)
	w.nested = true
	w.walk()
	return w
}

// writtenFiles is WriteTargets with the first call that writes each, less what
// a find, xargs, or fd runs.
func writtenFiles(cmd, home, cwd, shell string) []fileChange {
	w := newWriteWalk(cmd, home, cwd, shell)
	w.walk()
	return w.out
}

func newWriteWalk(cmd, home, cwd, shell string) *writeWalk {
	segs, _ := parseAll(cmd, shell)
	st := &state{dirs: dirs{home: home, cwd: resolveDir(home, "/", cwd)}}
	st.begin(cmd, segs)
	return &writeWalk{places: places{ds: []dirs{st.dirs}}, st: st, seen: map[string]bool{}, shell: shell, limits: newWalkLimits()}
}

// walk adds what each segment writes.
func (w *writeWalk) walk() {
	segs := w.st.segs
	for at, seg := range segs {
		w.enter(segs, at)
		w.st.at = at
		for _, call := range seg.Calls {
			w.start, w.loop, w.words = call.start, seg.loop, call.Words
			for _, r := range call.Redirs {
				w.words = append(slices.Clip(w.words), r.Target)
			}
			w.call(call)
		}
		w.follow(segs, at, w.st)
		w.st.track(at, seg)
	}
}

// writeWalk is WriteTargets' walk: out is every write target found, seen its
// paths. start and loop place the call it's at, as fileChange does, and words
// are that call's words and redirect targets. nested is whether it also walks
// what a find, xargs, or fd runs, which shell reads, within limits.
type writeWalk struct {
	places
	st     *state
	out    []fileChange
	seen   map[string]bool
	shell  string
	nested bool
	limits *walkLimits

	start, loop int
	words       []Word
}

// addIn adds p, run from d, once. Where p holds a variable the guard can't
// pin to one path, each value the command gave it is added too, and a glob
// is each file it matches now.
func (w *writeWalk) addIn(d dirs, p string) {
	word := Word{Value: p}
	if i := slices.IndexFunc(w.words, func(word Word) bool { return word.Value == p }); i >= 0 {
		word = w.words[i]
	}
	names := []string{w.st.expandPins(unquote(p))}
	if strings.Contains(names[0], "$") {
		names = append(names, w.st.refValues(w.st.segs[w.st.at], word)...)
	}
	home := w.st.writeHome()
	for _, name := range names {
		written := guard.ExpandHome(home, name)
		if !filepath.IsAbs(written) {
			written = d.cwd + "/" + written
		}
		// Clean would read a ".." after a symlink as undoing the link.
		if !strings.Contains(written, "..") {
			written = filepath.Clean(written)
		}
		w.record(written)
		if strings.ContainsAny(written, "*?[{") {
			alts, _ := bashglob.Braces(written)
			for _, match := range globbed(alts) {
				w.record(match)
			}
		}
	}
}

// writeHome is pinnedHome, or $HOME unread where the command surely set HOME
// to a fresh mktemp -d dir: nothing in that is a file of the user's.
func (st *state) writeHome() string {
	if value, ok := st.sureValue("HOME", st.at); ok && mktempDir(value) && st.setOnly("HOME") {
		return "$HOME"
	}
	return st.pinnedHome()
}

// record adds the absolute path written once.
func (w *writeWalk) record(written string) {
	if !w.seen[written] {
		w.seen[written] = true
		w.out = append(w.out, fileChange{path: resolveDir("", "/", written), written: written, literal: true, unnamed: strings.ContainsAny(written, "$`"), start: w.start, loop: w.loop})
	}
}

// write adds each p in every one of ds.
func (w *writeWalk) write(ds []dirs, ps ...string) {
	for _, p := range ps {
		for _, d := range ds {
			w.addIn(d, p)
		}
	}
}

// call adds what one command writes.
func (w *writeWalk) call(call Call) {
	w.write(w.ds, redirectFiles(call.Redirs)...)
	i := lead(call.Words)
	if i >= len(call.Words) {
		return
	}
	name, args := commandName(call.Words[i].Value), values(call.Words[i+1:])
	ds, _, _ := runsFrom(w.ds, call.Words, w.st.folders)
	if name == "patch" {
		// Each -d moves patch before it opens a file.
		for _, folder := range optionValues(args, patchOptions, "-d", "--directory") {
			var full bool
			ds, full = cdEach(ds, w.st.folders(Word{Value: folder, Raw: folder}))
			w.full = w.full || full
		}
	}
	if files := writers[name]; files != nil {
		w.write(ds, files(args)...)
	}
	if w.nested {
		for _, r := range runsOf(name, call.Words[i+1:]) {
			w.runs(name, call.Words[i+1:], r, ds, call.envFor(len(call.Words)))
		}
	}
	if copiers[name] == nil {
		return
	}
	for _, d := range ds {
		isDir := func(p string) bool { return fsx.IsDir(resolveDir(w.st.home, d.cwd, unquote(p))) }
		for _, op := range copyTargets(copiers[name], args, isDir) {
			w.addIn(d, op)
		}
	}
}

// redirectFiles is each redirect target that is a file, not a descriptor.
func redirectFiles(redirs []Redir) []string {
	var out []string
	for _, r := range redirs {
		if !strings.HasPrefix(r.Target.Value, "&") {
			out = append(out, r.Target.Value)
		}
	}
	return out
}

// copyTargets is what a copy or link with args writes, by each of specs'
// readings of its options: each source's name in the -t directory, or in a
// last operand that is a directory (ending in / or one that exists), else
// that last operand.
func copyTargets(specs []wrapperSpec, args []string, isDir func(string) bool) []string {
	if dir := targetDir(specs, args); dir != "" {
		return inDir(dir, operandsPast(args, specs[0]))
	}
	var out []string
	for _, spec := range specs {
		ops := operandsPast(args, spec)
		if len(ops) < 2 {
			continue
		}
		dest, srcs := ops[len(ops)-1], ops[:len(ops)-1]
		if strings.HasSuffix(dest, "/") || isDir(dest) {
			out = append(out, inDir(dest, srcs)...)
		} else {
			out = append(out, dest)
		}
	}
	return out
}

// inDir is each of srcs' names in dir.
func inDir(dir string, srcs []string) []string {
	out := make([]string, 0, len(srcs))
	for _, src := range srcs {
		out = append(out, filepath.Join(dir, filepath.Base(unquote(src))))
	}
	return out
}

// targetDir is the directory args give -t or --target-directory, "" for
// none. Only the first of specs, GNU's, has the option.
func targetDir(specs []wrapperSpec, args []string) string {
	if !specs[0].takes("-t") {
		return ""
	}
	dirs := optionValues(args, specs[0], "-t", "--target-directory")
	if len(dirs) == 0 {
		return ""
	}
	return dirs[len(dirs)-1]
}
