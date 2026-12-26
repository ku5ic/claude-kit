package bashguard

import (
	"cmp"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/bashglob"
	"github.com/ku5ic/claude-kit/go/internal/classify"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/guard"
)

// searcher is how a command that searches folders reads its options: those that
// take a value, those that limit which files it searches, by the kind of each,
// and the short ones that may come before one of those in its cluster.
type searcher struct {
	options wrapperSpec
	limits  map[string]string
	bools   string
}

// searchers are the commands searchesTree knows, git's as git grep.
var searchers = func() map[string]searcher {
	rg := searcher{options: wrapperSpec{values: []string{"-f", "-g", "--file", "--glob", "--hostname-bin", "--iglob", "--ignore-file", "--pre", "--pre-glob"}}, limits: maps.Clone(globFlags)}
	maps.Copy(rg.limits, map[string]string{"-t": "type", "--type": "type", "-T": "type-not", "--type-not": "type-not", "--type-add": "type-add"})
	for flag, takesValue := range rgFlags {
		switch short := len(flag) == 1; {
		case takesValue && short:
			rg.options.values = append(rg.options.values, "-"+flag)
		case takesValue:
			rg.options.values = append(rg.options.values, "--"+flag)
		case short:
			rg.bools += flag
		}
	}
	grep := searcher{options: wrapperSpec{values: []string{"-A", "-B", "-C", "-D", "-d", "-e", "-f", "-m", "--after-context", "--before-context", "--binary-files",
		"--context", "--devices", "--directories", "--exclude", "--exclude-dir", "--exclude-from", "--file", "--group-separator", "--include", "--label",
		"--max-count", "--regexp"}}, limits: maps.Clone(globFlags)}
	maps.Copy(grep.limits, map[string]string{"--exclude": "glob-not", "--exclude-dir": "glob-not"})
	ag := searcher{options: wrapperSpec{values: []string{"-A", "-B", "-C", "-G", "-m", "-p", "-W", "--after", "--before", "--color-line-number", "--color-match",
		"--color-path", "--context", "--depth", "--file-search-regex", "--ignore", "--ignore-dir", "--max-count", "--pager", "--path-to-ignore", "--width", "--workers"}}}
	return map[string]searcher{"rg": rg, "grep": grep, "egrep": grep, "fgrep": grep, "git grep": grep, "ag": ag}
}()

// searchesTree is whether c prints what it finds in each file of a folder. rg
// --files and ag -g print only names.
func (c *command) searchesTree() bool {
	args := c.values()
	switch c.name {
	case "rg":
		return !slices.Contains(args, "--files")
	case "ag":
		return !slices.ContainsFunc(args, func(v string) bool { return strings.HasPrefix(v, "-g") })
	case "grep", "egrep", "fgrep", "git":
		return grepsTree(c.name, args)
	}
	return false
}

// searched is each path c searches whole, and the folder it runs in when it
// names none and nothing feeds its stdin.
func (c *command) searched() []Word {
	if !c.searchesTree() {
		return nil
	}
	name, args, here := c.name, c.values(), "."
	if name == "git" {
		_, args, here = classify.GitSubcommand(args)
		name = "git grep"
	}
	paths := operandsPast(args, searchers[name].options)
	if _, given := withoutPatternFlags(name, args); !given {
		if len(paths) == 0 {
			return nil // it only prints its help or version
		}
		paths = paths[1:]
	}
	if len(paths) > 0 {
		return c.naming(c.args, paths)
	}
	// xargs and fd add paths the guard can't see.
	if c.st.partial && !c.st.script || c.st.fed(c.source()) {
		return nil
	}
	return []Word{quotedWord(cmp.Or(here, "."))}
}

// fed is whether call, one of the segment being checked, gets its stdin from a
// pipe, a file, or a heredoc, its own or that of a compound around it.
func (st *state) fed(call Call) bool {
	if feeds(call) {
		return true
	}
	if len(call.Words) == 0 {
		return false
	}
	return slices.ContainsFunc(st.segs, func(seg Segment) bool {
		return slices.ContainsFunc(seg.flows, func(flow []staged) bool {
			// A flow's copy of a call shares its words.
			at := slices.IndexFunc(flow, func(s staged) bool { return len(s.Words) > 0 && &s.Words[0] == &call.Words[0] })
			return at >= 0 && slices.ContainsFunc(flow, func(s staged) bool {
				return s.stage/stagesPerSide < flow[at].stage/stagesPerSide || s.stage < flow[at].stage && feeds(s.Call)
			})
		})
	})
}

