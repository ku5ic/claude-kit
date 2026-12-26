package bashguard

import (
	"os"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/bashglob"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/guard"
)

// search is where a find looks: the folders it starts in, the tests before its
// -exec, how deep it goes, -1 for no limit, whether it enters a linked folder,
// and whether it runs its command in each file's folder. unread is whether some
// word in it may be an operator the guard can't see, so no file is ruled out.
// late is whether it reads a folder after what's in it, when -prune no longer
// keeps it out of one.
type search struct {
	roots   []string
	tests   []findTest
	depth   int
	follows bool
	inDir   bool
	unread  bool
	late    bool
}

// findTest is one word of a find's expression: an operator, -prune, or a test.
// A test the guard reads has the texts its pattern may be, and globs, those
// with the home folder in place. One it doesn't read has none. base is whether
// it reads the file's name alone, fold whether in any letter case, and loose
// whether its globs only come near what it means. regexes are a -regex pattern
// as written.
type findTest struct {
	op                string
	texts, globs      []string
	regexes           []string
	base, fold, loose bool
}

var (
	// findGlobal is a cluster of find's options that come before its folders,
	// and findRoot one that ends in -f, which takes a folder.
	findGlobal = regexp.MustCompile(`^-([HLPEXdsx]+|O[0-9]*)$`)
	findRoot   = regexp.MustCompile(`^-[HLPEXdsx]*f$`)
	// findFollow is an option to enter linked folders, and findDepth one before
	// the folders to read each folder late.
	findFollow = regexp.MustCompile(`^-([HPEXdsx]*L[HLPEXdsx]*|follow)$`)
	findDepth  = regexp.MustCompile(`^-[HLPEXsx]*d[HLPEXdsx]*$`)
)

var (
	patternTests = map[string]bool{"-name": true, "-iname": true, "-path": true, "-ipath": true, "-wholename": true, "-iwholename": true, "-regex": true, "-iregex": true}
	findRuns     = map[string]bool{"-exec": true, "-execdir": true, "-ok": true, "-okdir": true}
	// findHolds are the words that hold for every file.
	findHolds = map[string]bool{"-a": true, "-and": true, "-print": true, "-print0": true, "-true": true, "-follow": true}
	// findAlone are the other words that take no argument.
	findAlone = map[string]bool{"-empty": true, "-delete": true, "-ls": true, "-nouser": true, "-nogroup": true, "-readable": true, "-writable": true, "-executable": true, "-false": true, "-mount": true, "-xdev": true, "-x": true, "-d": true, "-noleaf": true, "-daystart": true, "-quit": true}
	// findLate are the words that make a find read each folder late.
	findLate = map[string]bool{"-depth": true, "-d": true, "-delete": true}
	// findTakes is a word that takes one argument.
	findTakes = regexp.MustCompile(`^-([aBcm](min|time|newer)|newer[aBcmt]{0,2}|flags|fls|fprint0?|fstype|gid|group|i?lname|inum|links|perm|printf|regextype|samefile|size|type|uid|used|user|xattrname|xtype|context)$`)
	// findOperators are the words findTest keeps as an op, by each spelling.
	findOperators = map[string]string{"(": "(", ")": ")", "!": "!", "-not": "!", "-o": "-o", "-or": "-o", ",": ",", "-prune": "-prune"}
)

