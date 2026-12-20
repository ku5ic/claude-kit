package bashguard

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/classify"
	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/guard"
)

// gitAdd asks before staging a credential file: a commit carries it into
// history, where taking it out means a rewrite and a key rotation.
func (c *command) gitAdd(args []string, dir string) error {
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
	if !c.st.placed(dir) {
		return ""
	}
	dir = c.st.abs(dir)
	options := values(args)
	if i := slices.Index(options, "--"); i >= 0 {
		options = options[:i]
	}
	has := func(letters string, long ...string) bool {
		return slices.ContainsFunc(options, func(a string) bool { return slices.Contains(long, a) || shortCluster(a, letters) })
	}
	// -u and -p take only files git tracks, and -n stages nothing.
	if has("unp", "--update", "--dry-run", "--patch") {
		return ""
	}
	specs := c.pathspecs(args)
	if len(specs) == 0 && (len(nonOptions(values(args))) > 0 || !has("A", "--all")) {
		return ""
	}
	var list []string
	top := git.Toplevel(dir)
	if top == "" {
		empty, remove := c.st.unmadeRepo()
		if empty == "" {
			return ""
		}
		defer remove()
		top, list = dir, []string{"--git-dir=" + empty, "--work-tree=" + dir}
	}
	if len(specs) == 0 {
		dir = top
	}
	list = append(list, "ls-files", "-z", "--full-name", "--others")
	if !has("f", "--force") {
		list = append(list, "--exclude-standard")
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

// unmadeRepo is an empty repo standing in for the one a git init earlier in
// the command will make, since git lists files only for a repo; "" when the
// command has none. remove deletes it.
func (st *state) unmadeRepo() (dir string, remove func()) {
	inits := func(call Call) bool {
		i := lead(call.Words)
		if i >= len(call.Words) || baseName(call.Words[i].Value) != "git" {
			return false
		}
		sub, _, _ := classify.GitSubcommand(values(call.Words[i+1:]))
		return sub == "init"
	}
	if !slices.ContainsFunc(st.segs[:st.at], func(seg Segment) bool { return slices.ContainsFunc(seg.Calls, inits) }) {
		return "", nil
	}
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
		if !strings.Contains(spec, "$") && (w.literal || !strings.ContainsAny(spec, "*?[{`")) {
			out = append(out, spec)
		}
	}
	return out
}
