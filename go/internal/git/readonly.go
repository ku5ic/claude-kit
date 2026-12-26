package git

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/proc"
)

// NoLazyFetch keeps git from fetching an object a partial clone lacks, with
// the program the repo's own config names. LazyFetch, set after it, lets git.
const (
	NoLazyFetch = "GIT_NO_LAZY_FETCH=1"
	LazyFetch   = "GIT_NO_LAZY_FETCH=0"
)

// NoLFSDownload keeps Git LFS from downloading a file it smudges, with a
// program the repo's own config can name. It writes the file's pointer.
const NoLFSDownload = "GIT_LFS_SKIP_SMUDGE=1"

// readOnlyConfig is set over a repo's own config, which can name a program
// for each of these jobs. An empty program would run the arguments.
var readOnlyConfig = [][2]string{
	{"core.alternateRefsCommand", "true"},
	{"core.fsmonitor", "false"},
	{"core.hooksPath", os.DevNull}, // a diff that refreshes the index runs a hook
	{"diff.submodule", "short"},    // diff runs git in the submodule, by its config
	{"gpg.program", "true"},        // gpg.openpgp.program is the same setting
	{"gpg.ssh.program", "echo"},    // git dies writing to a program that prints no signer and quits
	{"gpg.x509.program", "true"},
	{"log.diffMerges", "separate"}, // remerge runs a merge driver
	{"log.showSignature", "false"},
}

// noProgramFlags are the flags, by subcommand, for what readOnlyConfig can't
// turn off: a diff driver, and the git status that a status or a working tree
// diff runs in a submodule, whose own config names its filters. blame drops the
// file blame.ignoreRevsFile names, since git prints a line it can't read. git
// before 2.98 opens that file even with an empty value set over it.
var noProgramFlags = map[string][]string{
	"blame":      {"--no-ext-diff", "--no-textconv", "--no-ignore-revs-file"},
	"diff":       {"--no-ext-diff", "--no-textconv", "--ignore-submodules=dirty"},
	"diff-files": {"--ignore-submodules=dirty"},
	"log":        {"--no-ext-diff", "--no-textconv"},
	"show":       {"--no-ext-diff", "--no-textconv"},
	"status":     {"--ignore-submodules=dirty"},
}

// programFlags write a file or run a program the repo's config names, which
// ReadOnly turns off only while no flag asks for it. --help runs a man
// viewer, and --submodule=diff runs git by the submodule's own config.
var programFlags = []string{"--output", "--ext-diff", "--textconv", "--show-signature", "--remerge-diff", "--diff-merges", "--submodule", "--help"}

// signatureFormat is a pretty format that checks a signature (%G?, %GS).
var signatureFormat = regexp.MustCompile(`(?s)^--(format|pretty)\b.*%[-+ ]?G`)

// CheckReadFlag is why a git log, show, diff, or blame flag isn't a read: it
// writes a file or runs a program. Nil for any other word. git takes none of
// these abbreviated.
func CheckReadFlag(arg string) error {
	flag, _, _ := strings.Cut(arg, "=")
	if strings.HasPrefix(arg, "-O") || slices.Contains(programFlags, flag) || signatureFormat.MatchString(arg) {
		return fmt.Errorf("%s writes a file or runs a program", arg)
	}
	return nil
}

// ReadOnly is Command for a read that runs no program dir's repo names: no
// pager, signature check, diff or merge driver, filter, hook, or fetch of a
// missing object. A flag in args can still ask for one, so the caller runs
// each it was given through CheckReadFlag.
func ReadOnly(dir string, args ...string) (*proc.Cmd, error) {
	return ReadOnlyFor(Timeout, dir, args...)
}

// ReadOnlyFor is ReadOnly, killed after limit in place of Timeout, for a
// command a person waits on that reads a long history.
func ReadOnlyFor(limit time.Duration, dir string, args ...string) (*proc.Cmd, error) {
	at := 0 // the subcommand, past each -c and its value
	for args[at] == "-c" {
		at += 2
	}
	if flags := noProgramFlags[args[at]]; flags != nil {
		args = slices.Insert(slices.Clone(args), at+1, flags...)
	}
	cmd, err := safe(limit, dir, append([]string{"--no-pager"}, args...))
	if err != nil {
		return nil, err
	}
	cmd.Env = append(cmd.Env, NoLFSDownload)
	return cmd, nil
}

// repoReads are git calls that print no error in a repo git can read. They read
// the config with every ref and commit list, the index, and the attributes.
var repoReads = [][]string{{"log", "--all", "-1", "--format="}, {"ls-files", "--", ":/.git"}, {"check-attr", "--all", "--", "x"}}

// noRepo opens git's error outside a repo, the C locale's.
const noRepo = "fatal: not a git repository (or any "

// ShowErrors is said, the errors a call in dir printed that ran git, or a note
// in its place when git can't read dir's repo. git quotes what it can't read,
// and a repo copied with its .git folder can link that to any file. In a repo
// git reads in silence, an error is about the call.
func ShowErrors(dir, said string) string {
	if said == "" {
		return ""
	}
	for _, args := range repoReads {
		cmd, err := ReadOnly(dir, args...)
		if err != nil {
			return heldBack
		}
		cmd.Env = append(cmd.Env, "LC_ALL=C")
		var complaint strings.Builder
		cmd.Stderr = &complaint
		err = cmd.Run()
		if strings.HasPrefix(complaint.String(), noRepo) {
			return said
		}
		if err != nil || complaint.Len() > 0 {
			return heldBack
		}
	}
	return said
}

