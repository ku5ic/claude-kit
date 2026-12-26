package bashguard

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/classify"
	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/guard"
)

// gitAdd asks before staging a credential file: a commit carries it into
// history, where taking it out means a rewrite and a key rotation.
func (c *command) gitAdd(args []string, dir string) error {
	if here := c.st.here(); here != "" {
		defer func(was dirs) { c.st.dirs = was }(c.st.dirs)
		c.st.cwd, c.st.lost = here, false
	}
	dir = c.st.repoTop(c.st.expandPwd(dir))
	has := optionTest(args)
	// -u and -p take only files git tracks, and -n stages nothing.
	sweeps := !has("unp", "--update", "--dry-run", "--patch")
	named, specs, unread := c.addPaths(args, dir, sweeps)
	i := slices.IndexFunc(named, func(p string) bool {
		return guard.IsSensitive(c.st.cfg, c.st.home, c.st.abs(unquote(p)))
	})
	var file string
	switch {
	case unread != "":
		c.st.ask("git add takes its paths from a list guard-bash can't read ("+unread+"), so it could stage a credential file unseen; confirm what the list holds", "git-add-credential")
	case i >= 0:
		file = named[i]
	case sweeps && (len(named) > 0 || has("A", "--all")):
		var listed bool
		if file, listed = c.looseCredential(specs, len(named) == 0, dir, has("f", "--force")); !listed {
			c.st.ask("guard-bash can't list what this git add takes, so it could stage a credential file unseen; confirm the files it stages", "git-add-credential")
		}
	}
	if file != "" {
		c.st.ask("git add stages "+file+", a credential file, and a commit would carry it into history; confirm it belongs in the repo", "git-add-credential")
	}
	return nil
}

// looseCredential is the first untracked credential file, from the repo's
// top, that git add with specs, or with all the whole tree, run in dir, would
// sweep in; "" for none, or where the guard can't tell. With force, one git
// ignores counts too. listed is false when git can't list the files, though it
// may still add them.
func (c *command) looseCredential(specs []string, all bool, dir string, force bool) (file string, listed bool) {
	if !c.st.placed(dir) {
		return "", true
	}
	dir = fsx.PhysicalPath(filepath.Clean(c.st.abs(dir)))
	top, list, done := c.st.listRoot(dir)
	defer done()
	if top == "" {
		return "", true
	}
	refused := func(spec string) bool { return spec == "" || outside(top, dir, spec) }
	// Only some shells match .. with .*, and git refuses one above the repo, so
	// what a word expands to there is left out.
	if slices.ContainsFunc(c.args, func(w Word) bool { return !w.literal }) {
		specs = slices.DeleteFunc(specs, refused)
	}
	switch {
	case all || len(specs) > maxSpecs || len(strings.Join(specs, " ")) > maxSpecBytes:
		dir, specs = top, nil
	case len(specs) == 0:
		return "", true
	}
	list = append(list, "ls-files", "-z", "--full-name", "--others")
	if !force {
		list = append(list, "--exclude-standard")
		for _, pattern := range c.st.ignoredFirst(top) {
			list = append(list, "--exclude="+pattern)
		}
	}
	files, err := git.Paths(dir, append(append(list, "--"), specs...)...)
	for _, f := range files {
		if guard.SensitiveOutsideScratch(c.st.cfg, c.st.h.Paths, c.st.home, filepath.Join(top, f)) {
			return f, true
		}
	}
	return "", err == nil || slices.ContainsFunc(specs, refused)
}

// outside is whether git add, run in dir, refuses spec as out of the repo at
// top: a relative one by its text alone, though it may lead back in, and an
// absolute one past its symlinks too.
func outside(top, dir, spec string) bool {
	if filepath.IsAbs(spec) {
		return !slices.ContainsFunc([]string{filepath.Clean(spec), fsx.ResolvedParent(spec)}, func(name string) bool {
			return fsx.Within(guard.FoldCase(top), guard.FoldCase(name))
		})
	}
	return fsx.Within(top, dir) && fsx.Within("..", filepath.Join(fsx.Rel(top, dir), spec))
}

// optionTest reports whether args, up to a "--", hold one of the long
// options, cut short or not, or a short cluster with one of the letters.
func optionTest(args []string) func(letters string, long ...string) bool {
	if i := slices.Index(args, "--"); i >= 0 {
		args = args[:i]
	}
	return func(letters string, long ...string) bool {
		return slices.ContainsFunc(args, func(a string) bool {
			return shortCluster(a, letters) || slices.ContainsFunc(long, func(l string) bool { return abbrevOf(a, l) })
		})
	}
}

// listRoot is the work tree a git add in dir lists untracked files from,
// "" where the guard can't tell, and the git options that reach it. A repo
// a git init earlier in the command makes, outside the one git finds, is
// listed through an empty repo, which done removes.
func (st *state) listRoot(dir string) (top string, list []string, done func()) {
	top = git.Toplevel(dir)
	made := st.madeRepo(dir)
	if made == "" || top != "" && fsx.Within(made, top) {
		return top, nil, func() {}
	}
	empty, remove := emptyRepo()
	return made, []string{"--git-dir=" + empty, "--work-tree=" + made}, remove
}

