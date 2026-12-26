package bashguard

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/bashglob"
	"github.com/ku5ic/claude-kit/go/internal/classify"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/guard"
)

// asksOnReached asks when r, a command this find or fd runs on each file it
// finds, writes a startup file, a lockfile, or a file in .git that it may find.
func (c *command) asksOnReached(r execRun) {
	s, ok := c.finderOf(r)
	if !ok {
		return
	}
	for _, root := range s.roots {
		unread := c.st.unreadText(root, func(name string) bool { return !knownName(name) })
		for _, d := range c.st.may.ds {
			names, writes, all := c.mayWrite(r, d, root, s.follows)
			switch {
			case writes && unread:
				c.st.ask(c.name+" writes each file it finds in "+root+", a folder guard-bash can't read; confirm it", "computed-command")
				return
			case !all && c.findsUnseen(s, root):
				c.st.ask(c.name+" writes files in "+root+", which holds too many for guard-bash to look through; confirm it", "oversized-command")
				return
			}
			for _, name := range names {
				file := strings.TrimSuffix(root, "/") + "/" + name
				if s.finds(root, name) && slices.ContainsFunc(c.writesFound(r, d, file), c.st.protects) {
					c.st.ask(c.name+" may find "+file+", and what it runs there writes a protected file; confirm the search", "computed-command")
					return
				}
			}
		}
	}
}

// mayWrite is the name of each file that r, run from d on a file below root,
// may write a protected one for: those protected there, those beside one when r
// writes beside what it's given, and those in a folder it puts files in. writes
// is whether r writes by what it's given at all: most commands only read, so
// what r does with a made-up file tells whether to look. all is false when root
// holds more than the guard reads.
func (c *command) mayWrite(r execRun, d dirs, root string, follows bool) (names []string, writes, all bool) {
	wrote := slices.DeleteFunc(c.writesFound(r, d, root+"/"+probe+"/"+probe), func(file string) bool { return !strings.Contains(file, probe) })
	if len(wrote) == 0 {
		return nil, false, true
	}
	folder := fsx.Abs(d.cwd, root)
	names, all = protectedUnder(c.st, folder, follows)
	if slices.ContainsFunc(wrote, func(file string) bool { return path.Base(file) != probe }) {
		names = append(names, beside(folder, names)...)
	}
	for _, file := range wrote {
		names = append(names, protectedBeside(c.st, filepath.Dir(file))...)
	}
	return names, true, all
}

// probe is a name no search tests for, of a file and of the folder it's in.
const probe = "kit-guard-probe"

// findsUnseen is whether s may find a lockfile or a file in .git somewhere
// below root.
func (c *command) findsUnseen(s finder, root string) bool {
	names := append(slices.Clone(c.st.cfg.LockfileGlobs), gitFiles...)
	return slices.ContainsFunc(names, func(name string) bool { return s.mayFind(root, name) })
}

// unseen is a path below root, in a folder the guard hasn't read, of a file that
// the glob name matches.
func unseen(name string) string { return probe + "/" + strings.ReplaceAll(name, "*", probe) }

// anywhere is s for unseen(name) below root, where a test that may let through
// name in some other folder leaves the guard unsure.
func (s search) anywhere(root, name string) search {
	root = strings.TrimSuffix(root, "/") + "/"
	s.tests = slices.Clone(s.tests)
	for i, t := range s.tests {
		here, there := root+unseen(name), root+"*/"+name
		if t.base {
			here, there = path.Base(here), path.Base(name)
		}
		if t.fold {
			here, there = strings.ToLower(here), strings.ToLower(there)
		}
		shapes := t.shapes()
		meets := !bashglob.MatchAny(shapes, here) && slices.ContainsFunc(shapes, func(glob string) bool { return globsMeet(glob, there) })
		if t.loose || t.level > 0 || meets {
			s.tests[i] = findTest{}
		}
	}
	return s
}

// maxPattern is the longest glob globsMeet reads, far past any path's length.
const maxPattern = 1 << 12