// regexGlob reads a -regex pattern's common forms as the glob they mean. What
// that glob matches, the pattern surely does only when it is an exactRegex.
var regexGlob = strings.NewReplacer(".*", "*", ".+", "*", "[^/]*", "*", "[^/]+", "*", `\`, "")

var exactRegex = regexp.MustCompile(`^(?:\.\*|\\\.|[^][*+?(){}|^$\\])*$`)

// searchOf reads a find with args, up to the -exec that r is.
func (w *writeWalk) searchOf(args []Word, r execRun) search {
	roots, words := startsOf(args)
	globals := args[:len(args)-len(words)]
	run := len(r.options) - len(globals) - 1
	s := search{depth: -1, inDir: r.options[len(r.options)-1].Value == "-execdir"}
	s.follows = slices.ContainsFunc(args, func(o Word) bool { return findFollow.MatchString(o.Value) })
	s.late = slices.ContainsFunc(globals, func(o Word) bool { return findDepth.MatchString(o.Value) })
	for _, root := range roots {
		for _, text := range w.texts(root) {
			s.unread = s.unread || strings.HasPrefix(text, "-") || findOperators[text] != ""
			s.roots = append(s.roots, guard.ExpandHome(w.st.writeHome(), text))
		}
	}
	s.read(w, words, run)
	return s
}

// read adds the tests in words before the one at run to s, and what words after
// it change for the whole find too.
func (s *search) read(w *writeWalk, words []Word, run int) {
	var before []findTest
	found := false
	for i := 0; i < len(words); i++ {
		if i == run {
			before, found = s.tests, true
		}
		switch op := words[i].Value; {
		case patternTests[op] && i+1 < len(words):
			i++
			s.tests = append(s.tests, w.patternTest(op, words[i]))
		case op == "-maxdepth" && i+1 < len(words):
			i++
			if n, err := strconv.Atoi(words[i].Value); err == nil {
				s.depth = n
			}
		case findRuns[op]:
			i += runLength(words[i:])
			s.tests = append(s.tests, findTest{})
		case !words[i].literal:
			s.unread = true
		case findOperators[op] != "":
			s.tests = append(s.tests, findTest{op: findOperators[op]})
		case !findHolds[op]:
			i += s.other(words[i:])
		}
	}
	s.tests = slices.Clip(before)
	s.unread = s.unread || !found
}

// other adds the test or action that starts words, one whose verdict the guard
// can't tell, and gives how many arguments it takes.
func (s *search) other(words []Word) int {
	n := findArgs(words)
	s.unread = s.unread || n < 0
	s.late = s.late || n == 0 && findLate[words[0].Value]
	s.tests = append(s.tests, findTest{})
	return max(n, 0)
}

// findArgs is how many arguments the test or action that starts words takes, or
// -1 for one the guard doesn't know.
func findArgs(words []Word) int {
	switch op := words[0].Value; {
	case op == "-depth" || op == "-mindepth":
		// BSD's -depth may take a number.
		if _, err := strconv.Atoi(words[min(1, len(words)-1)].Value); err != nil {
			return 0
		}
		return 1
	case findAlone[op]:
		return 0
	case findTakes.MatchString(op):
		return 1
	case op == "-fprintf":
		return 2
	}
	return -1
}

// runLength is how many words an -exec's command takes, up to its ";" or the
// "+" after a {}.
func runLength(words []Word) int {
	for i, word := range words {
		if word.Value == ";" || word.Value == "+" && words[i-1].Value == "{}" {
			return i
		}
	}
	return len(words)
}

// patternTest is the test op makes with word, its pattern.
func (w *writeWalk) patternTest(op string, word Word) findTest {
	t := findTest{
		base:  strings.HasSuffix(op, "name") && !strings.HasSuffix(op, "wholename"),
		fold:  strings.HasPrefix(op, "-i"),
		texts: w.texts(word),
	}
	for i, text := range t.texts {
		if strings.HasSuffix(op, "regex") {
			t.regexes = append(t.regexes, text)
			t.loose = t.loose || !exactRegex.MatchString(text)
			text = regexGlob.Replace(text)
			t.texts[i] = text
		}
		glob := text
		if !word.literal || strings.HasPrefix(word.Raw, "~") {
			glob = guard.ExpandHome(w.st.writeHome(), text)
		}
		if t.fold {
			glob = strings.ToLower(glob)
			t.texts = append(t.texts, strings.ToLower(text))
		}
		t.globs = append(t.globs, glob)
	}
	return t
}

// texts is each text word may read as, less an empty one. Too many to tell
// marks the walk full.
func (w *writeWalk) texts(word Word) []string {
	out, ok := w.st.texts(word)
	w.full = w.full || !ok || len(out) > maxPlaces
	return slices.DeleteFunc(distinct(out), func(text string) bool { return text == "" })
}

// startsOf is the folders a find with options starts in, here when it names
// none, and its tests, the words after them.
func startsOf(options []Word) (roots, tests []Word) {
	i := 0
scan:
	for ; i < len(options); i++ {
		switch v := options[i].Value; {
		case v == "-D":
			i++
		case findRoot.MatchString(v) && i+1 < len(options):
			i++
			roots = append(roots, options[i])
		case v == "--" || findGlobal.MatchString(v):
		case strings.HasPrefix(v, "-") || v == "(" || v == "!":
			break scan
		default:
			roots = append(roots, options[i])
		}
	}
	if len(roots) == 0 {
		roots = []Word{{Value: ".", Raw: ".", literal: true}}
	}
	return roots, options[min(i, len(options)):]
}

// under is each path below root that glob, a pattern of the whole path, may
// match: what's left of it once some first part has matched root.
func under(root, glob string) []string {
	root = strings.TrimSuffix(root, "/")
	var out []string
	for _, i := range bashglob.Prefixes(glob, root) {
		rest := glob[i:]
		if strings.HasSuffix(glob[:i], "*") {
			// The * may end with root, or go on below it.
			out = append(out, root+"/"+strings.TrimPrefix(rest, "/"), root+"/*"+rest)
		} else if strings.HasPrefix(rest, "/") {
			out = append(out, root+rest)
		}
	}
	return out
}

// files is each file s may find, as its command gets it: each folder it starts
// in, a file there, one by each name it tests, and each path it tests, there
// and as written, less what its tests surely leave out. Past the walk's limit of
// tests it marks the walk full.
func (w *writeWalk) files(s search) []Word {
	var texts, names, out []string
	add := func(text string, as fileKind) {
		if w.limits.tests -= len(s.tests); w.limits.tests < 0 {
			w.full = true
			return
		}
		if reached, _ := s.reaches(text, as); reached != no {
			out = append(out, text)
		}
	}
	if !s.inDir {
		texts = append(texts, s.roots...)
	}
	for _, t := range s.tests {
		if t.base {
			names = append(names, t.texts...)
			continue
		}
		texts = append(texts, t.texts...)
		for _, root := range s.roots {
			if t.fold {
				root = strings.ToLower(root)
			}
			for _, glob := range t.globs {
				texts = append(texts, under(root, glob)...)
			}
		}
	}
	for _, root := range s.roots {
		for _, name := range names {
			add(root+"/"+name, anyDepth)
		}
		out = append(out, root+"/{}")
	}
	for _, text := range texts {
		add(text, pattern)
	}
	seen := map[string]bool{}
	var words []Word
	for _, text := range out {
		if s.inDir {
			text = "./" + path.Base(text)
		}
		if !seen[text] {
			seen[text] = true
			words = append(words, fileWord(text))
		}
	}
	return words
}

// searched is each folder an -execdir command of s may run in, from each of
// ds: each it starts in, the folder that holds it, one below it, that of each
// path it tests, and each on disk with a file its tests may let through.
func (w *writeWalk) searched(s search, ds []dirs) []dirs {
	var folders []string
	for _, t := range s.tests {
		for _, text := range t.texts {
			if reached, _ := s.reaches(text, pattern); !t.base && reached != no {
				folders = append(folders, path.Dir(text))
			}
		}
	}
	for _, root := range s.roots {
		folders = append(folders, root, root+"/..", root+"/{}")
	}
	seen := map[string]bool{}
	var out []dirs
	add := func(d dirs, folder string) {
		d.cd([]Word{{Value: folder}})
		if !seen[d.cwd] {
			seen[d.cwd] = true
			out = append(out, d)
		}
	}
	for _, d := range ds {
		for _, folder := range folders {
			add(d, folder)
		}
		for _, root := range s.roots {
			for _, folder := range w.holding(s, d.cwd, root) {
				add(d, folder)
			}
		}
	}
	return out
}

// holding is each folder in root, read from cwd, with a file on disk that s
// may find. Past the walk's limit of files it marks the walk full.
func (w *writeWalk) holding(s search, cwd, root string) []string {
	type level struct {
		folder string
		depth  int
	}
	var out []string
	for queue := []level{{strings.TrimSuffix(root, "/"), 1}}; len(queue) > 0; queue = queue[1:] {
		at := queue[0]
		if s.depth >= 0 && at.depth > s.depth {
			break
		}
		folder := fsx.Abs(cwd, at.folder+"/")
		entries, _ := os.ReadDir(folder)
		found := false
		for _, e := range entries {
			if w.limits.files--; w.limits.files < 0 {
				w.full = true
				return out
			}
			file := at.folder + "/" + e.Name()
			reached, pruned := s.reaches(file, onDisk)
			found = found || reached != no
			if !pruned && (e.IsDir() || s.follows && fsx.IsDir(fsx.Abs(cwd, file))) {
				queue = append(queue, level{file, at.depth + 1})
			}
		}
		if found {
			out = append(out, folder)
		}
	}
	return out
}

// truth is what a find's tests say of a file: maybe when the guard can't tell.
type truth int

const (
	no truth = iota
	maybe
	yes
)

// fileKind is what a text a find's tests are read for stands for: a file on
// disk, every file a pattern matches, or a name in any folder under a root.
type fileKind int

const (
	onDisk fileKind = iota
	pattern
	anyDepth
)

// visit is a find's reading of its tests for one file, at the one it's at.
type visit struct {
	tests  []findTest
	at     int
	file   string
	as     fileKind
	pruned bool
}

// reaches is whether a find with s runs its -exec on file, and whether it
// surely stays out of file, a folder.
func (s search) reaches(file string, as fileKind) (reached truth, pruned bool) {
	v := &visit{tests: s.tests, file: file, as: as}
	reached, closed := v.group(true)
	if s.unread || closed {
		return maybe, false
	}
	return reached, v.pruned && !s.late
}

// group reads the tests up to the ")" that ends them, and gives what they come
// to. With none left first, it gives whether a find gets past the last of
// them, where its -exec is. live is whether a find surely reads the first.
func (v *visit) group(live bool) (met truth, closed bool) {
	before, now, negate := no, yes, false
	for v.at < len(v.tests) {
		t := v.tests[v.at]
		v.at++
		switch t.op {
		case ")":
			return max(before, now), true
		case "-o":
			before, now = max(before, now), yes
			continue
		case ",":
			before, now = no, yes
			continue
		case "!":
			negate = !negate
			continue
		}
		is, open := v.one(t, live && before == no && now == yes)
		if open {
			return min(yes-before, now, is), false
		}
		if negate {
			is, negate = yes-is, false
		}
		now = min(now, is)
	}
	return min(yes-before, now), false
}

// one is what t comes to: a test, -prune, or the group a "(" starts. open is
// whether that group holds the find's -exec, so it doesn't end first.
func (v *visit) one(t findTest, live bool) (is truth, open bool) {
	switch t.op {
	case "(":
		is, closed := v.group(live)
		return is, !closed
	case "-prune":
		v.pruned = v.pruned || live
		return yes, false
	}
	return v.test(t), false
}

// test is whether v's file passes t.
func (v *visit) test(t findTest) truth {
	if v.as == anyDepth && !t.base {
		return maybe
	}
	file := v.file
	if t.base {
		file = path.Base(file)
	}
	if t.fold {
		file = strings.ToLower(file)
	}
	hits := 0
	for _, glob := range t.globs {
		// A pattern's * may stand for more than a ?, [, or \* here lets through.
		if strings.ContainsAny(glob, "$`") || v.as != onDisk && strings.ContainsAny(glob, `?[\`) {
			return maybe
		}
		if bashglob.Match(glob, file) {
			hits++
		}
	}
	switch {
	case t.loose || len(t.globs) == 0:
		return maybe
	case hits == len(t.globs):
		return yes
	case hits == 0 && v.as == onDisk:
		return no
	}
	return maybe
}
