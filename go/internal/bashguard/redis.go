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

// lineEscapes are the line ends echo and printf write for an escape.
var lineEscapes = strings.NewReplacer(`\n`, "\n", `\r`, "\r")

// pipedToRedis blocks a destructiveRedis command that an echo, a printf, a
// heredoc, or a < earlier in flow feeds a redis-cli.
func (st *state) pipedToRedis(flow []staged) error {
	for _, s := range flow {
		if c := s.command(); c.name != "redis-cli" || !redisRunsStdin(c.values()) {
			continue
		}
		for _, from := range flow {
			text := slices.Concat(from.Heredocs, values(from.Inputs))
			if c := from.command(); c.name == "echo" || c.name == "printf" {
				text = append(text, lineEscapes.Replace(strings.Join(c.values(), " ")))
			}
			if from.stage < s.stage && redisDestroys(text) {
				return st.h.Block(redisBlock, "redis-destructive")
			}
		}
	}
	return nil
}