// heldBack is the note ShowErrors gives.
const heldBack = "kit: git can't read part of this repo. Its error can quote a private file the repo links to, so kit holds it back. Run git yourself to see it.\n"

// Safe is Command under NoPrograms, for a git call that writes. ReadOnly
// adds what a diff or a log needs.
func Safe(dir string, args ...string) (*proc.Cmd, error) { return safe(Timeout, dir, args) }

// safe is Safe, killed after limit.
func safe(limit time.Duration, dir string, args []string) (*proc.Cmd, error) {
	env, err := NoPrograms(dir)
	if err != nil {
		return nil, err
	}
	cmd := command(limit, dir, args)
	cmd.Env = append(cmd.Env, env...)
	return cmd, nil
}

// Read is the stdout of git run as ReadOnly runs it, as written.
func Read(dir string, args ...string) (string, error) {
	cmd, err := ReadOnly(dir, args...)
	if err != nil {
		return "", err
	}
	out, err := cmd.Output()
	return string(out), err
}

// ReadLines is Read split into lines, empty ones dropped.
func ReadLines(dir string, args ...string) ([]string, error) {
	out, err := Read(dir, args...)
	return lines(out), err
}

// NoPrograms is the environment Safe adds to Command's, for a tool that
// starts git itself. A filter the user's own config names still runs,
// and so do Git LFS's and git-crypt's own.
func NoPrograms(dir string) ([]string, error) {
	programs, err := repoPrograms(dir)
	if err != nil {
		return nil, err
	}
	return configEnv(programs), nil
}

// configEnv is the environment that sets readOnlyConfig and programs.
func configEnv(programs [][2]string) []string {
	var env []string
	// -c can't carry a filter whose name holds an "=".
	n, _ := strconv.Atoi(os.Getenv("GIT_CONFIG_COUNT"))
	for _, set := range slices.Concat(readOnlyConfig, programs) {
		env = append(env, fmt.Sprintf("GIT_CONFIG_KEY_%d=%s", n, set[0]), fmt.Sprintf("GIT_CONFIG_VALUE_%d=%s", n, set[1]))
		n++
	}
	return append(env, fmt.Sprintf("GIT_CONFIG_COUNT=%d", n))
}

// OwnConfig is each setting of dir's repo itself, its key, a newline, and its
// value: none of the user's own or the system's.
func OwnConfig(dir string) ([]string, error) {
	fields, err := Paths(dir, "config", "-z", "--show-scope", "--list")
	if err != nil {
		return nil, fmt.Errorf("list the repo's config: %w", err)
	}
	var own []string
	for pair := range slices.Chunk(fields, 2) {
		if !slices.Contains([]string{"system", "global", "command"}, pair[0]) {
			own = append(own, pair[len(pair)-1])
		}
	}
	return own, nil
}

// repoPrograms is the config that turns off each program dir's repo names
// under a name of its own. One the user's own config names stays on, as Git
// LFS's filter usually is, unless the repo names an extension for Git LFS to
// run. git's own --get-regexp could miss a name that isn't valid UTF-8.
func repoPrograms(dir string) ([][2]string, error) {
	own, err := OwnConfig(dir)
	if err != nil {
		return nil, err
	}
	// An extension runs in any filter that runs Git LFS.
	extended := slices.ContainsFunc(own, func(set string) bool { return strings.HasPrefix(set, "lfs.extension.") })
	var off [][2]string
	for _, set := range own {
		key, value, _ := strings.Cut(set, "\n")
		dot := max(0, strings.LastIndex(key, "."))
		known := ownFilter.MatchString(value) && (!extended || !strings.HasPrefix(value, "git-lfs"))
		off = append(off, programOff(key[:dot], key[dot:], known)...)
	}
	return off, nil
}

// ownFilter is each filter command that git lfs install and git-crypt unlock
// write (git-lfs's lfs/attribute.go, git-crypt's commands.cpp). git-crypt
// writes the path it was started by, and only its bare name is known.
var ownFilter = regexp.MustCompile(`^(git-lfs (clean|smudge( --skip)?)( --)? %f|git-lfs filter(-process)?( --skip)?|"git-crypt" (clean|smudge)( --key-name=[A-Za-z0-9_-]+)?)$`)

// programOff is the config that turns off the program that the key of section
// and variable names, none for a key that names no program or a known filter.
func programOff(section, variable string, known bool) [][2]string {
	kind, _, _ := strings.Cut(section, ".")
	switch {
	case strings.HasPrefix(section, "lfs.extension."):
		section = "filter.lfs"
	case kind == section: // no name of its own, as diff.external
		return nil
	case kind == "hook":
		return [][2]string{{section + ".enabled", "false"}}
	case kind == "diff" && variable == ".textconv":
		// The text as it is. A cached conversion would be a ref to write.
		return [][2]string{{section + variable, "cat"}, {section + ".cachetextconv", "false"}}
	case kind == "merge" && variable == ".driver":
		return [][2]string{{section + variable, "git merge-file --marker-size=%L %A %O %B"}} // git's own text merge
	case kind != "filter" || !slices.Contains([]string{".clean", ".smudge", ".process"}, variable) || known:
		return nil
	}
	// A required filter with no program fails the read.
	return [][2]string{{section + ".clean", ""}, {section + ".smudge", ""}, {section + ".process", ""}, {section + ".required", "false"}}
}
