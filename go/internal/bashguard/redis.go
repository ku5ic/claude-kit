package bashguard

import (
	"regexp"
	"slices"
	"strings"
)

// redisBlock blocks a destructiveRedis command.
const redisBlock = "destructive redis-cli command"

// destructiveRedis is the command alone or quoted in a script, never part of a
// key or pattern such as flushall:count.
var destructiveRedis = regexp.MustCompile(`(?i)(^|[^\w:.*-])(FLUSHALL|FLUSHDB|CONFIG\s+SET|DEBUG\s+SLEEP)([^\w:.*-]|$)`)

// redisDestroys is whether words hold a destructiveRedis command.
var redisDestroys = joined(destructiveRedis)

// redisRunsStdin is whether redis-cli, given words, runs each line of its
// stdin as a command: -x and -X make the whole of it one argument of the
// command after them.
func redisRunsStdin(words []string) bool {
	i := slices.IndexFunc(words, func(w string) bool { return w == "-x" || w == "-X" })
	return i < 0 || i == len(words)-1
}

var (
	// textEscapes are the escapes of echo and printf that the guard decodes, and
	// otherEscape any other, which may spell a letter.
	textEscapes = strings.NewReplacer(`\\`, `\`, `\n`, "\n", `\r`, "\r", `\t`, "\t")
	otherEscape = regexp.MustCompile(`^(?:[^\\]|\\[^abcefvxuUE0-7])*\\[abcefvxuUE0-7]`)
)

// pipedToRedis blocks a destructiveRedis command that an echo, a printf, a
// heredoc, or a < earlier in flow feeds a redis-cli, or its own heredoc does. It
// asks when the guard can't read all of that text.
func (st *state) pipedToRedis(flow []staged) error {
	for i, s := range flow {
		if c := s.command(); c.name != "redis-cli" || !redisRunsStdin(c.values()) {
			continue
		}
		for j, from := range flow {
			if from.stage >= s.stage && i != j {
				continue
			}
			texts, unread := st.passedOn(from)
			if slices.ContainsFunc(texts, destructiveRedis.MatchString) {
				return st.h.Block(redisBlock, "redis-destructive")
			}
			if unread {
				st.ask("guard-bash can't read all of the text redis-cli gets here, so a command that deletes data would go unchecked; confirm it", "computed-command")
			}
		}
	}
	return nil
}

// passedOn is each text that s passes on from its heredocs, a <, or its own words
// as an echo or a printf, once the variables in it are read. unread is whether
// some of it can't be.
func (st *state) passedOn(s staged) (texts []string, unread bool) {
	texts = slices.Concat(s.Heredocs, values(s.Inputs))
	for _, text := range texts {
		word := Word{Value: text}
		if s.builtHere || processSubstitution(text) {
			texts = append(texts, st.varValues(st.segs[st.at], word)...)
			unread = unread || st.unreadArg(word)
		}
	}
	c := s.command()
	if c.name != "echo" && c.name != "printf" {
		return texts, unread
	}
	for _, words := range st.expandedArgs(c.args, st.h.Shell) {
		text := strings.Join(values(words), " ")
		texts, unread = append(texts, textEscapes.Replace(text)), unread || otherEscape.MatchString(text)
	}
	return texts, unread || slices.ContainsFunc(c.args, st.unreadArg)
}