// globsMeet is whether some text may match both a and b. One with a class, an
// escape, or an expansion in it, or one too long to read, may match any.
func globsMeet(a, b string) bool {
	if len(a) > maxPattern || strings.ContainsAny(a+b, "[\\$`") {
		return true
	}
	star := func(glob string, at int) bool { return strings.HasPrefix(glob[at:], "*") }
	// meets[j] is whether the rest of a, from the character at hand, and b[j:] do.
	meets := make([]bool, len(b)+2)
	for i := len(a); i >= 0; i-- {
		after := slices.Clone(meets)
		for j := len(b); j >= 0; j-- {
			switch {
			case i == len(a) && j == len(b):
				meets[j] = true
			case star(a, i) || star(b, j):
				meets[j] = after[j] || meets[j+1]
			default:
				meets[j] = after[j+1] && (a[i] == b[j] || a[i] == '?' || b[j] == '?')
			}
		}
	}
	return meets[0]
}

// beside is every file in the folder of each of names, paths below folder.
func beside(folder string, names []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, name := range names {
		in := path.Dir(name)
		if seen[in] {
			continue
		}
		seen[in] = true
		entries, _ := os.ReadDir(filepath.Join(folder, in))
		for _, e := range entries {
			out = append(out, path.Join(in, e.Name()))
		}
	}
	return out
}

// finder is what a find or fd looks for: the folders it starts in, whether it
// enters a linked folder, and whether it may find a file by its path below one
// of them, or one that a glob names in some folder there.
type finder struct {
	roots   []string
	follows bool
	finds   func(root, rest string) bool
	mayFind func(root, name string) bool
}

// finderOf is the finder that c is up to the command r. ok is false for a
// command that finds no files itself, as xargs.
func (c *command) finderOf(r execRun) (f finder, ok bool) {
	switch c.name {
	case "find":
		s := c.walkFrom(c.st.may.ds).searchOf(c.args, r)
		return finder{s.roots, s.follows, s.finds, func(root, name string) bool {
			return s.anywhere(root, name).finds(root, unseen(name))
		}}, true
	case "fd", "fdfind":
		return c.fdFinder(), true
	}
	return finder{}, false
}

// finds is whether s may find the file at rest, a path below root.
func (s search) finds(root, rest string) bool {
	reached, _ := s.reaches(strings.TrimSuffix(root, "/")+"/"+rest, onDisk)
	return reached != no && (s.depth < 0 || strings.Count(rest, "/") < s.depth) && !s.staysOut(root, rest)
}

// walkFrom is a walk of what c runs in ds.
func (c *command) walkFrom(ds []dirs) *writeWalk {
	return &writeWalk{places: places{ds: slices.Clone(ds)}, st: c.st, seen: map[string]bool{}, shell: c.st.h.Shell, nested: true, limits: newWalkLimits()}
}

// writesFound is each path that r, run from d by c on file, writes.
func (c *command) writesFound(r execRun, d dirs, file string) []string {
	if len(r.options) > 0 && strings.HasSuffix(r.options[len(r.options)-1].Value, "dir") {
		d.cd([]Word{{Value: path.Dir(file)}})
		file = "./" + path.Base(file)
	}
	w := c.walkFrom([]dirs{d})
	words := filled(r.words, fileWord(file))
	if c.name != "find" {
		words = fdFilled(r.words, file)
	}
	for _, bound := range w.bound(words) {
		w.run(bound, w.ds, c.env)
	}
	out := make([]string, 0, len(w.out))
	for _, f := range w.out {
		out = append(out, f.written)
	}
	return out
}

// protects is whether path, absolute, is a startup file, one in .git, or a
// lockfile there now. A lockfile copied to a new folder is no project's yet.
func (st *state) protects(path string) bool {
	return guard.IsRCFile(st.cfg, st.home, path) || guard.InGitDir(fsx.Names(path)) ||
		guard.IsGuardedLockfile(st.cfg, path) && fsx.IsFile(path) && !st.h.Paths.InScratch(path, true)
}

