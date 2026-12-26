package bashguard

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/bashglob"
	"github.com/ku5ic/claude-kit/go/internal/classify"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/guard"
	"github.com/ku5ic/claude-kit/go/internal/kitcmd"
)

// readsSensitive blocks when any of paths, in any directory the shell may be
// in, is a credential file outside scratch. nil when none is, or when sensitive-read
// is disabled, so the caller carries on. It asks about one that may be.
func (c *command) readsSensitive(paths []string) error {
	for _, p := range paths {
		if slices.ContainsFunc(c.st.everywhere(p), c.st.credential) {
			return c.block(guard.ReadBlock, "sensitive-read")
		}
		c.st.askUnreadRead(p)
	}
	return nil
}

// credential is whether path is a credential file outside scratch.
func (st *state) credential(path string) bool {
	return guard.SensitiveOutsideScratch(st.cfg, st.h.Paths, st.home, path)
}

// knownFolder opens a path in one of the two folders the guard knows by a
// variable.
var knownFolder = regexp.MustCompile(`^\$(?:\{(?:HOME|PWD)\}|(?:HOME|PWD)\b)(/|$)`)

// opensUnknownFile is whether a lone kit call opens a file the guard can't
// name, which could be a credential file: any variable but $HOME and $PWD may
// hold a folder like ~/.aws, or the whole path. The checks before this one
// expand $HOME, not $PWD, so only a plain path is read after that.
func (st *state) opensUnknownFile(call Call) bool {
	return kitcmd.ReadsFile(call.Words[1].Value) && slices.ContainsFunc(call.Words[2:], func(w Word) bool {
		if w.literal {
			return false
		}
		folder := knownFolder.FindString(w.Value)
		rest := w.Value[len(folder):]
		if strings.Contains(folder, "PWD") {
			return !programRef.MatchString(w.Value) || st.credential(st.cwd+"/"+rest)
		}
		return strings.Contains(rest, "$")
	})
}

// zshOperator is true when a word holds a zsh extendedglob operator, which a .zshrc can turn on and bash parses as text: # or ^
// anywhere, or ~ with a name on both sides (*~x). A trailing ~, an editor
// backup's name, isn't one.
func zshOperator(word string) bool {
	if strings.ContainsAny(word, "#^") {
		return true
	}
	return len(word) > 2 && strings.Contains(word[1:len(word)-1], "~")
}

// quotedPart is a part of a word's source the shell takes as text.
var quotedPart = regexp.MustCompile(`(?s)\\.|\$'(?:[^'\\]|\\.)*'|'[^']*'|"(?:[^"\\]|\\.)*"`)

// quotesMasked is raw, a word's source, with each quoted part read as a
// plain character: g/".e"#nv is g/_#nv, whose # still counts.
func quotesMasked(raw string) string { return quotedPart.ReplaceAllString(raw, "_") }

// globsSensitive blocks a read of an unquoted glob the shell expands into a
// credential file. The files it matches now, in any directory the shell may
// be in, decide (cat docs/adr/*12* reads no *.p12). Where the guard doesn't
// know the cwd or can't expand the glob, one that names a credential blocks
// too (cat .e*).
func (c *command) globsSensitive(words []Word) error {
	for _, a := range words {
		if !globs(a) {
			continue
		}
		hits, ok := c.st.expandGlob(a.Value)
		if slices.ContainsFunc(hits, c.st.credential) || !ok && guard.SearchesSensitive(c.st.cfg, c.st.home, "", a.Value, false) {
			return c.block(guard.ReadBlock, "sensitive-read")
		}
	}
	return nil
}

// globs is whether the shell may expand w into the names of files.
func globs(w Word) bool {
	return !w.literal && strings.ContainsAny(w.Value, wildcards+listOpen) || zshOperator(quotesMasked(w.Raw))
}

// knowsDir is whether the guard can list the directory path starts from:
// it's absolute, or the tracked cwd is sure and a directory.
func (st *state) knowsDir(path string) bool {
	return filepath.IsAbs(path) || !st.lost && fsx.IsDir(st.cwd)
}

