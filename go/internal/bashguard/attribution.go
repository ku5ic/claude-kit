package bashguard

import (
	"regexp"
	"slices"

	"github.com/ku5ic/claude-kit/go/internal/attribution"
	"github.com/ku5ic/claude-kit/go/internal/classify"
	"github.com/ku5ic/claude-kit/go/internal/hook"
)

var (
	// messageLongs are the long options every git subcommand that reads a
	// message from a file shares.
	messageLongs = []string{"--message", "--file"}
	// gitMessages are the git subcommands that write a message, each with
	// its options, none for one that reads no message from a file.
	gitMessages = map[string]gitFlags{
		"commit":      commitOpts,
		"commit-tree": {valued: "mFp", attached: "S"},
		"merge":       {valued: "mFsX", attached: "S", longValued: messageLongs},
		"tag":         {valued: "mFu", attached: "n", longValued: messageLongs},
		"notes":       {valued: "mFCc", longValued: messageLongs},
		"pull":        {}, "revert": {}, "cherry-pick": {}, "rebase": {}, "am": {},
	}
	// messageFiles are the options of those that name a file holding the message.
	messageFiles = nameSet("-F", "--file", "-t", "--template")
	// ghReads are the gh and glab commands that only read: a top-level
	// command, or any group's subcommand. Every other call may post text.
	ghReads = []string{"search", "browse", "auth", "status", "help", "version", "completion",
		"view", "list", "diff", "checks", "download", "watch", "checkout"}
	// gitOrGh is a git, gh, or glab word, for a command that didn't parse.
	gitOrGh = regexp.MustCompile(`\b(git|gh|glab)\b`)
)

// CheckAttribution is guard-attribution: it blocks a git command that
// writes a message (a commit, merge, tag, or note) and a gh or glab
// command that may post text (a PR or MR, issue, release, or api call) when the text holds
// an AI tool's attribution (kit.d/guards.yml attribution). The whole command is
// scanned, since the text can come from anywhere in it, then each file the
// call reads text from. Where part of the command didn't parse, any git,
// gh, or glab in it counts.
func CheckAttribution(h *hook.Hook) error {
	if h.Payload.Err != nil {
		return h.Payload.Err
	}
	cfg := h.Config()
	if cfg == nil {
		return nil
	}
	cmd := h.Payload.String(hook.KeyInputCommand)
	segs, unparsed := parseAll(cmd, h.Shell)
	texts, writes := postedTexts(segs, h.Home, h.Payload.Cwd())
	if !writes && (!unparsed || !gitOrGh.MatchString(cmd)) {
		return nil
	}
	d := attribution.New(cfg.Attribution)
	for _, t := range append([]prText{{where: "the command", text: cmd}}, texts...) {
		if line, ok := d.Find(t.text); ok {
			return h.Block(attribution.Message(t.where, line), "ai-attribution")
		}
	}
	return nil
}

// postedTexts is the text of each file a git, gh, or glab call in segs reads a
// message or post from, and writes whether any call writes one.
func postedTexts(segs []Segment, home, cwd string) (texts []prText, writes bool) {
	for w := range walk(segs, home, cwd) {
		src := newHostCall(w, home)
		switch w.name {
		case "git":
			sub, rest, dir := classify.GitSubcommand(src.args)
			flags, ok := gitMessages[sub]
			if !ok {
				continue
			}
			writes = true
			src.dir = w.gitDir(home, dir)
			flags.walk(rest, func(opt, file string) {
				if messageFiles[opt] && file != "" {
					texts = append(texts, src.read("git "+sub+" -F", file))
				}
			})
		case "gh", "glab":
			group, sub, args := src.subcommand()
			if group == "" || slices.Contains(ghReads, group) || slices.Contains(ghReads, sub) {
				continue
			}
			writes = true
			texts = append(texts, src.texts()...)
			if group == "api" {
				// The whole request body, not only its PR text fields.
				walkFlags(args, map[string]string{"--input": "input"}, "", func(_, file string) { texts = append(texts, src.read(w.name+" api --input", file)) })
			}
		}
	}
	return texts, writes
}