// feeds is whether call's own redirects surely give it something on stdin.
func feeds(call Call) bool {
	return len(call.Inputs)+len(call.Heredocs) > 0 && !call.otherFD && !slices.ContainsFunc(call.Inputs, func(w Word) bool { return w.Value == "/dev/null" })
}

// limit is one option that limits a search to some files, or with out, leaves
// some out.
type limit struct {
	value string
	out   bool
}

// limits are the globs and the file types c limits its search by.
func (c *command) limits() (files, types []limit) {
	search := searchers[c.name]
	walkFlags(c.values(), search.limits, search.bools, func(kind, value string) {
		switch kind {
		case "glob":
			glob, out := strings.CutPrefix(value, "!")
			files = append(files, limit{glob, out})
		case "glob-not":
			files = append(files, limit{value, true})
		case "type", "type-not":
			types = append(types, limit{value, kind == "type-not"})
		case "type-add":
			types = append(types, limit{anyType, false})
		}
	})
	return files, types
}

// letsIn is whether a search with limits may read a file that matches says each
// names: the last one that does decides, as in rg and GNU grep.
func letsIn(limits []limit, matches func(limit) bool) bool {
	in := !slices.ContainsFunc(limits, func(l limit) bool { return !l.out })
	for _, l := range limits {
		// One the guard can't read may let anything in.
		unread := strings.ContainsAny(l.value, "$`")
		if unread && !l.out || !unread && matches(l) {
			in = !l.out
		}
	}
	return in
}

// names is whether l, a glob, may match the file at path, name from the folder
// searched. One that leaves files out counts only when it surely does, by the
// plain name of the file or of a folder it's in.
func (l limit) names(path, name string) bool {
	alts, ok := bashglob.Braces(l.value)
	if l.out {
		return ok && slices.ContainsFunc(strings.Split(name, "/"), func(part string) bool { return bashglob.MatchAny(alts, part) })
	}
	return !ok || posixClass.MatchString(l.value) || slices.ContainsFunc(alts, func(alt string) bool {
		file := filepath.Base(name)
		if strings.Contains(alt, "/") {
			alt, file = "*/"+strings.TrimPrefix(alt, "/"), path
		}
		return bashglob.Match(strings.ToLower(alt), strings.ToLower(file))
	})
}

// anyType is rg's type for every file it has a type for.
const anyType = "all"

// credentialTypes are the globs of each rg type (rg 16, rg --type-list) that a
// credential file's name may match.
var credentialTypes = map[string][]string{
	anyType:  {"*"},
	"config": {"*.cfg", "*.conf", "*.config", "*.ini"},
	"json":   {"*.json"},
	"toml":   {"*.toml"},
	"txt":    {"*.txt"},
	"yaml":   {"*.yaml", "*.yml"},
}

// foldersNamed is each folder words may name, in any directory the shell may
// be in: a glob's are those it matches now.
func (st *state) foldersNamed(words []Word) []string {
	var out []string
	for _, w := range words {
		if !globs(w) {
			out = append(out, st.everywhere(w.Value)...)
			continue
		}
		hits, _ := st.expandGlob(w.Value)
		out = append(out, slices.DeleteFunc(hits, func(hit string) bool { return !fsx.IsDir(hit) })...)
	}
	return out
}

// asksWideSearch asks when c searches one of folders, outside the session's
// project, and may read a credential file further down in it.
func (c *command) asksWideSearch(folders []string) {
	files, types := c.limits()
	for _, folder := range folders {
		for _, name := range guard.CredentialsBelow(c.st.cfg, c.st.home, folder) {
			path := filepath.Join(folder, name)
			if !letsIn(files, func(l limit) bool { return l.names(path, name) }) ||
				!letsIn(types, func(l limit) bool { return bashglob.MatchAny(credentialTypes[l.value], filepath.Base(name)) }) {
				continue
			}
			if !c.st.inProject(folder) {
				c.st.ask(c.name+" searches a folder that holds "+path+", a credential file, and prints the lines that match; confirm it, or search a folder further down", "wide-search")
			}
			break
		}
	}
}

// inProject is whether folder is in the work tree the session runs in.
func (st *state) inProject(folder string) bool {
	top := git.Toplevel(resolveDir(st.home, "/", st.h.Payload.Cwd()))
	return top != "" && fsx.Within(guard.FoldCase(top), guard.FoldCase(fsx.PhysicalPath(filepath.Clean(folder))))
}
