package bashguard

import (
	"regexp"
	"slices"
	"strings"
)

// scriptOptions is how an interpreter reads the options before its script.
// The short ones are strings of letters: inline gives the code or module in
// its place, next takes a value, in the rest of the word or the next one, and
// rest takes one only from the rest of the word. loads are those of next and
// rest whose value is code the interpreter runs too, scripts give the script
// itself, and stdin runs what stdin holds as well. The long ones have no -- in
// front: joinedLong loads a value given after =, never the next word, plainLong
// takes none, and the others are the same as their short ones. inlineEnds is
// whether an inline option is the last one the interpreter reads.
type scriptOptions struct {
	inline, next, rest, loads, scripts, stdin                                      string
	inlineLong, nextLong, loadsLong, joinedLong, scriptsLong, stdinLong, plainLong []string
	inlineEnds                                                                     bool
}

// interpreterOptions are from each one's own help: python 3, perl 5, ruby,
// php, and node. perl's and ruby's -l and -0 take only digits, so the letters
// after those still count (-lane). An env file and a config file count as
// code, since node takes the options they hold, --import among them.
var interpreterOptions = map[string]scriptOptions{
	"python": {inline: "cm", next: "QWX", stdin: "i", nextLong: []string{"check-hash-based-pycs"}, inlineEnds: true},
	"perl":   {inline: "eE", next: "I", rest: "CDFimMVx", loads: "mM"},
	"ruby": {inline: "e", next: "CEIXr", rest: "FKTWix", loads: "r", plainLong: []string{"yjit"}, nextLong: strings.Fields(`backtrace-limit crash-report
		disable dump enable encoding external-encoding internal-encoding parser`)},
	"php": {inline: "BERr", next: "Scdtz", scripts: "Ff", scriptsLong: []string{"file", "process-file"}},
	"node": {inline: "ep", next: "Cr", loads: "r", stdin: "i", stdinLong: []string{"interactive"},
		plainLong:  []string{"experimental-strip-types"},
		inlineLong: strings.Fields(`-pe build-sea build-snapshot-config eval experimental-sea-config print run`),
		loadsLong: strings.Fields(`bench-reporter env-file env-file-if-exists experimental-loader import loader require
			snapshot-blob test-global-setup test-reporter vfs-load`),
		joinedLong: strings.Fields(`config-file experimental-config-file`),
		nextLong: strings.Fields(`allow-fs-read allow-fs-write bench-isolation bench-name-pattern bench-reporter-destination
			bench-samples bench-warmup conditions cpu-prof-dir cpu-prof-interval cpu-prof-name debug-port diagnostic-dir
			disable-proto disable-warning dns-result-order experimental-package-map experimental-test-isolation
			experimental-test-tag-filter heap-prof-dir heap-prof-interval heap-prof-name heapsnapshot-near-heap-limit
			heapsnapshot-signal icu-data-dir input-type inspect-port inspect-publish-uid localstorage-file
			max-http-header-size max-old-space-size-percentage network-family-autoselection-attempt-timeout openssl-config
			process-timeout redirect-warnings report-dir report-directory report-filename report-signal secure-heap
			secure-heap-min test-concurrency test-coverage-branches test-coverage-exclude test-coverage-functions
			test-coverage-include test-coverage-lines test-isolation test-name-pattern test-random-seed
			test-reporter-destination test-rerun-failures test-shard test-skip-pattern test-timeout title tls-cipher-list
			tls-keylog trace-event-categories trace-event-file-pattern trace-require-module unhandled-rejections
			use-largepages v8-pool-size watch-kill-signal watch-path`)},
}

// optionKind is what an option says about the words after it: nothing, that
// it gives the code itself, that it has a value, that its value is loaded as
// code or is the script, or, for one the guard doesn't know, that it may have a
// value.
type optionKind int

const (
	plainOption optionKind = iota
	inlineOption
	valueOption
	loadOption
	scriptOption
	unknownOption
)

// read is the kind of option w, and the value w itself holds. An option of a
// kind that has a value and holds none takes the next word.
func (o scriptOptions) read(w string) (kind optionKind, value string) {
	name, value, joined := strings.Cut(strings.TrimPrefix(w, "--"), "=")
	name = strings.ReplaceAll(name, "_", "-") // node reads --env_file as --env-file
	switch {
	case slices.Contains(o.inlineLong, name):
		return inlineOption, value
	case !strings.HasPrefix(w, "--"):
		return o.readShort(w)
	case slices.Contains(o.loadsLong, name), joined && slices.Contains(o.joinedLong, name):
		return loadOption, value
	case slices.Contains(o.scriptsLong, name):
		return scriptOption, value
	case joined, slices.Contains(o.plainLong, name):
		return plainOption, ""
	case slices.Contains(o.nextLong, name):
		return valueOption, ""
	}
	return unknownOption, ""
}

// readShort is read for a cluster of short options. A letter in no list takes
// no value.
func (o scriptOptions) readShort(w string) (optionKind, string) {
	for i := 1; i < len(w); i++ {
		has := func(letters string) bool { return strings.IndexByte(letters, w[i]) >= 0 }
		value := w[i+1:]
		switch {
		case has(o.inline):
			return inlineOption, value
		case has(o.scripts):
			return scriptOption, value
		case has(o.loads) && (value != "" || has(o.next)):
			return loadOption, value
		case has(o.next) && value == "":
			return valueOption, ""
		case has(o.next), has(o.rest), w[i] == ':':
			return plainOption, ""
		}
	}
	return plainOption, ""
}

