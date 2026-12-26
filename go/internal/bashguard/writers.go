package bashguard

import (
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/bashglob"
)

// writers finds the files a command writes in place or as its output, by its
// name and from its args. A command that puts its sources in a last operand
// is in copiers instead.
var writers = map[string]func(args []string) []string{
	"tee":      nonOptions,
	"sponge":   nonOptions,
	"truncate": func(args []string) []string { return operandsPast(args, truncateOptions) },
	"ed":       func(args []string) []string { return operandsPast(args, edOptions) },
	"ex":       vimFiles,
	"vi":       vimFiles,
	"vim":      vimFiles,
	"nvim":     vimFiles,
	"patch":    patchFiles,
	"sort":     func(args []string) []string { return optionValues(args, sortOptions, "-o", "--output") },
	"sd":       func(args []string) []string { return past(nonOptions(args), 2) },
	"sed":      func(args []string) []string { return editedBy("sed", args, sedFiles) },
	"perl":     func(args []string) []string { return editedBy("perl", args, scriptFiles("perl")) },
	"ruby":     func(args []string) []string { return editedBy("ruby", args, scriptFiles("ruby")) },
	"awk":      awkFiles,
	"yq":       yqFiles,
}

// The options of each writer that take a value.
var (
	truncateOptions = wrapperSpec{values: []string{"-s", "-r", "--size", "--reference"}}
	edOptions       = wrapperSpec{values: []string{"-p", "--prompt"}}
	sortOptions     = wrapperSpec{values: []string{"-k", "-o", "-S", "-t", "-T", "--key", "--output", "--buffer-size", "--field-separator", "--temporary-directory"}}
	patchOptions    = wrapperSpec{values: []string{"-B", "-d", "-D", "-F", "-g", "-i", "-o", "-p", "-r", "-V", "-x", "-Y", "-z",
		"--basename-prefix", "--debug", "--directory", "--fuzz", "--get", "--ifdef", "--input", "--output", "--prefix", "--quoting-style",
		"--read-only", "--reject-file", "--reject-format", "--strip", "--suffix", "--version-control"}, flags: []string{"--version"}}
	vimOptions = wrapperSpec{values: []string{"-c", "-S", "-u", "-U", "-i", "-T", "-t", "-W", "--cmd"}}
)

// gnuCopy is how GNU's cp, mv, and ln read their options. BSD's take no
// value, and -S there is a flag.
var gnuCopy = wrapperSpec{values: []string{"-S", "-t", "--suffix", "--target-directory"}}

// copiers write each source under its own name in a directory, or one
// source to the last operand (copyTargets). Each is GNU's reading of the
// options and then BSD's, where the two differ.
var copiers = map[string][]wrapperSpec{
	"cp": {gnuCopy, {}},
	"mv": {gnuCopy, {}},
	"install": {
		{values: []string{"-g", "-m", "-o", "-S", "-t", "--group", "--mode", "--owner", "--strip-program", "--suffix", "--target-directory"}, flags: []string{"--strip"}},
		{values: []string{"-B", "-D", "-f", "-g", "-h", "-l", "-M", "-m", "-N", "-o", "-T"}},
	},
	"rsync": {{values: rsyncValues, flags: rsyncFlags}},
}

// rsyncValues are rsync's options that take a value, openrsync's included,
// and rsyncFlags the ones that take none though a longer one here does.
var (
	rsyncValues = []string{
		"-@", "-B", "-e", "-f", "-M", "-T", "--address", "--backup-dir", "--block-size", "--bwlimit",
		"--cc", "--checksum-choice", "--checksum-seed", "--chmod", "--chown", "--compare-dest",
		"--compress-choice", "--compress-level", "--compress-threads", "--config", "--confine-root",
		"--contimeout", "--copy-as", "--copy-dest", "--debug", "--dparam", "--early-input", "--exclude",
		"--exclude-from", "--files-from", "--filter", "--groupmap", "--iconv", "--include",
		"--include-from", "--info", "--link-dest", "--log-file", "--log-file-format", "--log-format",
		"--max-alloc", "--max-delete", "--max-size", "--min-size", "--modify-window", "--nice",
		"--only-write-batch", "--out-format", "--outbuf", "--partial-dir", "--password-file", "--port",
		"--protocol", "--read-batch", "--remote-option", "--rsh", "--rsync-path", "--skip-compress",
		"--sockopts", "--stderr", "--stop-after", "--stop-at", "--suffix", "--temp-dir", "--time-limit",
		"--timeout", "--usermap", "--write-batch", "--zc", "--zl", "--zt",
	}
	rsyncFlags = []string{"--backup", "--checksum", "--compress", "--group", "--partial"}
)