// expandGlob is every file glob could match from each directory the shell
// may be in, whatever the shell's options: names compare in any case and
// dotfiles count, so nocaseglob, CASE_GLOB, and dotglob can only shrink what
// the shell expands. A leading ~/ or $HOME/ is the home directory. A name
// holding a zsh extendedglob operator (# ^ ~, which a .zshrc can turn on)
// counts as *, any file in its directory, since the guard doesn't read them.
// A wildcard before the last "/" is followed as shellNames does.
// ok is false when hits may miss a file: the cwd a relative glob starts from
// is lost or isn't a directory (cd "$X"), a directory can't be read, the glob
// starts at another user's ~ or holds an expansion, a zsh ** or qualifier, too
// many {a,b}, a bracket, whose classes differ between shells ([!x],
// [[:alpha:]]), or a wildcard or extendedglob operator before its last "/".
func (st *state) expandGlob(glob string) (hits []string, ok bool) {
	otherHome := strings.HasPrefix(glob, "~") && !strings.HasPrefix(glob, "~/")
	glob = st.expand(glob)
	if otherHome || strings.ContainsAny(glob, "$`()") {
		return nil, false
	}
	alts, ok := bashglob.Braces(glob)
	if !ok {
		return nil, false
	}
	loose := strings.Contains(glob, "[") || strings.Contains(glob, "**")
	ok = !loose && st.knowsDir(glob)
	bases := map[string][]string{} // each directory's patterns, so it's listed once
	for _, alt := range alts {
		for _, path := range st.everywhere(alt) {
			dir, base := filepath.Split(path)
			if zshOperator(base) {
				base = "*"
			}
			if !loose && base != "" && !wildFolder(dir) {
				bases[dir] = append(bases[dir], strings.ToLower(base))
				continue
			}
			names, _ := st.shellNames(dir + base)
			hits, ok = append(hits, names...), false
		}
	}
	for dir, patterns := range bases {
		found, read := matching(dir, patterns)
		hits, ok = append(hits, found...), ok && read
	}
	return hits, ok
}

// wildFolder is whether dir holds a wildcard or a zsh extendedglob operator.
func wildFolder(dir string) bool { return zshOperator(dir) || strings.ContainsAny(dir, "*?") }

// matching is each file in dir one of patterns, in lower case, matches; ok is
// false when dir can't be read. A dir that doesn't exist has none: the shell
// passes the pattern as written, a name no file has.
func matching(dir string, patterns []string) (hits []string, ok bool) {
	entries, err := os.ReadDir(dir)
	for _, e := range entries {
		if slices.ContainsFunc(patterns, func(p string) bool { return bashglob.Match(p, strings.ToLower(e.Name())) }) {
			hits = append(hits, filepath.Join(dir, e.Name()))
		}
	}
	return hits, err == nil || errors.Is(err, fs.ErrNotExist)
}

// readers only read the files they're given: the pure readers, and the
// pagers and editors that write only on a flag. Any other command naming a
// kit switch gets a prompt, since a write there can turn the kit off.
var readers = func() map[string]bool {
	m := maps.Clone(classify.PureReaders)
	for _, name := range []string{"bat", "less", "more", "file", "sed", "sd"} {
		m[name] = true
	}
	return m
}()

// metadataOnly commands act on a file's name or metadata, or use a key
// without printing it, so naming a credential file is no read. git is
// read per subcommand, by gitReads.
var metadataOnly = map[string]bool{
	"ls": true, "stat": true, "test": true, "[": true, "touch": true, "rm": true, "rmdir": true,
	"chmod": true, "chown": true, "mkdir": true, "realpath": true, "readlink": true, "file": true,
	"wc": true, "du": true, "basename": true, "dirname": true, "echo": true, "printf": true, "cd": true,
	"tee": true, "ssh": true, "ssh-add": true,
}

// patternFirst is how many leading operands are a pattern, script, or
// filter rather than a path.
var patternFirst = map[string]int{"grep": 1, "egrep": 1, "fgrep": 1, "rg": 1, "sed": 1, "awk": 1, "jq": 1, "yq": 1, "sd": 2, "git grep": 1}

// patternFlag is how a patternFirst command takes its pattern or script from
// a flag instead, which leaves every operand a path: the short letters giving
// it inline (pattern) or from a file (file), the short letters whose value
// ends their cluster (valued), and the long names, true for a file.
type patternFlag struct {
	pattern, file, valued string
	long                  map[string]bool
}

var grepFlags = patternFlag{"e", "f", "ABCDdm", map[string]bool{"--regexp": false, "--file": true}}

var patternFlags = map[string]patternFlag{
	"grep":     grepFlags,
	"egrep":    grepFlags,
	"fgrep":    grepFlags,
	"git grep": {"e", "f", "ABCm", map[string]bool{"--file": true}},
	"rg":       {"e", "f", "ABCEMTgjmrt", map[string]bool{"--regexp": false, "--file": true}},
	"sed":      {"e", "f", "il", map[string]bool{"--expression": false, "--file": true}},
	"awk":      {"e", "f", "vF", map[string]bool{"--source": false, "--file": true}},
	"perl":     {pattern: "eE", valued: "iIMmFxCDV"},
	"ruby":     {pattern: "e", valued: "iIrFCEKxWT"},
}