// ignoredFirst is the patterns the command's earlier redirects into the
// .gitignore at top leave in it, which git can't read yet: each line an echo,
// printf, or heredoc writes, after the undoing of those a > replaces. Only a
// write that surely ran by the git add counts.
func (st *state) ignoredFirst(top string) []string {
	ignore := fsx.PhysicalPath(filepath.Join(top, ".gitignore"))
	var patterns []string
	for i, seg := range st.segs[:st.at] {
		if !surelyRan(st.segs, i, st.at) {
			continue
		}
		for _, call := range seg.Calls {
			at := slices.IndexFunc(call.Redirs, func(r Redir) bool { return fsx.PhysicalPath(st.from(i, r.Target.Value)) == ignore })
			if at < 0 {
				continue
			}
			text, known := printed(call)
			if known && !strings.Contains(call.Redirs[at].Op, ">>") {
				patterns = undone(ignore)
			}
			for line := range strings.SplitSeq(strings.ReplaceAll(text, `\n`, "\n"), "\n") {
				if strings.TrimSpace(line) != "" {
					patterns = append(patterns, line)
				}
			}
		}
	}
	return patterns
}

// surelyRan is whether segment i of segs has run by the time segment at
// runs: it's at itself, it always runs, or every joint from the head of its
// list through at is &&. a || b && c runs c without b.
func surelyRan(segs []Segment, i, at int) bool {
	seg := segs[i]
	return i == at || !seg.conditional && seg.loop == 0 || andedOn(segs, i, at)
}

// andedOn is whether every joint from the head of segment i's list through at
// is &&.
func andedOn(segs []Segment, i, at int) bool {
	for head := i - 1; head >= 0; head-- {
		if seg := segs[head]; !seg.subshell && !seg.conditional {
			return andChain(segs, head, at)
		}
	}
	return false
}

// undone is, for each pattern in the .gitignore at path, the one that takes
// it back. Given on git's command line, that outranks every ignore file, so
// a file another of them ignores by the same pattern reads as loose too.
func undone(path string) []string {
	data, _ := os.ReadFile(path)
	var out []string
	for line := range strings.Lines(string(data)) {
		line = strings.TrimRight(line, "\r\n")
		if strings.TrimSpace(line) != "" && line[0] != '#' && line[0] != '!' {
			out = append(out, "!"+line)
		}
	}
	return out
}

// from is p as an absolute path, read from where segment i ran; "" when
// that's relative to a directory the guard can't tell.
func (st *state) from(i int, p string) string {
	if p = fsx.Abs(st.ran[i], st.expand(p)); filepath.IsAbs(p) {
		return p
	}
	return ""
}

// printed is the text call writes: an echo's words on one line, a printf's
// format when it has no conversion, or its arguments one to a line for %s\n,
// and any heredoc. A redirect alone writes none. known is false for any
// other.
func printed(call Call) (text string, known bool) {
	i := lead(call.Words)
	if i >= len(call.Words) {
		return "", true
	}
	args := values(call.Words[i+1:])
	lines := call.Heredocs
	switch commandName(call.Words[i].Value) {
	case "echo":
		for len(args) > 0 && shortCluster(args[0], "neE") {
			args = args[1:]
		}
		lines = []string{strings.Join(args, " ")}
	case "printf":
		switch {
		case len(args) == 0:
			lines = nil
		case !strings.Contains(strings.ReplaceAll(args[0], "%%", ""), "%"):
			lines = args[:1]
		case args[0] == `%s\n`:
			lines = args[1:]
		default:
			lines = nil
		}
	}
	return strings.Join(lines, "\n"), len(lines) > 0
}

// initValued are the options of git init whose value is the next word.
var initValued = nameSet("-b", "--initial-branch", "--template", "--separate-git-dir", "--object-format", "--ref-format")

// madeRepo is the deepest directory holding dir that a git init earlier in
// the command makes a repo in, "" for none.
func (st *state) madeRepo(dir string) string {
	made := ""
	for i, seg := range st.segs[:st.at] {
		for _, call := range seg.Calls {
			at := lead(call.Words)
			if at >= len(call.Words) || commandName(call.Words[at].Value) != "git" {
				continue
			}
			sub, args, in := classify.GitSubcommand(values(call.Words[at+1:]))
			if sub != "init" {
				continue
			}
			top := st.from(i, fsx.Abs(st.expand(in), st.expand(initTarget(args))))
			if top == "" {
				continue
			}
			if top = fsx.PhysicalPath(top); fsx.Within(top, dir) && len(top) > len(made) {
				made = top
			}
		}
	}
	return made
}

// initTarget is the directory a git init with args names, "" for none.
func initTarget(args []string) string {
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case initValued[a] || shortCluster(a, "b") && strings.HasSuffix(a, "b"):
			i++
		case !strings.HasPrefix(a, "-"):
			return a
		}
	}
	return ""
}

// emptyRepo is an empty repo standing in for one a git init will make, since
// git lists files only for a repo; "", which git refuses to list for, when it
// can't be made. remove deletes it.
func emptyRepo() (dir string, remove func()) {
	dir, err := os.MkdirTemp("", "kit-git-add-")
	if err != nil {
		return "", func() {}
	}
	remove = func() { _ = os.RemoveAll(dir) }
	if _, err := git.Output(dir, "init", "-q", "--bare"); err != nil {
		return "", remove
	}
	return dir, remove
}

// passed is whether git gets w, expanded as spec, as it's written, with
// nothing left for the shell to expand.
func passed(w Word, spec string) bool {
	return !strings.Contains(spec, "$") && (w.literal || !strings.ContainsAny(spec, "*?[{`"))
}
