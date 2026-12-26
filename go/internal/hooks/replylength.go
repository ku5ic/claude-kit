package hooks

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/ku5ic/claude-kit/go/internal/cache"
	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/hook"
	"github.com/ku5ic/claude-kit/go/internal/md"
)

// writeCommand is a typed write-* skill and its kind; command is any
// leading slash command and its name, which isn't free text for the
// triggers.
var (
	writeCommand = regexp.MustCompile(`^\s*/(?:kit:)?write-([a-z-]+)`)
	command      = regexp.MustCompile(`^\s*/(\S+)`)
)

// asksBrainstorm is a prompt that asks for a brainstorm in words: the user or
// "we" wants one, or a sentence opens with the wish. Anything between the two,
// such as "don't" or "no need", leaves it unmatched.
var asksBrainstorm = regexp.MustCompile(`(?i)(?:` + strings.Join([]string{
	`\blet['\x{2019}]?s`, `\bhelp\s+me`, `\b(?:can|could|should|shall)\s+we`, `\bwhy\s+don['\x{2019}]?t\s+we`,
	`\b(?:i|we|do\s+you)(?:['\x{2019}]d)?(?:\s+(?:would|do|really|just|also|still|now|actually))*\s+(?:(?:want|like|love|need)\s+to|wanna)`,
	`(?:^|[.,;:!?\n])\s*(?:(?:ok|okay|so|now|yes)\s+)*(?:it['\x{2019}]?s\s+)?(?:(?:time|want|need)\s+to|wanna)`,
}, "|") + `)\s+brainstorm\b|^\s*brainstorm\s+(?:with|about|how|what|on|some|ideas)\b`)

// turn is what UserPromptSubmit records for the Stops that follow: the
// target and whether code counts; Stop adds whether it judged the turn and,
// when the reply ran past its allowance, by how much and against what, for
// the next prompt to correct. Brainstorm is where the running brainstorm's
// last typed prompt was, "" with none running.
type turn struct {
	Limit      int             `json:"limit"`
	All        bool            `json:"all"`
	Judged     bool            `json:"judged"`
	OverWords  int             `json:"over_words"`
	OverLimit  int             `json:"over_limit"`
	OverAllow  int             `json:"over_allow"`
	Brainstorm brainstormPlace `json:"brainstorm,omitempty"`
}

type brainstormPlace string

const (
	inPlanMode  brainstormPlace = "plan"
	outsidePlan brainstormPlace = "outside"
)

// brainstormAfter is where a typed prompt leaves the brainstorm running at
// last: /brainstorm, or asking for one in words, starts it, and another slash
// command or entering plan mode ends it.
func brainstormAfter(last brainstormPlace, prompt, mode string) brainstormPlace {
	now := outsidePlan
	if mode == "plan" {
		now = inPlanMode
	}
	name := ""
	// A prompt may open with a path, which is no command.
	if m := command.FindStringSubmatch(prompt); m != nil && !strings.Contains(m[1], "/") {
		name = strings.TrimPrefix(m[1], "kit:")
	}
	switch {
	case name == "brainstorm", name == "" && asksBrainstorm.MatchString(prompt):
		return now
	case last == "", name != "", now == inPlanMode && last != inPlanMode:
		return ""
	}
	return now
}

func readTurn(marker string, fallback turn) turn {
	if data, err := os.ReadFile(marker); err == nil {
		_ = json.Unmarshal(data, &fallback)
	}
	return fallback
}

func writeTurn(marker string, t turn) {
	if data, err := json.Marshal(t); err == nil && marker != "" {
		_ = fsx.WriteAtomic(marker, data, 0o644)
	}
}

// passTarget is how far a reply may run past its target, and why.
const passTarget = "Pass it only when the extra words make the reply clearer or a fact correct, up to %d"

// checkClaims stands in for verify-claims on chat replies: said before the
// reply, since a check at Stop would show the reply twice. The source lets the
// user reject a claim on sight.
const checkClaims = "Before you show the user a fact, read what proves it this session: the code, a command's output, an MCP result, or a web page. A command that ran proves nothing until you read what it printed. Leave out a fact you can't prove. If the user asked for it, say you couldn't verify it. Put the source beside each claim about code, a version, or a result, as its `file:line`, command, or URL (skills/kit-rules/reference/evidence.md section 1)."

