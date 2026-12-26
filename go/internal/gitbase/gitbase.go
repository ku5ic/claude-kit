// Package gitbase is kit git-base: the base ref of the current checkout
// (git.Base), or the diff or log against it.
package gitbase

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/lazyre"
)

// Mode is what to print for the base: the ref, the diff against it, or the
// log since it.
type Mode int

const (
	Base Mode = iota
	Diff
	Log
)

// Args are kit git-base's arguments, parsed.
type Args struct {
	Mode     Mode
	Explicit string   // first word that resolves as a ref
	Extra    []string // flags, and a flag's value, passed through to git
	Paths    []string // pathspecs after --
}

// parse splits kit git-base's arguments. The mode is a flag (--diff, --log)
// so a branch named diff or log still works as the base. The base is the
// first word that resolves as a ref; a word right after a flag is that
// flag's value (-n 5); any other word is an error, not a silent fallback
// that would diff against the wrong branch. So is a flag that isn't a read:
// the command needs no permission prompt.
func parse(argv []string) (Args, error) {
	var a Args
	if len(argv) > 0 {
		switch argv[0] {
		case "--diff":
			a.Mode, argv = Diff, argv[1:]
		case "--log":
			a.Mode, argv = Log, argv[1:]
		}
	}
	inPaths := false
	prev := ""
	for _, arg := range argv {
		switch {
		case inPaths:
			a.Paths = append(a.Paths, arg)
		case arg == "--":
			inPaths = true
		case strings.HasPrefix(arg, "-"):
			if err := git.CheckReadFlag(arg); err != nil {
				return a, fmt.Errorf("kit git-base: %w", err)
			}
			a.Extra = append(a.Extra, arg)
		case a.Explicit == "" && git.Verify("", arg):
			a.Explicit = arg
		case strings.HasPrefix(prev, "-") && !strings.Contains(prev, "="):
			a.Extra = append(a.Extra, arg)
		default:
			return a, fmt.Errorf("kit git-base: '%s' is not a ref", arg)
		}
		prev = arg
	}
	return a, nil
}

var (
	// objectID is a full object name, as git prints one it can't read.
	objectID = lazyre.New(`\b[0-9a-f]{40}(?:[0-9a-f]{24})?\b`)
	// promisor is a promisor remote's config line, its name safe in a shell.
	promisor = lazyre.New(`^remote\.(\w[\w./-]*)\.promisor true$`)
	// fetchRuns is a setting that has a fetch start a program, or may point it
	// at a URL that does.
	fetchRuns = lazyre.New(`(?is)^(?:core\.(?:sshcommand|gitproxy|askpass)|credential\.(?:.*\.)?helper|remote\..*\.(?:uploadpack|vcs)|url\..*\.insteadof)\n|^remote\..*\.url\n(?:ext|fd)::`)
)

// fetchFor is the fetch that gets what a partial clone lacks, when git's
// errors, said, name an object it lacks. git's words for that differ by
// filter and language, so the object is what's checked. The advice names no
// fetch when the repo's own config has one start a program.
func fetchFor(said string) (advice string, ok bool) {
	lacks := func(id string) bool {
		_, err := git.Line("", "cat-file", "-e", id)
		return err != nil
	}
	if !slices.ContainsFunc(objectID().FindAllString(said, -1), lacks) {
		return "", false
	}
	// No promisor remote makes git exit 1, with no lines.
	remotes, _ := git.Lines("", "config", "--type=bool", "--get-regexp", `^remote\..*\.promisor$`)
	own, err := git.OwnConfig("")
	runs := err != nil || slices.ContainsFunc(own, func(set string) bool { return fetchRuns().MatchString(set) })
	for _, line := range remotes {
		m := promisor().FindStringSubmatch(line)
		switch {
		case m == nil:
		case runs:
			return "This repo's own config names a program that a fetch would run. Check .git/config before you fetch.", true
		default:
			return "Run `git fetch --refetch --no-filter " + m[1] + "`, which downloads the history again with every file, then try again.", true
		}
	}
	return "", false
}

// Run executes kit git-base's behavior and returns its exit status.
func Run(argv []string, stdout, stderr io.Writer) int {
	a, err := parse(argv)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	base, ok := git.Base("", a.Explicit)
	if !ok {
		return 1
	}
	var args []string
	switch a.Mode {
	case Base:
		fmt.Fprintln(stdout, base)
		return 0
	case Diff:
		args = append(append([]string{"diff"}, a.Extra...), base+"...HEAD", "--")
	case Log:
		args = append(append([]string{"log", "--oneline"}, a.Extra...), base+"..HEAD", "--")
	}
	cmd, err := git.ReadOnly("", append(args, a.Paths...)...)
	if err != nil {
		fmt.Fprintln(stderr, "kit git-base:", err)
		return 1
	}
	var said strings.Builder
	cmd.Stdout, cmd.Stderr, cmd.Stdin = stdout, &said, os.Stdin
	err = cmd.Run()
	fmt.Fprint(stderr, git.ShowErrors("", said.String()))
	if err != nil {
		if exit, ok := errors.AsType[*exec.ExitError](err); ok {
			if advice, ok := fetchFor(said.String()); ok {
				fmt.Fprintf(stderr, "kit git-base: this partial clone lacks an object, and kit fetches none. %s\n", advice)
			}
			return exit.ExitCode()
		}
		fmt.Fprintln(stderr, "kit git-base:", err)
		return 1
	}
	return 0
}
