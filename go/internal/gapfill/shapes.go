package gapfill

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	// Aliased: gapfill has a classify function of its own.
	shellcalls "github.com/ku5ic/claude-kit/go/internal/classify"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/sources"
)

// toolchainShape is what a proposal may give a language's own program: the
// first word it may take, any when nil, and its flags, by name.
type toolchainShape struct{ verbs, flags []string }

// toolchains are the programs a language manifest states. Each can run
// another program (go test -exec, cmake -E), so a flag not listed is refused.
var toolchains = map[string]toolchainShape{
	"go":      {[]string{"vet", "test", "build"}, []string{"-race", "-short", "-v", "-count", "-shuffle", "-timeout", "-tags", "-run", "-cover", "-failfast", "-json"}},
	"gofmt":   {nil, []string{"-l", "-d", "-s", "-w", "-e"}},
	"rustfmt": {nil, []string{"--check", "--edition"}},
	"cargo": {[]string{"check", "clippy", "test", "fmt", "build", "doc"}, []string{"--all", "--workspace", "--all-targets", "--all-features", "--features", "--no-default-features",
		"--locked", "--offline", "--frozen", "--check", "--quiet", "-q", "--release", "--no-deps", "--no-fail-fast", "--tests", "--lib", "--bins", "-p", "--package"}},
	"gradle": {nil, []string{"-q", "--quiet", "--no-daemon", "--console", "--continue"}},
	"mvn":    {[]string{"validate", "compile", "test-compile", "test", "verify"}, []string{"-q", "-B", "-ntp", "--batch-mode", "--no-transfer-progress"}},
	"dotnet": {[]string{"test", "build", "format"}, []string{"--verify-no-changes", "--no-restore", "--no-build", "--nologo", "-c", "--configuration", "-warnaserror"}},
	"cmake":  {nil, []string{"--build", "--parallel", "--target"}},
	"ctest":  {nil, []string{"--test-dir", "--output-on-failure", "--parallel", "-j"}},
	"meson":  {[]string{"test", "compile"}, []string{"-C"}},
	"ninja":  {nil, []string{"-C"}},
	"node":   {nil, []string{"--test", "--check"}},
	"php":    {nil, []string{"-l"}},
	"python": {nil, nil}, "python3": {nil, nil}, "ruby": {nil, nil},
}

// scriptRunners are the toolchains whose first word is a file to run, which
// must be the project's.
var scriptRunners = []string{"node", "php", "python", "python3", "ruby"}

// programFlags make a tool run another program.
var programFlags = []string{"-exec", "--exec", "--exec-batch", "-toolexec", "--toolexec", "-vettool", "--vettool", "--eval", "--shell", "--call", "--pre"}

// programFlag is the first of words that is one of flags, "" for none.
func programFlag(words, flags []string) string {
	for _, w := range words {
		if name, _, _ := strings.Cut(w, "="); slices.Contains(flags, name) {
			return name
		}
	}
	return ""
}

// bare is word without its placeholders, which bash never sees.
func bare(word string) string {
	for _, p := range placeholders {
		word = strings.ReplaceAll(word, p, "")
	}
	return word
}

// bracesFlag is whether word's braces may expand to a flag: --e{xec,val},
// {--exec,rm}.
func bracesFlag(word string) bool {
	word = bare(word)
	return strings.Contains(word, "{") && (strings.HasPrefix(word, "-") || strings.Contains(word, "{-") || strings.Contains(word, ",-"))
}

// addedFlag is the first flag form adds to bodies' words that runs another
// program, or that quotes, braces, or an expansion keep from being read; ""
// for none.
func addedFlag(form string, bodies []string) string {
	own := strings.Fields(strings.Join(bodies, " "))
	for w := range strings.FieldsSeq(form) {
		if ownWord(w, own) {
			continue
		}
		if programFlag([]string{w}, programFlags) != "" || strings.ContainsAny(bare(w), `"'\{$`) {
			return w
		}
	}
	return ""
}