// clearSentences is the short form of output.md section 5, said on every
// prompt since a rule read at session start ends up far from the reply.
const clearSentences = "Put one idea in each sentence, use one word for one thing, and leave no \"it\" or \"this\" that could mean two things (skills/kit-rules/reference/output.md section 5)."

// attackFirst is the short form of verify.md's rule on security changes, said on
// every prompt since the rule alone didn't hold deep in a session.
const attackFirst = "Before you call a change to a guard, a parser, auth, secrets, or outside input done, list every other form that reaches the same result and run them as one table. What the code can't tell must ask or block, never pass (skills/kit-rules/reference/verify.md)."

// checkTells is checkClaims for AI tells: ChatSlop reads a reply only once
// it's on screen, and no rule sees every tell. Said while slopSkill is
// required, so it names a skill the session has loaded.
const (
	slopSkill  = "slop-patterns"
	checkTells = "Before you send a reply, check every sentence of it against the " + slopSkill + " skill, its What blocks table and the tells no rule sees, and rewrite each one it catches."
)

// ReplyLength holds chat replies to the reply_length mode's word targets
// (skills/kit-rules/reference/output.md section 0), silently: on UserPromptSubmit it
// picks the target from a typed prompt and records it. In context the
// user never sees, it says the turn's target and its allowance, the chat one
// too, and a correction when the last reply ran past its allowance. It also carries checkClaims, unless claims is in
// disabled_rules, clearSentences, attackFirst, and checkTells. At Stop it only measures: a Stop runs after the reply is
// on screen, so a block would show it twice.
func ReplyLength(h *hook.Hook) error {
	p := h.Payload
	cfg := h.Config()
	if p.Err != nil || cfg == nil {
		return nil
	}
	l := cfg.ReplyLimits
	marker := h.Paths.SessionFile(cache.ReplyLimit, p.SessionID())
	if marker == "" {
		return nil
	}
	switch p.String(hook.KeyHookEventName) {
	case "UserPromptSubmit":
		replyPrompt(h, l, marker)
	case "Stop":
		replyStop(h, l, marker)
	}
	return nil
}

// replyPrompt records the target a typed prompt sets, which a relayed one
// keeps, with a brainstorm's plain turns at the explain one, then says it, the
// last reply's overrun, checkClaims,
// clearSentences, attackFirst, and checkTells, each line its own context so each gets the label. The chat
// ceiling too, though SessionStart states it: deep in a session that line is
// far from the reply.
func replyPrompt(h *hook.Hook, l config.ReplyLimits, marker string) {
	prompt, last := h.Payload.String(hook.KeyPrompt), readTurn(marker, turn{Limit: l.Chat})
	t := turnLimit(l, prompt)
	t.Brainstorm = brainstormAfter(last.Brainstorm, prompt, h.Payload.String(hook.KeyPermissionMode))
	if t.Brainstorm != "" && t.Limit == l.Chat {
		t.Limit = l.Explain
	}
	if relayed(prompt) {
		t = turn{Limit: last.Limit, All: last.All, Judged: last.Judged, Brainstorm: last.Brainstorm}
	}
	writeTurn(marker, t)
	var lines []string
	if last.OverWords > 0 {
		lines = append(lines, fmt.Sprintf("The last reply ran %d words against a %d-word target, past its %d-word allowance (skills/kit-rules/reference/output.md section 0).", last.OverWords, last.OverLimit, last.OverAllow))
	}
	switch {
	case t.Limit > 0:
		counted, mode := "fenced code excluded", " ("+l.Mode+")"
		if t.All {
			counted, mode = "code included", ""
		}
		lines = append(lines, fmt.Sprintf("Reply target this turn: %d words%s, %s. "+passTarget+" (skills/kit-rules/reference/output.md section 0).", t.Limit, mode, counted, l.Allowance(t.Limit)))
	case l.Chat > 0:
		lines = append(lines, "No reply target this turn.")
	}
	if !h.RuleDisabled("claims") {
		lines = append(lines, checkClaims)
	}
	lines = append(lines, clearSentences, attackFirst)
	if slices.Contains(requiredSkills(h.Config()), slopSkill) {
		lines = append(lines, checkTells)
	}
	for _, line := range lines {
		h.AddContext("UserPromptSubmit", line)
	}
}