// past is ops without its first n.
func past(ops []string, n int) []string { return ops[min(n, len(ops)):] }

// operandsPast is args' operands without the values of the options spec
// lists.
func operandsPast(args []string, spec wrapperSpec) []string {
	var ops []string
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--":
			return append(ops, args[i+1:]...)
		case !strings.HasPrefix(a, "-") || a == "-":
			ops = append(ops, a)
		case takesNextWord(spec, a):
			i++
		}
	}
	return ops
}

// optionValues is each value args give the option short or long, one of
// those spec lists.
func optionValues(args []string, spec wrapperSpec, short, long string) []string {
	var out []string
	for i := 0; i < len(args) && args[i] != "--"; i++ {
		a := args[i]
		next := takesNextWord(spec, a)
		value, named := attachedValue(a, spec, short, long)
		if next {
			i++
		}
		switch {
		case named && !next:
			out = append(out, value)
		case named && i < len(args):
			out = append(out, args[i])
		}
	}
	return out
}

// attachedValue is what option word a gives short or long in the same word,
// "" when the value is the next one; named is whether a is that option.
func attachedValue(a string, spec wrapperSpec, short, long string) (value string, named bool) {
	if strings.HasPrefix(a, "--") {
		_, value, _ := strings.Cut(a, "=")
		return value, abbrevOf(a, long)
	}
	if !strings.HasPrefix(a, "-") {
		return "", false
	}
	for i := 1; i < len(a); i++ {
		if opt := "-" + a[i:i+1]; spec.takes(opt) {
			return a[i+1:], opt == short
		}
	}
	return "", false
}

// editedBy is files' answer when name, run with args, edits in place.
func editedBy(name string, args []string, files func([]string) []string) []string {
	if !inPlace(name, args) {
		return nil
	}
	return files(args)
}

// scriptFiles is the operands of name past its script, given by a flag or
// first.
func scriptFiles(name string) func(args []string) []string {
	return func(args []string) []string {
		rest, given := withoutPatternFlags(name, args)
		if given {
			return nonOptions(rest)
		}
		return past(nonOptions(rest), 1)
	}
}

// awkFiles is the files a gawk -i inplace edits.
func awkFiles(args []string) []string {
	at, width := awkInPlace(args)
	if width == 0 {
		return nil
	}
	return scriptFiles("awk")(slices.Concat(args[:at], args[at+width:]))
}

// awkInPlace is where args load gawk's inplace extension, and in how many
// words, 0 when they don't.
func awkInPlace(args []string) (at, width int) {
	for i, v := range args {
		switch {
		case v == "-iinplace" || v == "--include=inplace":
			return i, 1
		case (v == "-i" || v == "--include") && i+1 < len(args) && args[i+1] == "inplace":
			return i, 2
		}
	}
	return 0, 0
}

// yqFiles is the files a yq -i edits: its operands past the expression, and
// past eval or eval-all before that.
func yqFiles(args []string) []string {
	if !slices.ContainsFunc(args, writeFlags["yq"]) {
		return nil
	}
	ops := nonOptions(args)
	if len(ops) > 0 && slices.Contains([]string{"e", "eval", "ea", "eval-all"}, ops[0]) {
		ops = ops[1:]
	}
	if slices.ContainsFunc(args, func(v string) bool { return abbrevOf(v, "--expression") || abbrevOf(v, "--from-file") }) {
		return ops
	}
	return past(ops, 1)
}

// patchFiles is the file patch changes, its first operand, its -o file, and
// its -r file of rejects. unnamed.patch checks the ones its diff names.
func patchFiles(args []string) []string {
	ops := operandsPast(args, patchOptions)
	return slices.Concat(optionValues(args, patchOptions, "-o", "--output"), optionValues(args, patchOptions, "-r", "--reject-file"), ops[:min(1, len(ops))])
}

// patches is whether some call in segs is a patch.
func patches(segs []Segment) bool {
	return slices.ContainsFunc(segs, func(seg Segment) bool { return runsAny(seg.Calls, nameSet("patch")) })
}

