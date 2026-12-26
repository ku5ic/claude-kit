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
	named := nonOptions(args)
	i := slices.IndexFunc(named, func(p string) bool {
		return guard.IsSensitive(c.st.cfg, c.st.home, c.st.abs(unquote(p)))
	})
	var file string
	if i >= 0 {
		file = named[i]
	} else {
		file = c.looseCredential(c.args[len(c.args)-len(args):], dir)
	}
	if file != "" {
		c.st.ask("git add stages "+file+", a credential file, and a commit would carry it into history; confirm it belongs in the repo", "git-add-credential")
	}
	return nil
}

// looseCredential is the first untracked credential file, from the repo's
// top, that git add with args, run in dir, would sweep in; "" for none, or
// where the guard can't tell. With -f, one git ignores counts too.
func (c *command) looseCredential(args []Word, dir string) string {
	dir = c.st.repoTop([]Word{{Value: c.st.expandPwd(dir)}})[0].Value
	if !c.st.placed(dir) {
		return ""
	}
	dir = fsx.PhysicalPath(filepath.Clean(c.st.abs(dir)))
	has := optionTest(args)
	// -u and -p take only files git tracks, and -n stages nothing.
	if has("unp", "--update", "--dry-run", "--patch") {
		return ""
	}
	specs := c.pathspecs(args)
	if len(specs) == 0 && (len(nonOptions(values(args))) > 0 || !has("A", "--all")) {
		return ""
	}
	top, list, done := c.st.listRoot(dir)
	defer done()
	if top == "" {
		return ""
	}
	if len(specs) == 0 {
		dir = top
	}
	list = append(list, "ls-files", "-z", "--full-name", "--others")
	if !has("f", "--force") {
		list = append(list, "--exclude-standard")
		for _, pattern := range c.st.ignoredFirst(top) {
			list = append(list, "--exclude="+pattern)
		}
	}
	// A failed listing leaves the add to git, which would fail as well.
	files, _ := git.Paths(dir, append(append(list, "--"), specs...)...)
	for _, f := range files {
		if guard.SensitiveOutsideScratch(c.st.cfg, c.st.h.Paths, c.st.home, filepath.Join(top, f)) {
			return f
		}
	}
	return ""
}

// optionTest reports whether args, up to a "--", hold one of the long
// options, cut short or not, or a short cluster with one of the letters.
func optionTest(args []Word) func(letters string, long ...string) bool {
	options := values(args)
	if i := slices.Index(options, "--"); i >= 0 {
		options = options[:i]
	}
	return func(letters string, long ...string) bool {
		return slices.ContainsFunc(options, func(a string) bool {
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
	if empty == "" {
		return "", nil, func() {}
	}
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
	if seg := segs[i]; i == at || !seg.conditional && seg.loop == 0 {
		return true
	}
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
	switch baseName(call.Words[i].Value) {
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
			if at >= len(call.Words) || baseName(call.Words[at].Value) != "git" {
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
// git lists files only for a repo; "" when it can't be made. remove deletes
// it.
func emptyRepo() (dir string, remove func()) {
	dir, err := os.MkdirTemp("", "kit-git-add-")
	if err != nil {
		return "", nil
	}
	remove = func() { _ = os.RemoveAll(dir) }
	if _, err := git.Output(dir, "init", "-q", "--bare"); err != nil {
		remove()
		return "", nil
	}
	return dir, remove
}

// pathspecs are the operands among args as git gets them. One the shell
// still has to expand is left out: git would read * as every file, dotfiles
// included, where the shell passes only the others.
func (c *command) pathspecs(args []Word) []string {
	var out []string
	for _, w := range nonOptionsOf(c.st.pinWords(args), func(w Word) string { return w.Value }) {
		spec := c.st.expand(c.st.expandPwd(w.Value))
		if passed(w, spec) {
			out = append(out, spec)
		}
	}
	return out
}

// passed is whether git gets w, expanded as spec, as it's written, with
// nothing left for the shell to expand.
func passed(w Word, spec string) bool {
	return !strings.Contains(spec, "$") && (w.literal || !strings.ContainsAny(spec, "*?[{`"))
}
