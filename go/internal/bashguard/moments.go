package bashguard

import (
	"slices"

	"github.com/ku5ic/claude-kit/go/internal/config"
)

var (
	readsPR = subcommand("pr", "diff")
	readsMR = subcommand("mr", "diff")
)

// Moments are the rule_notes moments cmd, run from cwd, starts: a commit when
// it stages files or reads a diff, and a report when it asks kit scratch-dir
// for a path. A git commit starts none, since its message is already written.
func Moments(cmd, home, cwd, shell string) []string {
	segs, _ := parseAll(cmd, shell)
	commit := slices.ContainsFunc(gitCalls(segs, home, cwd, false, nil), func(c commit) bool {
		return c.sub == "add" || c.sub == "stage" || c.sub == "diff"
	})
	report := false
	for w := range walk(segs, home, cwd) {
		args := values(w.call.Words[w.i+1:])
		switch w.name {
		case "gh":
			commit = commit || readsPR(args)
		case "glab":
			commit = commit || readsMR(args)
		case "kit":
			report = report || len(args) > 0 && args[0] == "scratch-dir"
		}
	}
	var moments []string
	if commit {
		moments = append(moments, config.MomentCommit)
	}
	if report {
		moments = append(moments, config.MomentReport)
	}
	return moments
}