// ownWord is whether w is one of own, the project's words, or a placeholder
// in place of one's path, with the text after it kept: {files})" for .)".
func ownWord(w string, own []string) bool {
	if slices.Contains(own, w) {
		return true
	}
	before, after := around(w)
	return placeholder(w) && before == "" && (after == "" || slices.ContainsFunc(own, func(o string) bool { return strings.HasSuffix(o, after) }))
}

// fileFinders run a command on each file they find (fd -x), attached to the
// flag or not, and check nothing.
var fileFinders = []string{"fd", "fdfind", "find", "xargs", "parallel"}

// shape is an error unless command, a Single one, is a proposal's allowed
// shape: a run prefix, bare of flags, and a tool the project or evidence
// states; that tool alone; or a language's own toolchain, by toolchains.
func (f forms) shape(command, evidence string) error {
	if shellcalls.Assigns(command) {
		return errors.New("sets a variable for what it runs")
	}
	// Words keeps an escape as written, where bash reads \-exec as -exec.
	if strings.Contains(command, `\`) || strings.Contains(command, "$'") {
		return errors.New("an escape hides an argument")
	}
	calls, _ := shellcalls.Words(command)
	words := f.pastPrefix(calls[0])
	if len(words) == 0 || strings.HasPrefix(words[0], "-") {
		return fmt.Errorf("can't tell what %s runs", calls[0][0])
	}
	tool, args := words[0], words[1:]
	if slices.Contains(args, "$") {
		return errors.New("an expansion hides an argument")
	}
	if flag := programFlag(args, programFlags); flag != "" {
		return fmt.Errorf("%s runs another program", flag)
	}
	if i := slices.IndexFunc(args, bracesFlag); i >= 0 {
		return fmt.Errorf("%s may expand to a flag", args[i])
	}
	if s, ok := toolchains[tool]; ok {
		return f.toolchain(tool, s, args, evidence)
	}
	if f.runsOthers(tool) {
		return fmt.Errorf("can't tell what %s runs", tool)
	}
	if f.resolver.States(f.dir, tool) {
		return nil
	}
	if !f.mentions(evidence, tool) || f.resolver.System(tool) {
		return fmt.Errorf("nothing in the project states %s", tool)
	}
	return nil
}

// pastPrefix is words past the longest run prefix that starts them and one
// "--" after it.
func (f forms) pastPrefix(words []string) []string {
	n := 0
	for _, p := range slices.Concat(f.prefixes, shellcalls.Grammar.ToolRunners) {
		if prefix := strings.Fields(p); shellcalls.HasPrefix(words, prefix) {
			n = max(n, len(prefix))
		}
	}
	if n > 0 && n < len(words) && words[n] == "--" {
		n++
	}
	return words[n:]
}

// runsOthers is true for a program whose arguments are commands or tasks: a
// package manager, a task runner, a script runner.
func (f forms) runsOthers(tool string) bool {
	name := filepath.Base(tool)
	starts := func(p string) bool { first, _, _ := strings.Cut(p, " "); return first == name }
	g := shellcalls.Grammar
	return slices.ContainsFunc(slices.Concat(f.prefixes, g.ToolRunners, g.ScriptRunners, fileFinders, []string{"npm", "bun", "deno", "concurrently"}), starts) ||
		slices.ContainsFunc(sources.TaskProviders, func(tp sources.TaskProvider) bool { return starts(tp.Run) })
}

// toolchain is an error unless args are ones s lets tool take.
func (f forms) toolchain(tool string, s toolchainShape, args []string, evidence string) error {
	if strings.HasPrefix(tool, "python") && len(args) > 1 && args[0] == "-m" {
		return f.module(args[1], evidence)
	}
	verb := ""
	for i, a := range args {
		if a == "--" && tool == "cargo" {
			return clippyArgs(verb, args[i+1:])
		}
		if strings.HasPrefix(bare(a), "{") {
			return fmt.Errorf("%s may expand to a flag", a)
		}
		if strings.HasPrefix(a, "-") {
			if name, _, _ := strings.Cut(a, "="); !slices.Contains(s.flags, name) {
				return fmt.Errorf("%s takes %s, which isn't one a proposal may set", tool, name)
			}
			continue
		}
		// Each word of mvn's is a goal; any other's later words are operands.
		if verb == "" || tool == "mvn" {
			verb = a
			if err := f.verb(tool, s, verb); err != nil {
				return err
			}
		}
	}
	return nil
}

// verb is an error unless tool may take verb: one s lists, or for a script
// runner, a file of the project.
func (f forms) verb(tool string, s toolchainShape, verb string) error {
	if s.verbs != nil && !slices.Contains(s.verbs, verb) {
		return fmt.Errorf("%s %s isn't a check", tool, verb)
	}
	if slices.Contains(scriptRunners, tool) && !placeholder(verb) && (!filepath.IsLocal(verb) || !fsx.IsFile(filepath.Join(f.dir, verb))) {
		return fmt.Errorf("no file %s in the project", verb)
	}
	return nil
}

// module is an error unless name, run by python -m, is the standard
// library's own checker or one the project or evidence states.
func (f forms) module(name, evidence string) error {
	if name == "unittest" || name == "compileall" || f.resolver.States(f.dir, name) || f.mentions(evidence, name) {
		return nil
	}
	return fmt.Errorf("nothing in the project states %s", name)
}

// lintLevels are rustc's flags that set a lint's level.
var lintLevels = []string{"-A", "-W", "-D", "-F", "--allow", "--warn", "--deny", "--forbid", "--force-warn"}

// lintName is a lint or a group of them, never a flag or an @file of them.
var lintName = regexp.MustCompile(`^\w[\w:-]*$`)

// clippyJoin is what cargo clippy joins its arguments with, so one that holds
// it is read as two.
const clippyJoin = "__CLIPPY_HACKERY__"

// clippyArgs is an error when args, after cargo verb --, give clippy more
// than lint levels, since rustc's -C can name a linker to run. A test binary
// and rustfmt take any.
func clippyArgs(verb string, args []string) error {
	if verb != "clippy" {
		return nil
	}
	level := false // the word before is a flag that takes a lint
	for _, a := range args {
		name, value, joined := strings.Cut(a, "=")
		switch {
		case strings.Contains(a, clippyJoin):
			return fmt.Errorf("clippy reads %s as more than one argument", a)
		case slices.Contains(lintLevels, a):
			level = true
			continue
		case level && lintName.MatchString(a):
		case joined && slices.Contains(lintLevels, name) && lintName.MatchString(value):
		case len(a) > 2 && slices.Contains(lintLevels, a[:2]) && lintName.MatchString(a[2:]): // -Dwarnings
		default:
			return fmt.Errorf("clippy takes %s, which isn't a lint level", a)
		}
		level = false
	}
	return nil
}

// mentions is whether evidence, a file of the project, names tool, in its
// text or as its own name does (.golangci.yml, tsconfig.json). typescript
// names tsc.
func (f forms) mentions(evidence, tool string) bool {
	if strings.Contains(tool, "/") {
		return false
	}
	stem, _, _ := strings.Cut(strings.TrimLeft(filepath.Base(evidence), "."), ".")
	if stem = strings.TrimSuffix(stem, "rc"); len(stem) > 2 && (strings.HasPrefix(tool, stem) || strings.HasPrefix(stem, tool)) {
		return true
	}
	names := regexp.QuoteMeta(tool)
	if tool == "tsc" {
		names += "|typescript"
	}
	word := regexp.MustCompile(`(^|[^\w-])(` + names + `)($|[^\w-])`)
	return slices.ContainsFunc([]string{f.root, f.dir}, func(dir string) bool {
		data, err := os.ReadFile(filepath.Join(dir, evidence))
		return err == nil && word.Match(data)
	})
}
