package bashguard

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/ku5ic/claude-kit/go/internal/bashglob"
	"github.com/ku5ic/claude-kit/go/internal/classify"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/guard"
)

// unnamed is a command that may write files its words don't name: those of an
// archive, a diff, or a copied folder.
type unnamed struct {
	command
	call Call
}

// unnamedChecks are the checks of each command that may be unnamed, by name.
var unnamedChecks = func() map[string]func(unnamed) {
	checks := map[string]func(unnamed){
		"patch": unnamed.patch, "git": unnamed.gitApplies,
		"cp": unnamed.copies, "rsync": unnamed.copies,
		"ditto": func(u unnamed) { u.unpacks(dittoFolders); u.copies() },
	}
	for name, folders := range unpackers {
		checks[name] = func(u unnamed) { u.unpacks(folders) }
	}
	return checks
}()

// unnamedWrites asks before call, one of seg's, may replace a protected file it
// doesn't name.
func (st *state) unnamedWrites(seg Segment, call Call) {
	start := lead(call.Words)
	if start >= len(call.Words) {
		return
	}
	word := call.Words[start]
	names := st.varFields(seg, word)
	if len(names) == 0 {
		names = [][]string{nil}
	}
	// A function's body is checked at each call, with its arguments.
	if st.inFunction() && slices.ContainsFunc(slices.Concat(call.Words, call.Inputs), func(w Word) bool { return !w.literal && paramRef.MatchString(w.Value) }) {
		return
	}
	defer func(was dirs, may []dirs) { st.dirs, st.may.ds = was, may }(st.dirs, st.may.ds)
	if from, moved, _ := runsFrom(st.may.ds, call.Words, st.folders); moved {
		st.may.ds, st.lost = from, true
	}
	for _, fields := range names {
		u := unnamed{command{st: st, name: commandName(word.Value), args: call.Words[start+1:]}.as(fields), call}
		if check := unnamedChecks[u.name]; check != nil {
			check(u)
		}
	}
}

// read is args by option, each with the values it's given, "" for one that
// takes none, and the operands under "".
func (f gitFlags) read(args []string) map[string][]string {
	given := map[string][]string{}
	f.walk(args, func(opt, value string) { given[opt] = append(given[opt], value) })
	return given
}

// givenAny is whether given holds one of options.
func givenAny(given map[string][]string, options ...string) bool {
	return slices.ContainsFunc(options, func(option string) bool { return given[option] != nil })
}

// unpackers are the folders each command that unpacks an archive puts it in,
// none when args only list, test, print, or make one.
var unpackers = map[string]func(args []string) []string{
	"tar": tarFolders, "bsdtar": tarFolders, "unzip": unzipFolders, "cpio": cpioFolders,
	"7z": sevenZipFolders, "7za": sevenZipFolders, "7zr": sevenZipFolders, "7zz": sevenZipFolders, "7zzs": sevenZipFolders,
}

// The options of each unpacker that take a value, and the long ones read here.
var (
	tarOptions = gitFlags{
		// bsdtar's -s renames, and GNU's takes no value.
		valued: "bCfFgINsTVX",
		longValued: []string{"--directory", "--cd", "--file", "--files-from", "--exclude", "--exclude-from", "--strip-components",
			"--transform", "--xform", "--use-compress-program", "--blocking-factor", "--owner", "--group", "--mode"},
		long: []string{"--extract", "--get", "--to-stdout", "--absolute-names", "--absolute-paths", "--one-top-level"},
	}
	unzipOptions = gitFlags{valued: "dP"}
	cpioOptions  = gitFlags{
		valued:     "CDEFHIMOR",
		longValued: []string{"--directory", "--file", "--format", "--pattern-file", "--owner", "--block-size", "--io-size"},
		long:       []string{"--extract", "--pass-through", "--list", "--to-stdout", "--insecure", "--rename-batch-file"},
	}
	dittoOptions = wrapperSpec{values: []string{"--arch", "--bom", "--zlibCompressionLevel"}}
)

// anywhere is the folders of an unpack with an option that may put a file outside
// the folder it names.
var anywhere = []string{"/"}