// withoutPatternFlags is values with name's pattern flags and their inline
// patterns taken out, a script file kept as an operand since it's read, and
// whether any flag gave the pattern.
func withoutPatternFlags(name string, values []string) ([]string, bool) {
	spec, ok := patternFlags[name]
	if !ok {
		return values, false
	}
	var out []string
	given := false
	for i := 0; i < len(values); i++ {
		v := values[i]
		if v == "--" {
			return append(out, values[i:]...), given
		}
		long, value, attached := strings.Cut(v, "=")
		if isFile, ok := spec.long[long]; ok {
			given = true
			if !attached && i+1 < len(values) {
				i++
				value = values[i]
			}
			if isFile {
				out = append(out, value)
			}
			continue
		}
		value, isFile, found := spec.inCluster(v)
		if !found {
			out = append(out, v)
			continue
		}
		given = true
		if value == "" && i+1 < len(values) {
			i++
			value = values[i]
		}
		if isFile {
			out = append(out, value)
		}
	}
	return out, given
}

// inCluster finds a pattern or file letter in the short-option cluster v:
// the inline rest of v after it, "" when its value is the next word.
func (spec patternFlag) inCluster(v string) (value string, isFile, found bool) {
	if !strings.HasPrefix(v, "-") || strings.HasPrefix(v, "--") {
		return "", false, false
	}
	for j := 1; j < len(v); j++ {
		letter := v[j]
		isFile = strings.IndexByte(spec.file, letter) >= 0
		if isFile || strings.IndexByte(spec.pattern, letter) >= 0 {
			return v[j+1:], isFile, true
		}
		if strings.IndexByte(spec.valued, letter) >= 0 {
			break
		}
	}
	return "", false, false
}

// naming is each of words whose value is in ops, and what it names once the
// variables in it that the command set are read, with the word's own source:
// zsh takes no operator from a variable's value. A process substitution
// names no file, and its commands are checked on their own.
func (c *command) naming(words []Word, ops []string) []Word {
	var out []Word
	for _, w := range words {
		if !slices.Contains(ops, w.Value) || processSubstitution(w.Value) {
			continue
		}
		out = append(out, w)
		for _, v := range c.st.refValues(c.st.segs[c.st.at], w) {
			out = append(out, Word{Value: v, Raw: w.Raw, literal: wholeQuoted(w.Raw)})
		}
	}
	return out
}

// treeOperands are the operands command c reads whole when they name a
// directory: what a recursive search, a copy, or an mv takes in, and a zip's
// or a tar's files (a tar's after a -C are archived).
func (c *command) treeOperands() []string {
	args := c.values()
	if c.searchesTree() {
		return c.readOperands()
	}
	switch c.name {
	case "cp", "mv":
		return sources(args)
	case "rsync", "ditto":
		if ops, _, _, _ := rsyncArgs(c.args); len(ops) > 1 {
			return values(ops[:len(ops)-1])
		}
	case "zip":
		return nonOptions(args)
	case "tar":
		if creates(args) {
			return nonOptions(args)
		}
	}
	return nil
}

// archived are the paths a tar that creates an archive reads: each operand,
// from the -C before it, and each -C directory itself, in each directory the
// shell may be in.
func (c *command) archived() []string {
	if c.name != "tar" || !creates(c.values()) {
		return nil
	}
	var out []string
	for _, d := range c.st.may.ds {
		out = append(out, c.archivedFrom(d.cwd)...)
	}
	return out
}

// archivedFrom is archived for a tar run in base.
func (c *command) archivedFrom(base string) []string {
	var out []string
	named := false
	for _, w := range c.args {
		dir, attached := strings.CutPrefix(w.Value, "--directory=")
		if !attached {
			dir, attached = strings.CutPrefix(w.Value, "-C")
		}
		switch {
		case named || attached && dir != "":
			base, named = fsx.Abs(base, c.st.expand(dir)), false
			out = append(out, base)
		case w.Value == "--directory" || shortCluster(w.Value, "C") && strings.HasSuffix(w.Value, "C"):
			named = true
		case !strings.HasPrefix(w.Value, "-"):
			for _, v := range c.held(w) {
				out = append(out, fsx.Abs(base, c.st.expand(v)))
			}
		}
	}
	return out
}