// vimFiles is the files an ex or vim opens. A + word is a command.
func vimFiles(args []string) []string {
	return slices.DeleteFunc(operandsPast(args, vimOptions), func(op string) bool { return strings.HasPrefix(op, "+") })
}

// globbed is each file on disk path's wildcards match, its {a,b}
// alternatives read first, and each alternative with no wildcard.
func globbed(alts []string) []string {
	var out []string
	for _, alt := range alts {
		if !strings.ContainsAny(alt, "*?[") {
			out = append(out, alt)
			continue
		}
		// Go spells the shell's [!x] as [^x].
		hits, _ := filepath.Glob(strings.ReplaceAll(alt, "[!", "[^"))
		out = append(out, hits...)
	}
	return out
}

// longList is whether an unquoted word or redirect target of seg holds more
// {a,b} alternatives than bashglob.Braces reads.
func longList(seg Segment) bool {
	return slices.ContainsFunc(seg.Calls, func(call Call) bool {
		words := slices.Clone(call.Words)
		for _, r := range call.Redirs {
			words = append(words, r.Target)
		}
		return slices.ContainsFunc(words, func(w Word) bool {
			if w.literal || !strings.Contains(w.Value, "{") {
				return false
			}
			_, ok := bashglob.Braces(w.Value)
			return !ok
		})
	})
}

var (
	// diffHeader is a line of a diff that names a file, past the spaces or
	// dashes a mail may put before it.
	diffHeader = regexp.MustCompile(`(?m)^[ \t]*(?:- )*(?:--- |\+\+\+ |\*\*\* |Index: |(?:rename|copy) (?:from|to) |diff (--git) )[ \t]*([^\r\n]+)`)
	// encodedMail opens a mail whose diff isn't plain text.
	encodedMail = regexp.MustCompile(`(?im)^content-transfer-encoding:[ \t]*(?:base64|quoted-printable)`)
	slashes     = regexp.MustCompile(`/+`)
)

// diffFiles is each file name the headers of a diff hold, none for a diff with no
// header or in an encoded mail.
func diffFiles(text string) []string {
	if encodedMail.MatchString(text) {
		return nil
	}
	var out []string
	for _, m := range diffHeader.FindAllStringSubmatch(text, -1) {
		if m[1] != "" {
			out = append(out, gitNames(m[2])...)
			continue
		}
		out = append(out, headerNames(m[2])...)
	}
	return unique(out)
}

// gitNames is the names in the rest of a diff --git line: the same one twice
// but for its first part, unless header lines after it name both.
func gitNames(rest string) []string {
	if strings.Contains(rest, `"`) {
		return quotedNames(rest)
	}
	if mid := len(rest) / 2; rest[mid] == ' ' {
		return []string{rest[:mid], rest[mid+1:]}
	}
	return strings.Fields(rest)
}

// quotedNames is each name in rest, which git quotes as C does.
func quotedNames(rest string) []string {
	var out []string
	for rest = strings.TrimSpace(rest); rest != ""; rest = strings.TrimSpace(rest) {
		quoted, err := strconv.QuotedPrefix(rest)
		if err != nil {
			name, after, _ := strings.Cut(rest, " ")
			out, rest = append(out, name), after
			continue
		}
		// An escape Go doesn't know leaves the name as written.
		name, err := strconv.Unquote(quoted)
		if err != nil {
			name = strings.Trim(quoted, `"`)
		}
		out, rest = append(out, name), rest[len(quoted):]
	}
	return out
}

// headerNames is the names a header line's rest may give: up to its tab, which
// a date follows, and with no tab, up to its first space too.
func headerNames(rest string) []string {
	if strings.HasPrefix(rest, `"`) {
		return quotedNames(rest)[:1]
	}
	name, _, dated := strings.Cut(rest, "\t")
	name = strings.TrimSpace(name)
	if first, _, spaced := strings.Cut(name, " "); spaced && !dated {
		return []string{name, first}
	}
	return []string{name}
}

// stripped is name with n leading parts dropped, or its last part when it has
// no more than n. Below zero, it's each name that dropping some leaves.
func stripped(name string, n int) []string {
	parts := slashes.Split(name, -1)
	if n >= 0 {
		return []string{path.Join(parts[min(n, len(parts)-1):]...)}
	}
	out := []string{name}
	for i := range parts {
		out = append(out, path.Join(parts[i:]...))
	}
	return out
}
