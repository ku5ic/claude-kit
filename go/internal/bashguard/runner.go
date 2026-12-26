package bashguard

import (
	"cmp"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/layout"
	"github.com/ku5ic/claude-kit/go/internal/pkgcheck"
)

// runner is a command that fetches a package and runs it.
type runner struct {
	name, verb   string              // verb is the words after name, "" for none
	manager      string              // whose registry has the package
	local        bool                // it runs a local install first
	packageFlags []string            // flags that name the package apart from the command
	withFlags    []string            // flags that add a package beside the command's own
	runsLocal    bool                // its operand is the project's own command, not a package
	starter      func(string) string // the package its operand stands for, nil for the operand itself
}

var npmPackageFlags = []string{"-p", "--package"}

var runners = []runner{
	{name: "npx", manager: "npm", local: true, packageFlags: npmPackageFlags},
	{name: "npm", verb: "exec", manager: "npm", local: true, packageFlags: npmPackageFlags},
	{name: "npm", verb: "x", manager: "npm", local: true, packageFlags: npmPackageFlags},
	{name: "npm", verb: "init", manager: "npm", local: true, starter: prefixed},
	{name: "npm", verb: "create", manager: "npm", local: true, starter: prefixed},
	{name: "npm", verb: "innit", manager: "npm", local: true, starter: prefixed},
	{name: "bunx", manager: "bun", local: true, packageFlags: npmPackageFlags},
	{name: "bun", verb: "x", manager: "bun", local: true, packageFlags: npmPackageFlags},
	{name: "bun", verb: "create", manager: "bun", local: true, starter: prefixed},
	{name: "bun", verb: "c", manager: "bun", local: true, starter: prefixed},
	{name: "pnpx", manager: "pnpm", packageFlags: []string{"--package"}},
	{name: "pnx", manager: "pnpm", packageFlags: []string{"--package"}},
	{name: "pnpm", verb: "dlx", manager: "pnpm", packageFlags: []string{"--package"}},
	{name: "pn", verb: "dlx", manager: "pnpm", packageFlags: []string{"--package"}},
	{name: "pnpm", verb: "create", manager: "pnpm", starter: prefixedOnce},
	{name: "pn", verb: "create", manager: "pnpm", starter: prefixedOnce},
	{name: "yarn", verb: "dlx", manager: "yarn", packageFlags: npmPackageFlags},
	{name: "yarn", verb: "create", manager: "yarn", packageFlags: npmPackageFlags, starter: prefixedOnce},
	{name: "uvx", manager: "uv", packageFlags: []string{"--from"}, withFlags: []string{"-w", "--with"}},
	{name: "uv", verb: "tool run", manager: "uv", packageFlags: []string{"--from"}, withFlags: []string{"-w", "--with"}},
	{name: "uv", verb: "run", manager: "uv", withFlags: []string{"-w", "--with"}, runsLocal: true},
	{name: "pipx", verb: "run", manager: "pip", packageFlags: []string{"--spec"}},
}

var (
	// scopeAlone is a scope with no package, and its version.
	scopeAlone = regexp.MustCompile(`^(@[^/@]+)(@.*)?$`)
	// starterStem is what goes before a package's own name, and hasCreate a
	// name that starts with create.
	starterStem = regexp.MustCompile(`^(@[^/]+/)?`)
	hasCreate   = regexp.MustCompile(`^(@[^/]+/)?create(-|@|$)`)
)

// prefixed is the package npm init name runs: create-<name>, or
// @scope/create for a scope alone. A path, a URL, or a repository stays as
// it's written.
func prefixed(name string) string {
	switch {
	case strings.Contains(name, ":") || strings.Contains(name, "/") && !strings.HasPrefix(name, "@"):
		return name
	case scopeAlone.MatchString(name):
		return scopeAlone.ReplaceAllString(name, "$1/create$2")
	}
	return starterStem.ReplaceAllString(name, "${1}create-")
}

// prefixedOnce is prefixed for pnpm and yarn, which add no second create-.
func prefixedOnce(name string) string {
	if hasCreate.MatchString(name) {
		return name
	}
	return prefixed(name)
}

