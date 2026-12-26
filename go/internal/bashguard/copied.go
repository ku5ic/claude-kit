package bashguard

import (
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/bashglob"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/guard"
)

// excludes is each pattern an rsync that u is leaves files out by, none for one
// that takes some back in.
func (u unnamed) excludes(spec wrapperSpec) []string {
	args := u.values()
	backIn := slices.Concat(optionValues(args, spec, "", "--include"), optionValues(args, spec, "", "--include-from"), optionValues(args, spec, "-f", "--filter"))
	if u.name != "rsync" || len(backIn) > 0 || givesFlag(args, spec, 'F', "") {
		return nil
	}
	var out []string
	for _, value := range optionValues(args, spec, "", "--exclude") {
		alts := []string{value}
		quoted := slices.ContainsFunc(u.args, func(w Word) bool { return w.literal && strings.HasSuffix(w.Value, value) })
		switch {
		case strings.HasPrefix(value, "+ "), value == "!":
			// rsync reads one as an include, and the other as an end to those before it.
			return nil
		case !quoted && strings.Contains(value, ","):
			alts, _ = bashglob.Braces(value)
		}
		out = append(out, alts...)
	}
	return out
}

// folderCopy is one folder a copy puts over another, by absolute path. known is
// whether from holds on disk what it will when the copy runs, less added, the
// files the command puts there first. excludes are the patterns it leaves files
// out by, and whole is whether they start at from itself.
type folderCopy struct {
	from, to        string
	known, whole    bool
	added, excludes []string
}

// left is whether c surely leaves out the file at rest, a path in from.
func (c folderCopy) left(rest string) bool {
	parts := strings.Split(rest, "/")
	return slices.ContainsFunc(c.excludes, func(pattern string) bool {
		name, anchored := strings.CutPrefix(pattern, "/")
		name, folder := strings.CutSuffix(name, "/")
		if strings.ContainsAny(name, `/[\`) || anchored && !c.whole {
			return false
		}
		at := slices.IndexFunc(parts, func(part string) bool { return bashglob.Match(name, part) })
		if at < 0 || anchored && at > 0 {
			return false
		}
		return !folder || at < len(parts)-1 || fsx.IsDir(filepath.Join(c.from, rest)) || fsx.IsDir(filepath.Join(c.to, rest))
	})
}

// holds is whether c may copy a file or folder at rest, a path in it.
func (c folderCopy) holds(rest string) bool {
	key := guard.FoldCase(rest)
	return !c.left(rest) && (!c.known || existsAt(filepath.Join(c.from, rest)) ||
		slices.ContainsFunc(c.added, func(added string) bool { return fsx.Within(key, added) || fsx.Within(added, key) }))
}

// liveUnderAdded is liveUnder for the files the command puts in c's folder first.
func (st *state) liveUnderAdded(c folderCopy) (file, rule string) {
	for _, added := range c.added {
		for i, char := range added + "/" {
			if char != '/' {
				continue
			}
			if rule := st.liveAt(c, added[:i]); rule != "" {
				return filepath.Join(c.to, added[:i]), rule
			}
		}
	}
	return "", ""
}

// isGit is whether file's own name is .git.
func isGit(file string) bool { return guard.FoldCase(path.Base(file)) == ".git" }

// liveAt is the rule for the file c puts something over at rest, a path in it: a
// .git, a lockfile, a credential file, or a Claude Code settings file, there now.
func (st *state) liveAt(c folderCopy, rest string) string {
	to := filepath.Join(c.to, rest)
	name := guard.FoldCase(path.Base(rest))
	named := isGit(rest) || guard.IsGuardedLockfile(st.cfg, rest) || guard.FoldCase(filepath.Base(filepath.Dir(to))) == ".claude" ||
		slices.ContainsFunc(st.cfg.SensitivePaths, func(entry string) bool {
			return !strings.Contains(entry, "/") && bashglob.Match(guard.FoldCase(entry), name)
		})
	if !named || c.left(rest) || !existsAt(to) {
		return ""
	}
	if isGit(rest) {
		to += "/" + probe
	}
	return st.protectedRule(to)
}