// grepsTree is whether a grep with args searches directories, or a git grep
// searches outside the repo. grep takes -d recurse as well as -r.
func grepsTree(name string, args []string) bool {
	if name == "git" {
		sub, _, _ := classify.GitSubcommand(args)
		return sub == "grep" && slices.Contains(args, "--no-index")
	}
	return slices.ContainsFunc(args, func(v string) bool {
		return shortCluster(v, "rR") || strings.HasSuffix(v, "recursive") || strings.HasSuffix(v, "recurse")
	})
}

func (c *command) readOperands() []string { return readOperands(c.name, c.values()) }

// readOperands are the operands command name reads as files when run with
// values: none for a metadataOnly command or a git subcommand that prints
// none, and never a leading pattern unless a flag gave it. git show
// HEAD:.env names .env, and so does kit read git show HEAD:.env.
func readOperands(name string, values []string) []string {
	if name == "kit" && len(values) > 1 && values[0] == "read" && values[1] == "git" {
		name, values = "git", values[2:]
	}
	git := name == "git"
	if git {
		sub, args, _ := classify.GitSubcommand(values)
		if !gitReads[sub] {
			return nil
		}
		name, values = "git "+sub, args
	}
	values, given := withoutPatternFlags(name, values)
	ops := nonOptions(values)
	if git {
		for i, op := range ops {
			if _, path, ok := strings.Cut(op, ":"); ok {
				ops[i] = path
			}
		}
	}
	if metadataOnly[name] {
		return nil
	}
	if sent := attachedFiles[name]; sent != nil {
		return append(ops, sent(values)...)
	}
	// ln and mv read their sources: the key reached by a new name is read
	// under it later. Their target is only written.
	if name == "ln" || name == "mv" {
		return sources(values)
	}
	if given {
		return ops
	}
	return ops[min(patternFirst[name], len(ops)):]
}

// attachedFiles are the files a command reads that aren't words of their own,
// by its name.
var attachedFiles = map[string]func(values []string) []string{"curl": curlFiles, "wget": wgetFiles}

// curlSent and wgetSent are the short flags whose value names a file curl or
// wget sends or reads its URLs and options from.
var (
	curlSent = patternFlag{file: "KT", valued: "o" + curlValued}
	wgetSent = patternFlag{file: "i", valued: "aABDeIloOPQRtTUwX"}
)

// curlFiles are the files curl sends, past those that are words of their
// own: one attached to -T or -K, each {a,b} of it, which curl expands too,
// and what follows the first @ or =< in a word (-d @f, -d@f, -F name=@f,g,
// -F name=<f;headers=@g). A URL's user@host yields its host, which names no
// credential file.
func curlFiles(values []string) []string {
	var files []string
	for _, v := range values {
		if file, _, ok := curlSent.inCluster(v); ok {
			alts, _ := bashglob.Braces(file)
			files = append(files, alts...)
			continue
		}
		at := strings.IndexByte(v, '@')
		if from := strings.Index(v, "=<"); from >= 0 && (at < 0 || from < at) {
			at = from + 1
		}
		if at < 0 {
			continue
		}
		for part := range strings.FieldsFuncSeq(v[at+1:], func(r rune) bool { return r == ';' || r == ',' }) {
			_, file, named := strings.Cut(part, "=@")
			if !named {
				file = part
			}
			files = append(files, file)
		}
	}
	return files
}

// wgetFiles are the files wget sends or takes its URLs from, attached to
// their flag.
func wgetFiles(values []string) []string {
	var files []string
	for _, v := range values {
		if file, _, ok := wgetSent.inCluster(v); ok {
			files = append(files, file)
		}
		_, file, attached := strings.Cut(v, "=")
		if attached && slices.ContainsFunc([]string{"--post-file", "--body-file", "--input-file"}, func(long string) bool { return abbrevOf(v, long) }) {
			files = append(files, file)
		}
	}
	return files
}

// boolInt is 1 for true, 0 for false.
func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// sources are the operands cp, ln, or mv reads: all but the target, which is
// the last one unless -t or --target-directory names it. With no -t, a value
// GNU's -S takes is kept, since BSD's -S takes none.
func sources(args []string) []string {
	if specs := copiers["mv"]; targetDir(specs, args) != "" {
		return operandsPast(args, specs[0])
	}
	ops := nonOptions(args)
	if len(ops) > 1 {
		ops = ops[:len(ops)-1]
	}
	return ops
}