// maxReached caps the entries protectedUnder reads in one folder. The tests
// lower it.
var maxReached = 20_000

// skippedFolders are the folders protectedUnder doesn't look for a lockfile in.
var skippedFolders = nameSet("node_modules", ".venv", "vendor")

// protectedUnder is each protected file under folder, by its path from there,
// in a linked folder too when follows is true. all is false when there are more
// than maxReached entries, so some are missing.
func protectedUnder(st *state, folder string, follows bool) (files []string, all bool) {
	files, _ = guard.Listed(st.cfg, st.home, folder)
	seen, entered := 0, map[string]bool{}
	for queue := []string{""}; len(queue) > 0; queue = queue[1:] {
		at := queue[0]
		entries, _ := os.ReadDir(filepath.Join(folder, at))
		for _, e := range entries {
			if seen++; seen > maxReached {
				return files, false
			}
			rest := path.Join(at, e.Name())
			file := filepath.Join(folder, rest)
			inGit := guard.InGitDir(fsx.Names(file))
			isDir := e.IsDir()
			if e.Type()&fs.ModeSymlink != 0 && follows && fsx.IsDir(file) {
				target := fsx.PhysicalPath(file)
				isDir = !entered[target] // a link back up would never end
				entered[target] = true
			}
			switch {
			case isDir && !skippedFolders[e.Name()] && (!inGit || e.Name() != "objects"):
				queue = append(queue, rest)
			case !isDir && (inGit || guard.IsGuardedLockfile(st.cfg, file)):
				files = append(files, rest)
			}
		}
	}
	return files, true
}

// protectedBeside is the name of each protected file right in folder, where a
// command puts what it's given.
func protectedBeside(st *state, folder string) []string {
	files, _ := guard.Listed(st.cfg, st.home, folder)
	return slices.DeleteFunc(files, func(file string) bool { return strings.Contains(file, "/") })
}

// fdOptions are fd's options that take a value, from fd 10's own help.
var fdOptions = wrapperSpec{values: []string{"-d", "-E", "-t", "-e", "-S", "-o", "-c", "-j", "-C", "--and", "--max-depth", "--min-depth", "--exact-depth",
	"--exclude", "--type", "--extension", "--size", "--changed-within", "--change-newer-than", "--newer", "--changed-after", "--changed-before",
	"--change-older-than", "--older", "--owner", "--format", "--batch-size", "--ignore-file", "--color", "--ignore-contain", "--threads",
	"--max-results", "--base-directory", "--path-separator", "--search-path"}}

// fdQuery is what an fd's options and pattern take a file for. unread is
// whether an expansion gives one of them, so no file is ruled out.
type fdQuery struct {
	unread, hidden              bool
	extensions, types, excluded []string
	named                       func(rest string) bool
}

// finds is whether q may take the file at rest, a path below its folder.
func (q fdQuery) finds(_, rest string) bool {
	parts := strings.Split(rest, "/")
	switch {
	case q.unread:
		return true
	case !q.hidden && slices.ContainsFunc(parts, func(part string) bool { return strings.HasPrefix(part, ".") }):
		return false
	case slices.ContainsFunc(parts, func(part string) bool { return bashglob.MatchAny(q.excluded, part) }):
		return false
	case len(q.types) > 0 && !slices.ContainsFunc(q.types, func(kind string) bool { return !fdNoFile[kind] }):
		return false
	case len(q.extensions) > 0 && !slices.ContainsFunc(q.extensions, func(ext string) bool {
		return strings.HasSuffix(strings.ToLower(rest), "."+strings.ToLower(strings.TrimPrefix(ext, ".")))
	}):
		return false
	}
	return q.named(rest)
}

// fdNoFile are the kinds fd's -t takes that are no regular file.
// A link may lead to one.
var fdNoFile = nameSet("d", "dir", "directory", "s", "socket", "p", "pipe", "b", "block-device", "c", "char-device")

