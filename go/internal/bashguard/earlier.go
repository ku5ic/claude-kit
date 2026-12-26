package bashguard

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/classify"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/guard"
)

// changes is what a command's parts so far change, each path as placeKey has it:
// unnamed is each file a diff changes and each folder an archive goes into, and
// named, read once walked is true, what every writer in the command names.
type changes struct {
	unnamed []string
	named   []namedWrite
	walked  bool
}

// namedWrite is one path of WriteTargets, with its call's place in the command.
type namedWrite struct {
	path        string
	start, loop int
}

// earlier is what a command changes before one of its calls runs, or beside it in
// a loop: text for writtenBefore, and unnamed and named as changes has them. none
// is whether nothing that may write runs there.
type earlier struct {
	text           string
	unnamed, named []string
	none           bool
}

// placeKey is path, absolute, as every spelling of it that names one file reads.
func placeKey(path string) string { return guard.FoldCase(fsx.PhysicalPath(filepath.Clean(path))) }

// outermost is the state of the whole command, which holds its changes, and the
// call of it that u is or runs in.
func (u unnamed) outermost() (*state, Call) {
	st, call := u.st, u.call
	for ; st.outer != nil; st = st.outer {
		call = lastCall(st.outer.segs[st.outer.at])
	}
	return st, call
}

// earlier is what the command changes before u.
func (u unnamed) earlier() earlier {
	st, call := u.outermost()
	if !st.changes.walked {
		st.changes.walked = true
		for _, f := range writtenFiles(st.cmd, st.home, st.h.Payload.Cwd(), st.h.Shell) {
			st.changes.named = append(st.changes.named, namedWrite{placeKey(f.path), f.start, f.loop})
		}
	}
	first := earlier{text: u.textBefore(), unnamed: slices.Clip(st.changes.unnamed)}
	loop := st.segs[st.at].loop
	for _, w := range st.changes.named {
		if w.start < call.start || loop != 0 && w.loop == loop && w.start != call.start {
			first.named = append(first.named, w.path)
		}
	}
	first.none = first.text == "" && len(first.unnamed)+len(first.named) == 0 && loop == 0 && u.st.segs[u.st.at].loop == 0
	return first
}

// willChange records paths, absolute, that u changes and doesn't name.
func (u unnamed) willChange(paths []string) {
	st, _ := u.outermost()
	for _, path := range paths {
		st.changes.unnamed = append(st.changes.unnamed, placeKey(path))
	}
}

// changes is whether e holds file, absolute, or a folder it's in.
func (e earlier) changes(file string) bool {
	key := placeKey(file)
	return slices.ContainsFunc(slices.Concat(e.unnamed, e.named), func(path string) bool { return fsx.Within(path, key) })
}

// mayMake is whether name, a copy's source that isn't on disk, may be there once the
// copy runs: something before it may write, or name is on another host.
func (e earlier) mayMake(name string) bool { return !e.none || strings.Contains(name, ":") }

// under is each path of e below folder, absolute, by its path from there. whole is
// whether e may change anything in folder.
func (e earlier) under(folder string) (rests []string, whole bool) {
	key := placeKey(folder)
	for _, path := range slices.Concat(e.unnamed, e.named) {
		if path != key && fsx.Within(key, path) {
			rests = append(rests, strings.TrimPrefix(path[len(key):], "/"))
		}
	}
	return rests, slices.Contains(e.named, key) || slices.ContainsFunc(e.unnamed, func(path string) bool { return fsx.Within(path, key) })
}

// textBefore is the source of each call that runs before u or beside it, and
// that with its pinned variables read, for writtenBefore. A call that only
// reads what it names is left out.
func (u unnamed) textBefore() string {
	var b strings.Builder
	for st := u.st; st != nil; st = st.outer {
		for at, seg := range st.segs[:st.at+1] {
			for _, call := range seg.Calls {
				if at == st.at && (st != u.st || call.start == u.call.start) || onlyReadsNamed(call) {
					continue
				}
				words := values(call.Words)
				words = append(words, redirectFiles(call.Redirs)...)
				text := strings.Join(words, "\n")
				b.WriteString(text + "\n" + st.expandPins(text) + "\n")
			}
		}
	}
	return b.String()
}

// onlyReadsNamed is whether call writes no file it names: it only reads them,
// moves the shell, sets variables, or applies them as diffs.
func onlyReadsNamed(call Call) bool {
	if len(redirectFiles(call.Redirs)) > 0 {
		return false
	}
	c := staged{Call: call}.command()
	sub := ""
	if c.name == "git" {
		sub, _, _ = classify.GitSubcommand(c.values())
	}
	return c.name == "" || classify.PureReaders[c.name] || movesDir(c.name) || sub == "apply" || sub == "am"
}