// fetchesPackage asks before a runner fetches a package the project doesn't
// install, and blocks one its registry says doesn't exist.
func (c *command) fetchesPackage() error {
	for _, r := range runners {
		valueFlags, registryFlags := c.st.cfg.PackageLookups.Flags(r.manager)
		valueFlags = append(valueFlags, registryFlags...)
		rest, ok := r.after(c.name, c.values(), valueFlags)
		if !ok {
			continue
		}
		var fetched, lookup []string
		for _, pkg := range r.pkgs(rest, valueFlags) {
			name := pkgcheck.Bare(pkg)
			switch {
			case strings.HasPrefix(pkg, ".") || strings.HasPrefix(pkg, "/"):
				continue
			case r.local && name == pkg && c.installs(name):
				continue
			case name != "":
				lookup = append(lookup, pkg)
			}
			fetched = append(fetched, pkg)
		}
		if len(fetched) == 0 {
			return nil
		}
		if len(lookup) > 0 && !hasFlag(rest, registryFlags) && !c.st.h.RuleDisabled("pkg-missing") {
			lookups := pkgcheck.NewLookups(c.st.cfg.PackageLookups, c.st.cwd, cmp.Or(fsx.RepoRoot(c.st.cwd), c.st.cwd))
			lookups.CacheDir = c.st.h.Paths.CacheDir()
			if p := lookups.FirstMissing(r.manager, lookup); p != "" {
				return c.block(p+" isn't on its registry\n"+layout.KV("do", "check the name before running it"), "pkg-missing")
			}
		}
		c.st.ask("this fetches and runs "+strings.Join(fetched, ", ")+", which the project doesn't install; confirm the package", "runner-fetch")
		return nil
	}
	return nil
}

// after is the words after r's name and verb in a call named name with
// words, past the options before the verb and their values. ok is false
// when the call isn't r.
func (r runner) after(name string, words, valueFlags []string) (rest []string, ok bool) {
	if name != r.name {
		return nil, false
	}
	verb := strings.Fields(r.verb)
	i := 0
	for len(verb) > 0 && i < len(words) && strings.HasPrefix(words[i], "-") {
		if slices.Contains(valueFlags, words[i]) {
			i++
		}
		i++
	}
	words = words[min(i, len(words)):]
	if len(words) < len(verb) || !slices.Equal(words[:len(verb)], verb) {
		return nil, false
	}
	return words[len(verb):], true
}

// fetched is the packages a runner's words name: named by a package flag or
// the operand, and with by a with flag.
type fetched struct{ named, with []string }

// take adds value to f when flag is one of r's that names a package.
func (r runner) take(f *fetched, flag, value string) bool {
	switch {
	case slices.Contains(r.packageFlags, flag):
		f.named = append(f.named, value)
	case slices.Contains(r.withFlags, flag):
		f.with = append(f.with, requirements(value)...)
	default:
		return false
	}
	return true
}

// pkgs are the packages rest fetches: each package flag's value up to the
// first operand, else that operand unless r runs the project's own, plus
// what each with flag's value lists. Words after the operand go to the
// command run.
func (r runner) pkgs(rest, valueFlags []string) []string {
	var got fetched
	unlisted := false // the last flag isn't a known one, so the next word may be its value
	for i := 0; i < len(rest); i++ {
		w := rest[i]
		f, v, joined := r.flagValue(w)
		if joined && r.take(&got, f, v) {
			continue
		}
		switch {
		case i+1 < len(rest) && r.take(&got, f, rest[i+1]), slices.Contains(valueFlags, w):
			i++
			continue
		case w == "--" && i+1 < len(rest):
			w = rest[i+1]
		case strings.HasPrefix(w, "-"):
			unlisted = strings.HasPrefix(w, "--") && !joined
			continue
		case r.runsLocal && unlisted:
			unlisted = false
			continue
		}
		if len(got.named) == 0 && !r.runsLocal {
			if r.starter != nil {
				w = r.starter(w)
			}
			got.named = append(got.named, w)
		}
		break
	}
	return append(got.named, got.with...)
}