// fdFlag is whether args give fd the flag short, in a cluster too, or long. fd
// takes one after its pattern as well.
func fdFlag(args []string, short byte, long string) bool {
	for i := 0; i < len(args) && args[i] != "--"; i++ {
		if givesFlag(args[i:i+1], fdOptions, short, long) {
			return true
		}
		i += boolInt(takesNextWord(fdOptions, args[i]))
	}
	return false
}

// fdOwn is fd's args less each command they have it run, up to the ; that ends
// one: fd reads on after that.
func fdOwn(args []Word) []Word {
	args = execSplit(args)
	for _, span := range slices.Backward(classify.ExecSpans(append([]string{"fd"}, values(args)...))) {
		// The spans count the name as word 0, and start past the -x.
		args = slices.Delete(args, span.From-2, min(span.To, len(args)))
	}
	return args
}

// fdFinder is the finder of the fd c.
func (c *command) fdFinder() finder {
	options := fdOwn(c.args)
	args := values(options)
	of := func(short, long string) []string { return optionValues(args, fdOptions, short, long) }
	ops := operandsPast(args, fdOptions)
	in := slices.Concat(past(ops, 1), of("", "--search-path"))
	q := fdQuery{
		unread:     slices.ContainsFunc(options, func(w Word) bool { return !slices.Contains(in, w.Value) && c.st.unread(w) }),
		hidden:     fdFlag(args, 'H', "--hidden") || fdFlag(args, 'u', "--unrestricted"),
		extensions: of("-e", "--extension"), types: of("-t", "--type"), excluded: of("-E", "--exclude"),
		named: fdPattern(args, ops),
	}
	var roots []string
	for _, w := range options {
		if slices.Contains(in, w.Value) {
			for _, text := range c.st.wordReadings(c.st.at, w) {
				roots = append(roots, guard.ExpandHome(c.st.pinnedHome(), text))
			}
		}
	}
	if len(roots) == 0 {
		roots = []string{"."}
	}
	for _, base := range of("-C", "--base-directory") {
		for i, root := range roots {
			roots[i] = fsx.Abs(c.st.expand(base), root)
		}
	}
	return finder{roots, fdFlag(args, 'L', "--follow"), q.finds, func(root, name string) bool { return q.finds(root, unseen(name)) }}
}

// fdPattern is whether an fd with args and the operands ops may take a file for
// its pattern, the first operand: a regular expression, a glob with -g, or text
// with -F, read in any letter case.
func fdPattern(args, ops []string) func(rest string) bool {
	if len(ops) == 0 || ops[0] == "" || fdFlag(args, 'p', "--full-path") {
		return func(string) bool { return true }
	}
	pattern := ops[0]
	if fdFlag(args, 'g', "--glob") {
		return func(rest string) bool {
			alts, ok := bashglob.Braces(strings.ToLower(pattern))
			return !ok || bashglob.MatchAny(alts, strings.ToLower(path.Base(rest)))
		}
	}
	if fdFlag(args, 'F', "--fixed-strings") {
		pattern = regexp.QuoteMeta(pattern)
	}
	re, err := regexp.Compile("(?i)" + pattern)
	return func(rest string) bool { return err != nil || re.MatchString(path.Base(rest)) }
}

// fdFilled is words, a command fd runs, with each placeholder read for file,
// which comes last when words have none.
func fdFilled(words []Word, file string) []Word {
	base := path.Base(file)
	stem := func(name string) string { return strings.TrimSuffix(name, path.Ext(base)) }
	fill := strings.NewReplacer("{/.}", stem(base), "{//}", path.Dir(file), "{/}", base, "{.}", stem(file), "{}", file)
	out, script, placed := slices.Clone(words), scriptAt(words), false
	for i, word := range words {
		text := fill.Replace(word.Value)
		switch {
		case text == word.Value:
			continue
		case i == script:
			out[i] = quotedWord(text) // the shell that runs it expands its $
		default:
			out[i] = fileWord(text)
		}
		placed = true
	}
	if !placed {
		out = append(out, fileWord(file))
	}
	return out
}
