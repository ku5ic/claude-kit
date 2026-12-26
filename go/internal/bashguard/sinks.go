package bashguard

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/guard"
)

// networkSinks are commands that send what they read to another host.
var networkSinks = map[string]bool{"curl": true, "wget": true, "nc": true, "ncat": true, "netcat": true, "socat": true, "ssh": true}

// dirToNetwork asks before a command sends a whole directory to another
// host: rsync or scp to a host:path, or tar or zip piped into a network
// sink. Only a directory that is the working directory or holds it, or
// one with a credential file at its top, counts, so a deploy of dist/
// passes. A local copy (cp -r . /tmp/x) moves nothing off the machine.
func (st *state) dirToNetwork(seg Segment) {
	for ci, call := range seg.Calls {
		i := lead(call.Words)
		if i >= len(call.Words) {
			continue
		}
		name, args := commandName(call.Words[i].Value), values(call.Words[i+1:])
		var dir string
		switch {
		case name == "rsync" || name == "scp":
			ops := nonOptions(args)
			if len(ops) < 2 || !remote(ops[len(ops)-1]) {
				continue
			}
			dir = st.firstWholeDir(ops[:len(ops)-1])
		case name == "tar" && creates(args) || name == "zip":
			if !st.callsAny(seg.Calls[ci+1:], networkSinks) && !st.sentOn(call) {
				continue
			}
			dir = st.firstWholeDir(nonOptions(args))
		}
		if dir != "" {
			st.ask(fmt.Sprintf("%s sends %s, the project or a directory holding a credential file, to another host; confirm", name, dir), "network-sink")
		}
	}
}

// sentOn is whether a pipeline with a compound side takes what call prints
// to a network sink: (tar c .) | nc h 1.
func (st *state) sentOn(call Call) bool {
	return slices.ContainsFunc(st.segs, func(seg Segment) bool {
		return slices.ContainsFunc(seg.flows, func(flow []staged) bool {
			at := slices.IndexFunc(flow, func(s staged) bool { return s.start == call.start && s.end == call.end })
			return at >= 0 && slices.ContainsFunc(flow[at:], func(s staged) bool {
				return s.stage > flow[at].stage && st.callsAny([]Call{s.Call}, networkSinks)
			})
		})
	})
}

// runsAny is whether one of calls runs a command in names.
func runsAny(calls []Call, names map[string]bool) bool {
	return slices.ContainsFunc(calls, func(c Call) bool {
		i := lead(c.Words)
		return i < len(c.Words) && names[commandName(c.Words[i].Value)]
	})
}

// callsAny is whether one of calls runs a command in names, or calls a function
// that does.
func (st *state) callsAny(calls []Call, names map[string]bool) bool {
	return runsAny(calls, names) || slices.ContainsFunc(calls, func(c Call) bool {
		return slices.ContainsFunc(st.programsOf(c), func(name string) bool { return names[name] })
	})
}

// firstWholeDir is the first of ops naming a directory that is the
// working directory or holds it, or has a credential file at its top; ""
// when none does.
func (st *state) firstWholeDir(ops []string) string {
	for _, op := range ops {
		p := filepath.Clean(st.abs(unquote(op)))
		if !fsx.IsDir(p) {
			continue
		}
		if fsx.Within(p, st.cwd) {
			return op
		}
		entries, _ := os.ReadDir(p)
		if slices.ContainsFunc(entries, func(e os.DirEntry) bool {
			return guard.IsSensitive(st.cfg, st.home, filepath.Join(p, e.Name()))
		}) {
			return op
		}
	}
	return ""
}

// remote is true for an rsync or scp operand on another host: host:path,
// user@host:path, host::module, or rsync://.
func remote(op string) bool {
	if strings.HasPrefix(op, "rsync://") {
		return true
	}
	host, _, ok := strings.Cut(op, ":")
	return ok && host != "" && !strings.Contains(host, "/")
}

// creates is true for a tar that writes an archive: -c, --create, or a c
// in its first word's letters (tar czf, tar -czf).
func creates(args []string) bool {
	for k, a := range args {
		switch {
		case a == "--create":
			return true
		case strings.HasPrefix(a, "--"):
		case strings.HasPrefix(a, "-") || k == 0:
			if strings.Contains(a, "c") {
				return true
			}
		}
	}
	return false
}