func tarFolders(args []string) []string {
	given := tarOptions.read(dashed(args))
	renames := slices.Concat(given["-s"], given["--transform"], given["--xform"])
	switch {
	case !givenAny(given, "-x", "--extract", "--get") || givenAny(given, "-O", "--to-stdout"):
		return nil
	// A list of names may hold a -C of its own.
	case givenAny(given, "-P", "--absolute-names", "--absolute-paths", "-T", "--files-from"),
		slices.ContainsFunc(renames, func(rename string) bool { return !renamesBelow(rename) }):
		return anywhere
	}
	folders := orHere(slices.Concat(given["-C"], given["--directory"], given["--cd"]))
	for _, top := range given["--one-top-level"] {
		if strings.HasPrefix(top, "/") || expands(top) {
			return []string{top}
		}
		for i, folder := range folders {
			folders[i] = folder + "/" + top
		}
	}
	return folders
}

// renamesBelow is whether rename, GNU's s/old/new/ or bsdtar's /old/new/, surely
// leaves each file below the folder it goes in.
func renamesBelow(rename string) bool {
	rename = strings.TrimPrefix(rename, "s")
	if rename == "" || otherRef.MatchString(rename) {
		return false
	}
	parts := strings.Split(rename, rename[:1])
	if len(parts) != 4 {
		return false
	}
	name, flags := parts[2], parts[3]
	return !strings.HasPrefix(name, "/") && !strings.HasPrefix(name, ".") && !strings.Contains(name, "..") && !strings.ContainsFunc(flags, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

// dashed is tar's args with a first word of letters alone, as in tar xfC a ~,
// read as one option each, whose values are the words after it in turn.
func dashed(args []string) []string {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return args
	}
	var out []string
	rest := args[1:]
	for _, letter := range args[0] {
		out = append(out, "-"+string(letter))
		if strings.ContainsRune(tarOptions.valued, letter) && len(rest) > 0 {
			out, rest = append(out, rest[0]), rest[1:]
		}
	}
	return append(out, rest...)
}

func unzipFolders(args []string) []string {
	given := unzipOptions.read(args)
	if given[""] == nil || givenAny(given, "-l", "-t", "-v", "-p", "-c", "-z", "-Z", "-h") {
		return nil
	}
	if givenAny(given, "-:") {
		return anywhere
	}
	return orHere(given["-d"])
}

func cpioFolders(args []string) []string {
	given := cpioOptions.read(args)
	passes := givenAny(given, "-p", "--pass-through")
	switch {
	case !passes && !givenAny(given, "-i", "--extract") || givenAny(given, "-t", "--list", "--to-stdout"):
		return nil
	case givenAny(given, "--insecure", "--rename-batch-file"):
		return anywhere
	case passes:
		return orHere(given[""])
	}
	return orHere(slices.Concat(given["-D"], given["--directory"]))
}

func sevenZipFolders(args []string) []string {
	ops := nonOptions(args)
	if len(ops) == 0 || !slices.Contains([]string{"x", "e"}, strings.ToLower(ops[0])) || slices.Contains(args, "-so") {
		return nil
	}
	var folders []string
	for _, a := range args {
		if strings.HasPrefix(a, "-spf") {
			return anywhere
		}
		if folder, ok := strings.CutPrefix(a, "-o"); ok {
			folders = append(folders, folder)
		}
	}
	return orHere(folders)
}

func dittoFolders(args []string) []string {
	ops := operandsPast(args, dittoOptions)
	if !givesFlag(args, dittoOptions, 'x', "") || len(ops) == 0 {
		return nil
	}
	return ops[len(ops)-1:]
}

// orHere is folders, or the current one for none.
func orHere(folders []string) []string {
	if len(folders) == 0 {
		return []string{"."}
	}
	return folders
}

// unpacks asks when u unpacks an archive into one of folders outside scratch.
func (u unnamed) unpacks(folders func([]string) []string) {
	for _, folder := range folders(u.values()) {
		u.willChange(u.st.everywhere(folder))
		if !u.keepsInScratch(folder) {
			u.st.ask(u.name+" unpacks into "+folder+", and guard-bash doesn't open an archive to see which files it replaces; confirm it, or unpack in the scratchpad", "computed-command")
			return
		}
	}
}

// keepsInScratch is whether folder, as u names it, is surely in scratch.
func (u unnamed) keepsInScratch(folder string) bool {
	st := u.st
	for run := st; run != nil; run = run.outer {
		if run.linksBefore(run.at) {
			return false
		}
	}
	// Unquoted counts as quoted: a scratch path with a space in it splits into
	// names that don't exist.
	if st.scratchDir(Word{Value: folder, Raw: `"` + folder + `"`}) {
		return true
	}
	if strings.Contains(folder, "..") || strings.ContainsAny(folder, "$`") {
		return false
	}
	moved := len(wrapperFolders(u.call.Words, len(u.call.Words))) > 0
	if !moved && !filepath.IsAbs(st.expand(folder)) && st.lastMoved().movedToScratch() {
		return true
	}
	return !slices.ContainsFunc(st.everywhere(folder), func(at string) bool {
		return strings.ContainsAny(at, "$`") || !st.h.Paths.InScratch(at, true)
	})
}

// movedToScratch is whether the last cd here went to scratch and can't have
// failed: what follows runs only if it worked, or the command made its folder.
func (st *state) movedToScratch() bool {
	m, ok := st.lastMove(st.segs[st.at])
	if !ok || !m.scratch {
		return false
	}
	calls := st.segs[m.at].Calls
	words := calls[len(calls)-1].Words
	folder := words[len(words)-1].Value
	if v := quotedVar.FindStringSubmatch(`"` + folder + `"`); v != nil && v[4] == "" {
		if _, fresh := st.varPath(v[1]+v[2], 1); fresh {
			return true
		}
	}
	return andChain(st.segs, m.at, st.at) || slices.ContainsFunc(st.segs[:m.at], func(seg Segment) bool {
		return slices.ContainsFunc(seg.Calls, func(call Call) bool {
			made := staged{Call: call}.command()
			return made.name == "mkdir" && slices.Contains(made.values(), folder)
		})
	})
}

// protectedRule is the rule a named write to path, absolute, breaks, "" for
// none or one that's turned off.
func (st *state) protectedRule(path string) string {
	rule := ""
	switch {
	case st.credential(path):
		rule = "sensitive-write"
	case guard.IsRCFile(st.cfg, st.home, path):
		rule = "rc-edit"
	case guard.InGitDir(fsx.Names(path)):
		rule = "git-dir-edit"
	case guard.IsGuardedLockfile(st.cfg, path) && !st.h.Paths.InScratch(path, true):
		rule = "lockfile-edit"
	case st.kitSwitch(path) != "":
		rule = "kit-switch"
	}
	if st.h.RuleDisabled(rule) {
		return ""
	}
	return rule
}

// askReplaces asks about file, which u may replace and doesn't name.
func (u unnamed) askReplaces(file, rule string) {
	u.st.ask(u.name+" may replace "+file+", a protected file this command doesn't name; confirm it", rule)
}

// maxDiff is the most of a diff, in bytes, the guard reads.
const maxDiff = 8 << 20

// diff is what a command that applies one gives it: the files that hold it,
// none for stdin, each folder it moves to first, how many leading parts of a
// name it drops, below zero when the guard can't tell, and the folder it puts
// in front of what's left.
type diff struct {
	files   []string
	folders []string
	strip   int
	under   string
	// inRepo is whether names start at the repo's top too.
	inRepo bool
}

// patch checks a patch that takes the files to change from its diff.
func (u unnamed) patch() {
	args := u.values()
	dry := givesFlag(args, patchOptions, 'C', "--dry-run") || givesFlag(args, patchOptions, 0, "--check") ||
		givesFlag(args, patchOptions, 'v', "--version") || givesFlag(args, patchOptions, 0, "--help")
	if dry || len(operandsPast(args, patchOptions)) > 0 {
		return
	}
	u.applies(diff{
		files:   optionValues(args, patchOptions, "-i", "--input"),
		folders: optionValues(args, patchOptions, "-d", "--directory"),
		strip:   lastNumber(optionValues(args, patchOptions, "-p", "--strip"), -1),
	})
}

// diffOptions are the options of git apply and git am.
var diffOptions = gitFlags{
	valued: "pC", attached: "S",
	longValued: []string{"--directory", "--exclude", "--include", "--whitespace", "--build-fake-ancestor", "--patch-format", "--resolvemsg"},
	long: []string{"--apply", "--check", "--stat", "--numstat", "--summary", "--cached",
		"--continue", "--resolved", "--skip", "--abort", "--quit", "--retry", "--show-current-patch"},
}

// gitApplies checks a git apply or git am that changes files.
func (u unnamed) gitApplies() {
	sub, args, dir := classify.GitSubcommand(u.values())
	if sub != "apply" && sub != "am" {
		return
	}
	u.name = "git " + sub
	given := diffOptions.read(args)
	dry := givenAny(given, "--check", "--stat", "--numstat", "--summary") && !givenAny(given, "--apply")
	if dry || givenAny(given, "--cached", "--continue", "--resolved", "-r", "--skip", "--abort", "--quit", "--retry", "--show-current-patch") {
		return
	}
	d := diff{files: given[""], strip: lastNumber(given["-p"], 1), inRepo: true}
	if dir != "" {
		d.folders = []string{dir}
	}
	if under := given["--directory"]; len(under) > 0 {
		d.under = under[len(under)-1]
	}
	u.applies(d)
}

// lastNumber is the last of texts, none for no option, as a number, and below
// zero when it isn't one.
func lastNumber(texts []string, none int) int {
	if len(texts) == 0 {
		return none
	}
	n, err := strconv.Atoi(texts[len(texts)-1])
	if err != nil {
		return -1
	}
	return n
}

// applies asks when d changes a protected file, or can't be read.
func (u unnamed) applies(d diff) {
	before := u.earlier()
	stdin := len(d.files) == 0
	if stdin && len(u.call.Inputs) == 1 && len(u.call.Heredocs) == 0 && !u.call.otherFD {
		d.files = values(u.call.Inputs)
	} else if stdin {
		d.files = []string{"-"}
	}
	var all []string
	defer func() { u.willChange(all) }()
	for _, shell := range u.st.may.ds {
		runs := []dirs{shell}
		for _, folder := range d.folders {
			runs, _ = cdEach(runs, u.st.folders(u.wordOf(folder)))
		}
		for _, run := range runs {
			from := run.cwd
			if stdin {
				from = shell.cwd
			}
			changed, unread := u.diffChanges(d, from, run.cwd, before)
			if unread != "" {
				u.st.ask(u.name+" changes the files a diff names, and guard-bash can't read this one ("+unread+"); confirm it", "computed-command")
				return
			}
			for _, file := range changed {
				if rule := u.st.protectedRule(file); rule != "" {
					u.askReplaces(file, rule)
					return
				}
			}
			all = append(all, changed...)
		}
	}
}

// startsIn is each folder that d, applied in dir, may read its names from.
func (u unnamed) startsIn(d diff, dir string) []string {
	starts := []string{dir}
	if d.inRepo {
		starts = append(starts, cmp.Or(git.Toplevel(dir), dir))
	}
	for i, start := range starts {
		starts[i] = fsx.Abs(start, u.st.expand(d.under))
	}
	return unique(starts)
}

// wordOf is the word of u that gives value, or value as written when an option
// has it attached.
func (u unnamed) wordOf(value string) Word {
	words := slices.Concat(u.args, u.call.Inputs)
	if i := slices.IndexFunc(words, func(w Word) bool { return w.Value == value }); i >= 0 {
		return words[i]
	}
	return Word{Value: value, Raw: value}
}

// diffChanges is each file that d, its diffs read from dir and applied in runs,
// may change; unread says why they can't be told.
func (u unnamed) diffChanges(d diff, dir, runs string, before earlier) (changed []string, unread string) {
	source := hostCall{call: u.call, before: before.text, home: u.st.pinnedHome(), cwd: dir, dir: dir}
	starts := u.startsIn(d, runs)
	for _, file := range d.files {
		texts, ok := u.st.texts(u.wordOf(file))
		if !ok {
			return nil, "a variable names too many files"
		}
		for _, name := range texts {
			for _, path := range u.matched(name, dir) {
				if before.changes(fsx.Abs(dir, path)) {
					return nil, "the command changes it first"
				}
				if info, err := os.Stat(fsx.Abs(dir, path)); err == nil && info.Size() > maxDiff {
					return nil, "it's over " + strconv.Itoa(maxDiff>>20) + " MB"
				}
				text := source.read("", path)
				if text.unread != "" {
					return nil, text.unread
				}
				found := diffFiles(text.text)
				if len(found) == 0 {
					return nil, "it names no file in plain text"
				}
				var files []string
				for _, name := range found {
					for _, rest := range stripped(name, d.strip) {
						for _, start := range starts {
							files = append(files, fsx.Abs(start, rest))
						}
					}
				}
				changed = append(changed, files...)
				for _, file := range files {
					before.unnamed = append(before.unnamed, placeKey(file))
				}
			}
		}
	}
	return changed, ""
}

// matched is name, a file or a wildcard as the command has it, as each path it
// gives from dir, or as written for stdin and for one that matches nothing.
func (u unnamed) matched(name, dir string) []string {
	name = u.st.expand(name)
	if name == "-" || !strings.ContainsAny(name, "*?[{") {
		return []string{name}
	}
	alts, _ := bashglob.Braces(fsx.Abs(dir, name))
	if hits := globbed(alts); len(hits) > 0 {
		return hits
	}
	return []string{name}
}