// flagValue is the flag in w and the value w holds beside it, as in
// --with=rich, or -wrich for uv's short with flag, which may also end or
// sit in a cluster of flags that take none, as in -qw. ok is false when the
// value is the next word.
func (r runner) flagValue(w string) (flag, value string, ok bool) {
	if m := shortWith.FindStringSubmatch(w); m != nil && r.withFlags != nil {
		return "-w", strings.TrimPrefix(m[1], "="), m[1] != ""
	}
	return strings.Cut(w, "=")
}

// shortWith is uv's -w after any of its short flags that take no value.
var shortWith = regexp.MustCompile(`^-[mnqsvUV]*w(.*)$`)

// requirements is each package in list, uv's comma-separated form. A comma
// inside brackets, or before a version's operator, belongs to one package.
func requirements(list string) []string {
	var out []string
	start, depth := 0, 0
	for i, r := range list {
		switch r {
		case '[':
			depth++
		case ']':
			depth--
		case ',':
			if next := strings.TrimLeft(list[i+1:], " "); depth == 0 && next != "" && !strings.ContainsAny(next[:1], "<>=!~") {
				out = append(out, strings.TrimSpace(list[start:i]))
				start = i + 1
			}
		}
	}
	return append(out, strings.TrimSpace(list[start:]))
}

// adder is a command that adds a package from a registry package_lookups
// doesn't cover: its name, the words before the package (* for any one word,
// a|b for either), its options that take a value, the option whose value is a
// file listing the packages, short and long, and the operands that name a file
// of the project's own.
type adder struct {
	name, verb string
	options    wrapperSpec
	list       [2]string
	own        *regexp.Regexp
}

// options are listed only for a tool that also installs with no package named,
// or one with an own. Any other needs a package, so a value never decides.
var adders = []adder{
	{name: "dotnet", verb: "add package"},
	{name: "dotnet", verb: "add * package"},
	{name: "dotnet", verb: "package add"},
	{name: "dotnet", verb: "tool install"},
	{name: "dotnet", verb: "new install|--install|-i", own: ownPath,
		options: wrapperSpec{values: []string{"--add-source", "--nuget-source", "-v", "--verbosity"}, whole: true}},
	{name: "dart", verb: "pub add"},
	{name: "dart", verb: "pub global activate", options: activateOptions, own: ownPath},
	{name: "dart", verb: "install", options: activateOptions, own: ownPath},
	{name: "flutter", verb: "pub|packages add"},
	{name: "flutter", verb: "pub|packages pub add"},
	{name: "flutter", verb: "pub|packages global activate", options: activateOptions, own: ownPath},
	{name: "flutter", verb: "pub|packages pub global activate", options: activateOptions, own: ownPath},
	{name: "deno", verb: "add"},
	{name: "deno", verb: "install|i", list: [2]string{"-e", "--entrypoint"}, own: ownPath,
		options: wrapperSpec{values: []string{"-c", "--config", "--cert", "--import-map", "-L", "--log-level", "--os", "--arch", "-n", "--name",
			"--root", "-e", "--entrypoint"}, whole: true}},
	{name: "nuget", verb: "install", options: nugetOptions, own: regexp.MustCompile(`(?i)(^|[/\\])packages\.(.+\.)?config$`)},
	{name: "conda", verb: "install|create", list: [2]string{"-f", "--file"},
		options: wrapperSpec{values: []string{"-n", "--name", "-p", "--prefix", "-c", "--channel", "--revision", "--repodata-fn", "--experimental",
			"--exclude-newer", "--shortcuts-only", "--console", "--environment-specifier", "--env-spec", "--format", "--solver", "--clone",
			"--platform", "--subdir", "-f", "--file"}, flags: []string{"--shortcuts"}}},
	{name: "pixi", verb: "add|a"},
	{name: "pixi", verb: "global|g install|i|add|a"},
	{name: "luarocks", verb: "install|build", options: luarocksOptions, own: regexp.MustCompile(`^[^:]*\.rockspec$`)},
	{name: "swift", verb: "package add-dependency"},
}

