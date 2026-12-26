package bashguard

import (
	"os"
	"path"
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
			w.call(call)
		}
		w.follow(segs, at, w.st)
		w.st.track(at, seg)
	}
}

// writeWalk is WriteTargets' walk: out is every write target found, seen its
// paths. start and loop place the call it's at, as fileChange does, and words
// are that call's words and redirect targets. nested is whether it also walks
// what a find, xargs, or fd runs, which shell reads, within limits. each, when
// set, gets every word that names a write, with the state that reads it, and out
// none. What a find, xargs, or fd runs is left to the caller then.
type writeWalk struct {
	places
	st     *state
	out    []fileChange
	seen   map[string]bool
	shell  string
	nested bool
	limits *walkLimits
	each   func(at *state, d dirs, word Word)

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
	if w.each != nil {
		w.each(w.st, d, word)
		return
	}
	names := []string{w.st.expandPins(unquote(p))}
	if strings.Contains(names[0], "$") {
		names = append(names, w.st.refValues(w.st.segs[w.st.at], word)...)
	}
	home := w.st.writeHome()
	for _, name := range names {
		written := guard.ExpandHome(home, pwdRead(name, d.cwd))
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
	w.start, w.loop, w.words = call.start, w.st.segs[w.st.at].loop, call.Words
	for _, r := range call.Redirs {
		w.words = append(slices.Clip(w.words), r.Target)
	}
	w.write(w.ds, redirectFiles(call.Redirs)...)
	i := lead(call.Words)
	if i >= len(call.Words) {
		return
	}
	ds, _, _ := runsFrom(w.ds, call.Words, w.st.folders)
	named := command{name: commandName(call.Words[i].Value), args: call.Words[i+1:]}
	w.runsAs(named, call, ds)
	for _, fields := range w.st.varFields(w.st.segs[w.st.at], call.Words[i]) {
		w.runsAs(named.as(fields), call, ds)
	}
	if w.nested {
		w.functions(call, i, ds)
	}
}

// runsAs adds what c, one reading of call, writes when it runs in ds.
func (w *writeWalk) runsAs(c command, call Call, ds []dirs) {
	name, args := c.name, c.values()
	if name == "patch" {
		// Each -d moves patch before it opens a file.
		for _, folder := range optionValues(args, patchOptions, "-d", "--directory") {
			var full bool
			ds, full = cdEach(ds, w.st.folders(Word{Value: folder, Raw: folder}))
			w.full = w.full || full
		}
	}
	if writers[name] != nil || copiers[name] != nil {
		for _, words := range w.st.expandedArgs(c.args, w.shell) {
			w.named(ds, name, values(words))
		}
	}
	if w.nested && w.each == nil {
		for _, r := range runsOf(name, c.args) {
			w.runs(name, c.args, r, ds, call.envFor(len(call.Words)))
		}
	}
}

// named adds what name, a writer or a copier run in one of ds, writes by args.
func (w *writeWalk) named(ds []dirs, name string, args []string) {
	if files := writers[name]; files != nil {
		w.write(ds, files(args)...)
	}
	if copiers[name] == nil {
		return
	}
	for _, d := range ds {
		isDir := func(p string) bool { return fsx.IsDir(resolveDir(w.st.home, d.cwd, unquote(p))) }
		targets := copyTargets(copiers[name], args, isDir)
		if w.each != nil {
			// In a folder the guard can't read, any name may be a folder's.
			targets = append(targets, copyTargets(copiers[name], args, func(string) bool { return true })...)
		}
		for _, op := range targets {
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
		name := filepath.Base(unquote(src))
		if strings.Contains(dir, "..") {
			// Join would read a ".." after a link or an unread folder as undoing it.
			out = append(out, strings.TrimSuffix(dir, "/")+"/"+name)
			continue
		}
		out = append(out, filepath.Join(dir, name))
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

// copies asks when u copies a folder over one that holds a protected file, by a
// name the folder it copies has too.
func (u unnamed) copies() {
	args, specs := u.values(), copiers[u.name]
	switch {
	case u.name == "ditto":
		specs = []wrapperSpec{dittoOptions}
		if givesFlag(args, dittoOptions, 'x', "") || givesFlag(args, dittoOptions, 'c', "") {
			return
		}
	case !optionTest(args)("rRa", "--recursive", "--archive"), u.name == "rsync" && givesFlag(args, specs[0], 'n', "--dry-run"):
		return
	}
	excludes := u.excludes(specs[0])
	before := u.earlier()
	for _, spec := range specs {
		srcs, dest := operandsPast(args, spec), targetDir(specs, args)
		if dest == "" && len(srcs) > 1 {
			srcs, dest = srcs[:len(srcs)-1], srcs[len(srcs)-1]
		}
		if dest == "" {
			continue
		}
		for _, src := range srcs {
			for _, c := range u.folderCopies(src, dest, before) {
				c.excludes = excludes
				if u.asksOver(c) {
					return
				}
			}
		}
	}
}

// folderCopies is each copy that u makes of the folder src into dest, both as
// the command has them, before being what it changes ahead of u. A dest the guard
// can't read gives none.
func (u unnamed) folderCopies(src, dest string, before earlier) []folderCopy {
	st := u.st
	srcs, _ := st.texts(u.wordOf(src))
	dests, _ := st.texts(u.wordOf(dest))
	var out []folderCopy
	for _, into := range dests {
		for _, to := range st.everywhere(into) {
			if strings.ContainsAny(to, "$`") {
				continue
			}
			for _, name := range srcs {
				inside, whole := u.landsIn(name, strings.HasSuffix(into, "/") || fsx.IsDir(to))
				out = append(out, u.copiesOf(name, to, before, inside, whole)...)
			}
		}
	}
	return out
}

// copiesOf is folderCopies for the source name and the destination to, with
// landsIn's answer for them.
func (u unnamed) copiesOf(name, to string, before earlier, inside, whole bool) []folderCopy {
	var out []folderCopy
	openEnded := strings.Contains(path.Base(name), "*") || u.unreadPath(path.Base(name))
	for _, from := range u.sourcesOf(name) {
		unread := u.unreadPath(from)
		there := !unread && existsAt(from)
		added, rewritten := before.under(from)
		known := there && !rewritten && !writtenBefore(before.text, from)
		if known && !fsx.IsDir(from) || !there && !unread && !before.mayMake(name) {
			continue
		}
		// An unread name may end in a slash or a dot.
		if whole || unread && openEnded {
			out = append(out, folderCopy{from: from, to: to, known: known, whole: true, added: added})
		}
		if inside {
			out = append(out, folderCopy{from: from, to: filepath.Join(to, path.Base(from)), known: known, added: added})
		}
	}
	return out
}

// unreadPath is whether path, a source of u, has a part the guard can't read.
func (u unnamed) unreadPath(path string) bool { return expands(path) || u.st.marked(path) }

// sourcesOf is each path that name, a copy's source, gives, a wildcard read as
// what it matches now.
func (u unnamed) sourcesOf(name string) []string {
	paths := u.st.everywhere(name)
	if !strings.ContainsAny(name, "*?[{") || strings.ContainsAny(paths[0], "$`") || u.st.marked(name) {
		return paths
	}
	var out []string
	for _, p := range paths {
		alts, _ := bashglob.Braces(p)
		out = append(out, globbed(alts)...)
	}
	return out
}

// landsIn is where u puts the folder src, given a destination that is a folder
// or not: inside it under src's own name, or whole, as the destination. BSD's cp
// reads a slash at the end of src as rsync does, and GNU's doesn't.
func (u unnamed) landsIn(src string, isDir bool) (inside, whole bool) {
	base, slash := filepath.Base(src), strings.HasSuffix(src, "/")
	switch {
	case u.name == "ditto", base == ".", base == "..", u.name == "cp" && optionTest(u.values())("T", "--no-target-directory"):
		return false, true
	case u.name == "rsync":
		return !slash, slash
	}
	return isDir, !isDir || slash
}

// asksOver is whether u's copy c puts something over a protected file, which it
// asks about: a file of fixedUnder, there or not, or one of liveAt.
func (u unnamed) asksOver(c folderCopy) bool {
	if rule := u.st.protectedRule(c.to + "/" + probe); rule == "rc-edit" || rule == "git-dir-edit" && fsx.IsDir(c.to) {
		u.askReplaces(c.to, rule)
		return true
	}
	for _, rest := range u.st.fixedUnder(c.to) {
		if c.holds(rest) || c.holds(rest+".zwc") {
			if rule := u.st.protectedRule(filepath.Join(c.to, rest)); rule != "" {
				u.askReplaces(filepath.Join(c.to, rest), rule)
				return true
			}
		}
	}
	file, rule, all := u.st.liveUnder(c)
	switch {
	case rule != "":
		u.askReplaces(file, rule)
	case !all:
		u.st.ask(u.name+" copies a folder with too many files for guard-bash to look through; confirm it", "oversized-command")
	default:
		return false
	}
	return true
}

// existsAt is whether path is there now, a link that leads nowhere included.
func existsAt(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// fixedUnder is each protected file or folder below folder that has one place, by
// its path from folder, whether it exists or not: a startup file, a credential
// file at home, or what turns the kit off.
func (st *state) fixedUnder(folder string) []string {
	paths := st.h.Paths
	entries := slices.Concat(st.cfg.RCFiles,
		slices.DeleteFunc(slices.Clone(st.cfg.SensitivePaths), func(entry string) bool { return !strings.HasPrefix(entry, "~/") }),
		[]string{paths.Overlay, paths.LogDir(), paths.CacheDir(), paths.Root},
		inDir(paths.ClaudeDir, []string{"settings.json", "settings.local.json"}))
	var out []string
	for _, entry := range entries {
		place := guard.ExpandHome(st.home, entry)
		if !filepath.IsAbs(place) {
			continue
		}
		place = filepath.Clean(place)
		for _, name := range []string{place, fsx.ResolvedParent(place)} {
			for _, root := range fsx.Names(folder) {
				if name != root && fsx.Within(guard.FoldCase(root), guard.FoldCase(name)) {
					out = append(out, strings.Trim(name[len(root):], "/"))
				}
			}
		}
	}
	return unique(out)
}

// liveUnder is the first file of liveAt that c puts something over, and the rule
// for it. It enters only a folder both sides have. all is false when there
// are more than maxReached entries, so some went unread.
func (st *state) liveUnder(c folderCopy) (file, rule string, all bool) {
	listed := c.from
	if !c.known {
		listed = c.to
	}
	if file, rule := st.liveUnderAdded(c); rule != "" {
		return file, rule, true
	}
	seen := 0
	for queue := []string{""}; len(queue) > 0; queue = queue[1:] {
		entries, _ := os.ReadDir(filepath.Join(listed, queue[0]))
		for _, e := range entries {
			if seen++; seen > maxReached {
				return "", "", false
			}
			rest := path.Join(queue[0], e.Name())
			to := filepath.Join(c.to, rest)
			if rule := st.liveAt(c, rest); rule != "" {
				return to, rule, true
			}
			if c.known && e.IsDir() && !c.left(rest) && !isGit(rest) && !skippedFolders[e.Name()] && fsx.IsDir(to) {
				queue = append(queue, rest)
			}
		}
	}
	return "", "", true
}