// replyStop measures the reply against the last typed prompt's target, the
// chat one before any. Every reply was shown, so any one over counts; the
// next prompt reports and clears it. A continuation before this turn's first
// Stop belongs to the turn before a queued prompt, which leaves the new
// turn's marker alone.
func replyStop(h *hook.Hook, l config.ReplyLimits, marker string) {
	t := readTurn(marker, turn{Limit: l.Chat})
	if !t.Judged && h.Payload.Bool(hook.KeyStopHookActive) {
		return
	}
	t.Judged = true
	if n, allow := countWords(h.Payload.String(hook.KeyLastAssistantMessage), t.All), l.Allowance(t.Limit); t.Limit > 0 && n > allow {
		t.OverWords, t.OverLimit, t.OverAllow = n, t.Limit, allow
	}
	writeTurn(marker, t)
}

// chatCeiling is the target a turn has unless its prompt sets another,
// said once at SessionStart; "" when chat replies have none.
func chatCeiling(l config.ReplyLimits) string {
	if l.Chat <= 0 {
		return ""
	}
	return fmt.Sprintf("Reply target: %d words (%s), fenced code excluded, on every turn whose context names no other. "+passTarget+" (skills/kit-rules/reference/output.md section 0).\n", l.Chat, l.Mode, l.Allowance(l.Chat))
}

// turnLimit is what a prompt sets: none for an uncapped command or after a
// detail trigger; a write-* skill's ceiling, code included; the explain
// ceiling after an explain trigger; else the chat one. A leading slash
// command's name isn't a trigger.
func turnLimit(l config.ReplyLimits, prompt string) turn {
	if m := command.FindStringSubmatch(prompt); m != nil && uncapped(l.UncappedCommands, m[1]) {
		return turn{}
	}
	text := command.ReplaceAllString(prompt, "")
	if hasTrigger(text, l.DetailTriggers) {
		return turn{}
	}
	if m := writeCommand.FindStringSubmatch(prompt); m != nil {
		if n, ok := l.Write[m[1]]; ok {
			return turn{Limit: n, All: true}
		}
	}
	if hasTrigger(text, l.ExplainTriggers) {
		return turn{Limit: l.Explain}
	}
	return turn{Limit: l.Chat}
}

// uncapped is whether name, as typed or without its kit: prefix, matches
// one of the patterns, each a name or a glob such as audit-*.
func uncapped(patterns []string, name string) bool {
	bare := strings.TrimPrefix(name, "kit:")
	return slices.ContainsFunc(patterns, func(p string) bool {
		typed, _ := path.Match(p, name)
		short, _ := path.Match(p, bare)
		return typed || short
	})
}

func hasTrigger(text string, triggers []string) bool {
	if len(triggers) == 0 {
		return false
	}
	quoted := make([]string, len(triggers))
	for i, t := range triggers {
		quoted[i] = regexp.QuoteMeta(t)
	}
	// A hyphen joins a compound ("why-not"), so it bounds a trigger like a letter.
	return regexp.MustCompile(`(?i)(?:^|[^\w-])(?:` + strings.Join(quoted, "|") + `)(?:$|[^\w-])`).MatchString(text)
}

// countWords counts the words in text, fenced code only when all. A token
// with no letter or digit (a table's pipes, a bullet, a rule) isn't a word.
// A fence closes only on its own marker; one never closed was prose.
func countWords(text string, all bool) int {
	n, inFence := 0, 0
	for l := range md.Lines(text) {
		switch l.Kind {
		case md.FenceOpen:
			continue
		case md.FenceClose:
			inFence = 0
			continue
		}
		words := 0
		for f := range strings.FieldsSeq(l.Text) {
			if strings.IndexFunc(f, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) >= 0 {
				words++
			}
		}
		if l.Kind == md.Code && !all {
			inFence += words
			continue
		}
		n += words
	}
	return n + inFence
}