var (
	activateOptions = wrapperSpec{values: []string{"-s", "--source", "-x", "--executable", "-u", "--hosted-url", "--git-path", "--git-ref"}}
	// nugetOptions are as longOptions spells them.
	nugetOptions = wrapperSpec{values: []string{"--configfile", "--dependencyversion", "--fallbacksource", "--framework", "--outputdirectory",
		"--packagesavemode", "--solutiondirectory", "--source", "--verbosity", "--version"}}
	luarocksOptions = wrapperSpec{values: []string{"--server", "--only-server", "--only-sources", "--namespace", "--lua-dir", "--lua-version", "--tree",
		"--timeout", "--project-tree", "--branch"}}
	// ownPath is a path in the project, which no package's name looks like.
	ownPath = regexp.MustCompile(`^\.{0,2}/|^\.{1,2}$`)
	// streamed is a path that reads what another command prints.
	streamed = regexp.MustCompile(`^/(dev/(stdin$|fd/)|proc/self/fd/)`)
)

// addsUnchecked asks before an adder adds a package.
func (c *command) addsUnchecked() error {
	name, words := strings.TrimSuffix(c.name, ".exe"), c.values()
	// The runner's words land after these, unless a mark or a script holds them.
	if c.st.partial && !c.st.script && !slices.ContainsFunc(words, c.st.marked) {
		words = append(words, laterWord)
	}
	for _, a := range adders {
		if a.name != name {
			continue
		}
		if rest, ok := pastVerb(words, strings.Fields(a.verb)); ok && c.adds(a, rest) {
			c.st.askPackageAdd()
			return nil
		}
	}
	return nil
}

// pastVerb is the words after verb, past the options before each of verb's
// words. A word after an option is its value unless it's the verb word due.
func pastVerb(words, verb []string) (rest []string, ok bool) {
	for _, want := range verb {
		is := func(w string) bool {
			return want == "*" || slices.ContainsFunc(strings.Split(want, "|"), func(v string) bool { return strings.EqualFold(w, v) })
		}
		for len(words) > 0 && strings.HasPrefix(words[0], "-") && (want == "*" || !is(words[0])) {
			words = words[1:]
			if len(words) > 1 && !strings.HasPrefix(words[0], "-") && !is(words[0]) {
				words = words[1:]
			}
		}
		if len(words) == 0 || !is(words[0]) {
			return nil, false
		}
		words = words[1:]
	}
	return words, true
}

// laterWord stands for the words a runner puts after a command's own.
const laterWord = "\x00"

// adds is whether rest, the words after a's verb, name a package: an operand,
// or a list of them the project doesn't hold.
func (c *command) adds(a adder, rest []string) bool {
	if a.name == "nuget" {
		rest = longOptions(rest)
	}
	from, single := c.st.feeder()
	if slices.ContainsFunc(optionValues(rest, a.options, a.list[0], a.list[1]), func(file string) bool {
		return remote(file) || streamed.MatchString(file) || file == laterWord && from.name == ""
	}) {
		return true
	}
	ops := operandsPast(rest, a.options)
	if slices.Contains(rest, laterWord) && !single {
		ops = append(ops, laterWord) // an option takes only the first
	}
	return slices.ContainsFunc(ops, func(op string) bool {
		if a.own == nil || streamed.MatchString(op) {
			return true
		}
		finder := from
		if op != laterWord && !slices.Contains(c.st.marks, op) {
			finder = c.st.finderHeld(op)
		}
		return !a.own.MatchString(op) && !finder.findsOnly(a.own)
	})
}

// longOptions is words with each of nuget's options, which it takes in any
// letter case and by any prefix, spelled as a long one.
func longOptions(words []string) []string {
	out := slices.Clone(words)
	for i, w := range out {
		if name, ok := strings.CutPrefix(w, "-"); ok {
			out[i] = "--" + strings.ToLower(name)
		}
	}
	return out
}