// readsStdin is whether w has the interpreter run what its stdin holds beside
// any code or script it's given.
func (o scriptOptions) readsStdin(w string) bool {
	if name, long := strings.CutPrefix(w, "--"); long {
		return slices.Contains(o.stdinLong, name)
	}
	at := strings.IndexAny(w, o.stdin)
	return at > 0 && !strings.ContainsAny(w[:at], o.inline+o.next+o.rest+o.scripts)
}

// stdinFiles name an interpreter's own stdin.
var stdinFiles = nameSet("/dev/stdin", "/dev/fd/0", "/proc/self/fd/0")

// startFiles are the files bash reads as it starts, given with --rcfile or
// --init-file.
func (c *command) startFiles() []string {
	var out []string
	for i, w := range c.args {
		if i > 0 && runsC(c.name) && (c.args[i-1].Value == "--rcfile" || c.args[i-1].Value == "--init-file") {
			out = append(out, w.Raw)
		}
	}
	return out
}

// codeSources is where an interpreter's code comes from: files, each as the
// source of the word naming it, and its stdin.
type codeSources struct {
	files []string
	stdin bool
}

var (
	// fileURL opens a URL that names a file, and dataURL one that holds code,
	// each as its source may quote it.
	fileURL = regexp.MustCompile(`(?i)^["']?file:["']?(//)?["']?`)
	dataURL = regexp.MustCompile(`(?i)^["']?data:`)
)

// add counts word, a file's name or its URL, as a source.
func (s *codeSources) add(word string) {
	word = fileURL.ReplaceAllString(word, "")
	if stdinFiles[unquote(word)] {
		s.stdin = true
		return
	}
	s.files = append(s.files, word)
}

// addOption counts value, what an option of kind names, when that is code.
func (s *codeSources) addOption(kind optionKind, value string) {
	if value != "" && (kind == loadOption || kind == scriptOption) {
		s.add(value)
	}
}

// fetchesURL is whether file is a data: URL whose code a fetcher prints.
func (st *state) fetchesURL(file string) bool {
	found := false
	if dataURL.MatchString(file) {
		eachSubstitution(file, func(call string) string {
			found = found || st.runsFetcher("x="+call)
			return ""
		})
	}
	return found
}

// addScript counts the script that rest, the words after the options, names:
// its first word, or stdin.
func (s *codeSources) addScript(rest []Word) {
	if len(rest) == 0 || rest[0].Value == "-" {
		s.stdin = true
		return
	}
	s.add(rest[0].Raw)
}

// spot is a place in an interpreter's arguments where it looks for an option
// or its script. After an inline or a script option, no word is the script.
type spot struct {
	at     int
	inline bool
}

// sources is what c, an interpreter or source, runs, and what it may run
// besides: an option the guard doesn't know may take the next word as its
// value, which moves the script. Any other command runs none.
func (c *command) sources() (sure, maybe codeSources) {
	if !interprets(c.name) && !isSource(c.name) {
		return sure, maybe
	}
	if runsC(c.name) {
		if wrap, at := shellMode(c.values()); at >= 0 {
			sure.add(c.args[at].Raw)
		} else {
			sure.stdin = !wrap
		}
		return sure, maybe
	}
	name := c.name
	if strings.HasPrefix(name, "python") {
		name = "python"
	}
	options := interpreterOptions[name]
	doubts := options.walk(c.args, spot{}, map[spot]bool{}, &sure)
	seen := map[spot]bool{}
	for len(doubts) > 0 {
		last := len(doubts) - 1
		doubts = append(doubts[:last], options.walk(c.args, doubts[last], seen, &maybe)...)
	}
	sure.stdin = sure.stdin || c.name == "su"
	return sure, maybe
}

// take reads the option at args[at] and its value, which may be the next word,
// and returns where the words after them start.
func (o scriptOptions) take(args []Word, at int) (kind optionKind, value string, after int) {
	kind, value = o.read(args[at].Value)
	after = at + 1
	if kind == plainOption || kind == unknownOption || value != "" || after == len(args) {
		return kind, value, after
	}
	if kind == inlineOption && strings.HasPrefix(args[after].Value, "-") {
		return kind, "", after // node -p -r x reads -r as an option
	}
	return kind, args[after].Raw, after + 1
}

// walk reads args from s to the script, adds what they run to found, and
// returns the spots where reading goes on if an unknown option took the word
// after it. It stops at a spot in seen, which keeps a long command linear.
func (o scriptOptions) walk(args []Word, s spot, seen map[spot]bool, found *codeSources) (doubts []spot) {
	for s.at < len(args) && strings.HasPrefix(args[s.at].Value, "-") && args[s.at].Value != "-" {
		if seen[s] {
			return doubts
		}
		seen[s] = true
		if args[s.at].Value == "--" {
			s.at++
			break
		}
		found.stdin = found.stdin || o.readsStdin(args[s.at].Value)
		kind, value, after := o.take(args, s.at)
		found.addOption(kind, value)
		if kind == unknownOption && after < len(args) {
			doubts = append(doubts, spot{after + 1, s.inline})
		}
		if kind == inlineOption && o.inlineEnds {
			return doubts
		}
		s.inline = s.inline || kind == inlineOption || kind == scriptOption
		s.at = after
	}
	if !s.inline {
		found.addScript(args[s.at:])
	}
	return doubts
}
