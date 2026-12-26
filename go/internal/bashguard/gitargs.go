package bashguard

import (
	"regexp"
	"slices"
)

// git checks a git command as written, then once for each reading of the
// variables in its arguments. Each takes callText off refBytes, since a push
// runs git to learn the branch.
func (c *command) git() error {
	for i, args := range c.st.expandedArgs(c.args, c.st.h.Shell) {
		if i > 0 {
			if *c.st.refBytes -= callText; *c.st.refBytes < 0 {
				*c.st.refsCut = true
				return nil
			}
		}
		reading := *c
		reading.args = args
		if err := reading.gitReading(i == 0); err != nil {
			return err
		}
	}
	return nil
}

// givenAll are the git subcommands that have a check of their own, where an
// argument the guard can't read may be the flag it looks for.
var givenAll = nameSet("push", "commit", "merge", "rebase", "reset", "clean", "branch", "tag", "config", "rm", "checkout", "restore", "stash", "update-ref")

// askUnreadGit asks when the guard can't read git's subcommand sub, every
// argument of one in givenAll, or one of its last n words, its arguments, that
// may be a flag that skips a hook or forces a push.
func (c *command) askUnreadGit(sub string, n int) {
	args := c.args[len(c.args)-n:]
	if sub != "" && c.st.unreadArg(c.args[len(c.args)-n-1]) || givenAll[sub] && slices.ContainsFunc(c.args, c.st.passesAll) || c.unreadFlag(sub, args) {
		c.st.ask("git gets arguments here that guard-bash can't read, so a force push or a skipped hook would go unchecked; confirm it", "computed-command")
	}
}

// hookFlags are the options of each git subcommand that runs hooks.
var hookFlags = map[string]gitFlags{
	"commit": commitOpts,
	"merge": {valued: "mFsX", attached: "S",
		longValued: []string{"--message", "--file", "--strategy", "--strategy-option", "--into-name", "--cleanup"}},
	"rebase": {valued: "sXxC", attached: "S",
		longValued: []string{"--onto", "--exec", "--strategy", "--strategy-option", "--whitespace", "--empty"}},
	"push": {valued: "o", longValued: []string{"--repo", "--push-option", "--receive-pack", "--exec"}},
}

// unreadFlag is whether one of args, what sub in hookFlags gets, may be a flag
// the guard can't read. An option's value isn't one, nor is a path after --, nor
// a refspec the shell leaves one word.
func (c *command) unreadFlag(sub string, args []Word) bool {
	flags, ok := hookFlags[sub]
	if !ok {
		return false
	}
	found, optsDone, haveRemote := false, false, false
	flags.walk(values(args), func(opt, value string) {
		switch {
		case opt == "--":
			optsDone = true
		case opt == "-$" || opt == "-`":
			found = found || slices.ContainsFunc(args, func(w Word) bool { return shortCluster(w.Value, "$`") && c.st.unreadArg(w) })
		case opt != "":
			found = found || c.st.unreadArg(Word{Value: opt})
		case !optsDone:
			found = found || slices.ContainsFunc(args, func(w Word) bool {
				return w.Value == value && c.st.unreadArg(w) && (startsUnread.MatchString(value) && !haveRemote || c.st.givesSeveral(w, c.st.h.Shell))
			})
			haveRemote = sub == "push"
		}
	})
	return found
}

// startsUnread is a word that opens with an expansion, so it may be a flag.
var startsUnread = regexp.MustCompile("^[$`]")