// feeder is the find or fd whose files the command that runs this one gives
// it, no name when something else may give the words. single is whether each run
// gets one.
func (st *state) feeder() (from command, single bool) {
	if st.outer == nil {
		return command{}, false
	}
	seg := st.outer.segs[st.outer.at]
	calls := make([]command, 0, len(seg.Calls))
	for _, call := range seg.Calls {
		calls = append(calls, staged{Call: call}.command())
	}
	runs := func(c command) bool { return len(runsOf(c.name, c.args)) > 0 }
	at := slices.IndexFunc(calls, runs)
	if at < 0 || slices.ContainsFunc(calls[at+1:], runs) {
		return command{}, false
	}
	runner := calls[at]
	spans := runsOf(runner.name, runner.args)
	options := spans[0].options
	switch {
	case len(spans) > 1:
		return command{}, false
	case runner.name == "xargs":
		args := values(options)
		single = slices.Equal(optionValues(args, xargsOptions, "-n", "--max-args"), []string{"1"})
		fed := seg.Calls[at]
		if at != 1 || seg.sides != len(calls) || len(fed.Inputs)+len(fed.Heredocs) > 0 || len(optionValues(args, xargsOptions, "-a", "--arg-file")) > 0 {
			return command{}, single
		}
		return calls[0].printsPaths(), single
	case runner.name == "find":
		runner.args = options[:len(options)-1]
	default:
		runner.args = fdOwn(runner.args)
		single = !strings.HasSuffix(options[len(options)-1].Value, "X") && options[len(options)-1].Value != "--exec-batch"
	}
	return runner.printsPaths(), single
}

// finderHeld is the find or fd that prints all that op, one whole variable, may
// hold, no name when something else may.
func (st *state) finderHeld(op string) command {
	var out command
	m := varRef.FindStringSubmatch(op)
	if m == nil || st.filled(m[1]+m[2], st.at, map[string]bool{}) {
		return out
	}
	held := st.valuesOf(st.segs[st.at], m[1]+m[2])
	if len(held) != 1 || !strings.HasPrefix(held[0], "$(") {
		return out
	}
	segs := parseSource(strings.TrimSuffix(held[0][len("$("):], ")"), st.h.Shell).segs
	if len(segs) != 1 || len(segs[0].Calls) != 1 || segs[0].sides > 1 {
		return out
	}
	return staged{Call: segs[0].Calls[0]}.command().printsPaths()
}

var (
	xargsOptions = wrapperSpec{values: []string{"-n", "-P", "-I", "-L", "-d", "-s", "-a", "-E", "-J", "-R", "-S",
		"--max-args", "--max-procs", "--max-lines", "--max-chars", "--delimiter", "--arg-file"}}
	// pathOptions are the options and operators of find and fd that only narrow
	// what they find, or say how to print its path.
	pathOptions = nameSet("-name", "-iname", "-path", "-ipath", "-type", "-maxdepth", "-mindepth", "-not", "!", "-print", "-print0",
		"-g", "--glob", "-H", "--hidden", "-I", "--no-ignore", "-t", "--type", "-d", "--max-depth", "-0")
)

// printsPaths is c when it's a find or fd that gives the path of each file it
// finds and no other text, no name when the guard can't tell.
func (c command) printsPaths() command {
	if c.name != "find" && c.name != "fd" && c.name != "fdfind" || slices.ContainsFunc(c.args, func(w Word) bool {
		return !w.literal || strings.ContainsAny(w.Value[:min(1, len(w.Value))], "-!(),") && !pathOptions[w.Value]
	}) {
		return command{}
	}
	return c
}

// findsOnly is whether c, a find or fd, tests for a name that only the files
// own matches have.
func (c command) findsOnly(own *regexp.Regexp) bool {
	args := values(c.args)
	if c.name != "find" {
		ops := operandsPast(args, fdOptions)
		return len(ops) > 0 && fdFlag(args, 'g', "--glob") && own.MatchString(ops[0])
	}
	for i := 1; i < len(args); i++ {
		negated := i > 1 && (args[i-2] == "!" || args[i-2] == "-not")
		if (args[i-1] == "-name" || args[i-1] == "-iname") && !negated && own.MatchString(args[i]) {
			return true
		}
	}
	return false
}

// installs is whether the project holds name in a node_modules, from the
// command's directory up to its repo.
func (c *command) installs(name string) bool {
	stop := cmp.Or(fsx.RepoRoot(c.st.cwd), c.st.cwd)
	for dir := range fsx.Up(c.st.cwd, stop) {
		// A scoped package's bin has no scope, so only its own folder counts.
		if fsx.IsFile(filepath.Join(dir, "node_modules", name, "package.json")) ||
			!strings.HasPrefix(name, "@") && fsx.IsFile(filepath.Join(dir, "node_modules", ".bin", name)) {
			return true
		}
	}
	return false
}
