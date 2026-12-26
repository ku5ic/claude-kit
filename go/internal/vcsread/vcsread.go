// Package vcsread is kit read, which runs a git or code-host call only
// when it can't write.
package vcsread

import (
	"errors"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/proc"
	"github.com/ku5ic/claude-kit/go/internal/resolve/kittool"
)

// gitSubs are the git subcommands kit read runs. Bash permission rules
// can't hold git to reading, since git grep -O runs a program.
var gitSubs = []string{"log", "show", "blame", "tag", "rev-parse", "ls-files"}

// blameFileFlag is a git blame flag that reads any file and prints its lines:
// --contents, --ignore-revs-file, or -S, abbreviated or in a group as git
// takes them. In a group, a letter that takes a value ends it.
var blameFileFlag = regexp.MustCompile(`^(--con|--ignore-revs|-[^-LCMS]*S)`)

// hostGroups are the gh and glab command groups kit read runs with view or
// list. api runs too, with no hostWrites flag. A group outside these could
// be an extension, a program of its own.
var hostGroups = map[string][]string{
	"gh":   {"pr", "issue", "release", "repo", "run", "workflow"},
	"glab": {"mr", "issue", "release", "repo"},
}

// hostWrites are the gh and glab flags that send a method or a body, or
// open a browser.
var hostWrites = []string{"-X", "--method", "-f", "--raw-field", "-F", "--field", "--input", "-w", "--web"}

// hostTimeout bounds a gh or glab call, as git.Timeout bounds git.
const hostTimeout = 30 * time.Second

// check is why argv can't run, nil when it only reads.
func check(argv []string) error {
	if len(argv) < 2 {
		return errors.New("name the tool and its command: git, gh, or glab")
	}
	tool, sub, args := argv[0], argv[1], argv[2:]
	switch tool {
	case "git":
		return checkGit(sub, args)
	case "gh", "glab":
		return checkHost(tool, sub, args)
	}
	return fmt.Errorf("%s isn't git, gh, or glab", tool)
}

func checkGit(sub string, args []string) error {
	if !slices.Contains(gitSubs, sub) {
		return fmt.Errorf("git %s isn't one of git %s", sub, strings.Join(gitSubs, ", "))
	}
	for _, a := range args {
		if err := git.CheckReadFlag(a); err != nil {
			return fmt.Errorf("git %s %w", sub, err)
		}
		if sub == "blame" && blameFileFlag.MatchString(a) {
			return fmt.Errorf("git blame %s prints a file outside the history", a)
		}
		// git takes an abbreviation, so --no-l is --no-list, which leaves
		// list mode for a tag that's created.
		if sub == "tag" && strings.HasPrefix(a, "--no-l") {
			return fmt.Errorf("git tag %s leaves list mode", a)
		}
	}
	// In list mode git refuses -a, -d, and the other writing flags.
	if sub == "tag" && !slices.Contains(args, "-l") && !slices.Contains(args, "--list") {
		return errors.New("git tag runs only with -l or --list")
	}
	return nil
}

func checkHost(tool, group string, args []string) error {
	if group != "api" && (!slices.Contains(hostGroups[tool], group) || len(args) == 0 || args[0] != "view" && args[0] != "list") {
		return fmt.Errorf("%s runs only api, or view or list on %s", tool, strings.Join(hostGroups[tool], ", "))
	}
	for _, a := range args {
		// -XPOST and -iX POST hide the method in a cluster.
		if strings.HasPrefix(a, "-") && !strings.HasPrefix(a, "--") && len(a) > 2 {
			return fmt.Errorf("%s: give each short flag alone, its value as the next word", a)
		}
		if flag, _, _ := strings.Cut(a, "="); slices.Contains(hostWrites, flag) {
			return fmt.Errorf("%s %s sends a write or opens a browser", tool, flag)
		}
	}
	return nil
}

// Run executes kit read's behavior and returns its exit status: the tool's
// own, or 2 for a call it refuses.
func Run(argv []string, stdout, stderr io.Writer) int {
	if err := check(argv); err != nil {
		fmt.Fprintln(stderr, "kit read:", err)
		return 2
	}
	tool, args := argv[0], argv[1:]
	var cmd *proc.Cmd
	if tool == "git" {
		var err error
		if cmd, err = git.ReadOnly("", args...); err != nil {
			fmt.Fprintln(stderr, "kit read:", err)
			return 1
		}
	} else {
		bin, err := kittool.Path(tool)
		if err != nil {
			fmt.Fprintln(stderr, "kit read:", err)
			return 1
		}
		cmd = proc.Command(hostTimeout, bin, args...)
	}
	var said strings.Builder // gh and glab run git too, and quote its errors
	cmd.Stdout, cmd.Stderr = stdout, &said
	err := cmd.Run()
	fmt.Fprint(stderr, git.ShowErrors("", said.String()))
	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		return exit.ExitCode()
	}
	if err != nil {
		fmt.Fprintln(stderr, "kit read:", err)
		return 1
	}
	return 0
}
