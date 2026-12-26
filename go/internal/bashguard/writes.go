package bashguard

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/guard"
	"github.com/ku5ic/claude-kit/go/internal/layout"
)

// inPlaceEdit guards sed -i and sd, which is always in place when given a
// file: blocked on a shell rc file, asked on the overlay.
func (c *command) inPlaceEdit() error {
	if c.name != "sd" && !inPlace(c.name, c.values()) {
		return nil
	}
	for _, p := range c.operands() {
		if guard.IsRCFile(c.st.cfg, c.st.home, p) {
			if err := c.block("in-place edit of a shell rc file\n"+layout.KV("do", "edit it in the dotfiles repo"), "rc-inplace-edit"); err != nil {
				return err
			}
		}
		c.st.askKitSwitch(p)
	}
	return nil
}

// rcWrite blocks tee into a shell rc file and cp, mv, or install onto one;
// ln is left alone, as symlinking the dotfiles copy in is the fix.
func (c *command) rcWrite() error {
	var targets []string
	switch c.name {
	case "tee":
		targets = c.operands()
	case "cp", "mv", "install":
		if ops := c.operands(); len(ops) > 1 {
			targets = ops[len(ops)-1:]
		}
	}
	for _, p := range targets {
		if guard.IsRCFile(c.st.cfg, c.st.home, p) {
			return c.block(guard.RCWriteBlock, "rc-redirect")
		}
	}
	return nil
}

// writeFlags holds the commands that write only with one of these
// arguments; without one, they read whatever paths they name.
var writeFlags = map[string]func(string) bool{
	"yq": func(v string) bool {
		flag, _, _ := strings.Cut(v, "=")
		return shortCluster(flag, "is") || strings.HasPrefix(v, "--inplace") || strings.HasPrefix(v, "--split-exp")
	},
	"find": func(v string) bool {
		return v == "-delete" || v == "-fls" || strings.HasPrefix(v, "-exec") || strings.HasPrefix(v, "-ok") || strings.HasPrefix(v, "-fprint")
	},
	// sort takes any unambiguous prefix of a long option (--out=x).
	"sort": func(v string) bool {
		return shortCluster(v, "o") || abbrevOf(v, "--output") || abbrevOf(v, "--compress-program")
	},
	"sg":       sgWriteFlag,
	"ast-grep": sgWriteFlag,
	"fd":       func(v string) bool { return shortCluster(v, "xX") || strings.HasPrefix(v, "--exec") },
	"tree":     func(v string) bool { return shortCluster(v, "oR") },
}

// abbrevOf is true when v, up to any "=", is long or a getopt_long prefix of it.
func abbrevOf(v, long string) bool {
	flag, _, _ := strings.Cut(v, "=")
	return len(flag) > 2 && strings.HasPrefix(long, flag)
}

func sgWriteFlag(v string) bool {
	return shortCluster(v, "Ui") || v == "--update-all" || v == "--interactive"
}

// writes is false only for a writeFlags command run without its write
// arguments; sg new scaffolds files, so it writes too.
func (c *command) writes() bool {
	flag, ok := writeFlags[c.name]
	if !ok {
		return true
	}
	if ops := c.operands(); (c.name == "sg" || c.name == "ast-grep") && len(ops) > 0 && ops[0] == "new" {
		return true
	}
	return slices.ContainsFunc(c.values(), flag)
}

// fileWriters are the commands whose operands include the files they write.
var fileWriters = nameSet("cp", "mv", "tee", "install", "ln", "touch", "mkdir", "rm", "rsync", "truncate", "dd", "patch",
	"chmod", "chown", "unlink", "sponge", "ed", "ex", "vi", "vim", "nvim")

// nameSet is names as a set.
func nameSet(names ...string) map[string]bool {
	set := make(map[string]bool, len(names))
	for _, name := range names {
		set[name] = true
	}
	return set
}

// overlayWrite asks when a known writer names a kit switch
// (guard.KitSwitch): a fileWriters command, an inPlaceScript, a writeFlags command
// with its flags, or git through checkout/restore/apply/mv/rm/stash/reset.
// Any other command naming one goes through, logged as a kit-switch shadow:
// most only read, and guessing their operands asked on every log query.
func (c *command) overlayWrite() {
	if !c.writesFiles() {
		return
	}
	_, flagged := writeFlags[c.name]
	known := fileWriters[c.name] || flagged || c.name == "git" || c.inPlaceScript()
	for _, v := range c.values() {
		_, after, hasEq := strings.Cut(v, "=")
		if known {
			if c.st.askKitSwitch(v) || hasEq && c.st.askKitSwitch(after) {
				return
			}
			continue
		}
		if c.st.kitSwitch(v) != "" || hasEq && c.st.kitSwitch(after) != "" {
			if !c.st.shadowed {
				c.st.shadowed = true
				c.st.h.Shadow("kit-switch")
			}
			return
		}
	}
}

// writesFiles is whether overlayWrite reads the command's operands as
// files it may write. A cd the guard follows writes nothing, and later
// paths resolve against where it went; an untracked one would resolve them
// wrongly, so one naming a kit switch asks here.
func (c *command) writesFiles() bool {
	switch {
	case !c.writes(), readers[c.name]:
		return false
	case c.name == "git":
		all := append([]string{c.name}, c.values()...)
		return gitWriters.MatchString(" " + strings.Join(all, " ") + " ")
	case c.name == "cd" && c.alone && c.st.tracks(c.args):
		return false
	case c.name == "cd" || c.name == "pushd":
		if i := slices.IndexFunc(c.values(), func(v string) bool { return c.st.kitSwitch(v) != "" }); i >= 0 {
			what := c.st.kitSwitch(c.values()[i])
			c.st.ask("this moves into "+what+" where the guard can't follow later paths, so a write there would go unchecked; confirm the change", "kit-switch")
		}
		return false
	}
	return true
}

// inPlaceScript is true for a script runner editing its file operands in
// place: perl or ruby -i, or awk loading gawk's inplace extension.
func (c *command) inPlaceScript() bool {
	values := c.values()
	switch c.name {
	case "perl", "ruby":
		return inPlace(c.name, values)
	case "awk":
		_, width := awkInPlace(values)
		return width > 0
	}
	return false
}

// homeOrRoot and wholeCwd are the words naming everything in the home
// directory or on the disk, and everything here or one level up. Whole
// words only: rm -rf *.log and rm -rf dist/* are asked, not blocked.
var (
	homeOrRoot = nameSet("/", "/*", "~", "~/", "~/*", "$HOME", "${HOME}", "$HOME/", "${HOME}/", "$HOME/*", "${HOME}/*")
	wholeCwd   = nameSet(".", "..", "./", "../", "*")
)

// holdsHome is whether moving or deleting p, or everything in it for a p
// ending in /*, takes the session's home along, by any path to it. A link to
// the home doesn't hold it, but one with a slash after it does.
func (st *state) holdsHome(p string) bool {
	return slices.ContainsFunc(st.everywhere(p), func(path string) bool {
		if strings.ContainsAny(path, "$`") {
			return false
		}
		dir := strings.TrimSuffix(path, "*")
		name := fsx.ResolvedParent(filepath.Clean(dir))
		if strings.HasSuffix(dir, "/") {
			name = fsx.Final(dir)
		}
		return slices.ContainsFunc(fsx.Names(st.home), func(home string) bool {
			return fsx.Within(guard.FoldCase(name), guard.FoldCase(home))
		})
	})
}

// ln blocks a link made in a .git folder, where git may run it as a hook.
func (c *command) ln() error {
	isDir := func(p string) bool { return slices.ContainsFunc(c.st.everywhere(p), fsx.IsDir) }
	links := copyTargets(copiers["mv"], c.values(), isDir)
	if ops := operandsPast(c.values(), gnuCopy); len(links) == 0 && len(ops) == 1 {
		// With no name given, the link takes its target's, here.
		links = inDir(".", ops)
	}
	for _, link := range links {
		links = append(links, c.st.refValues(c.st.segs[c.st.at], Word{Value: link})...)
	}
	for _, link := range links {
		if slices.ContainsFunc(c.st.everywhere(link), func(path string) bool { return guard.InGitDir(fsx.Names(path)) }) {
			return c.block(guard.GitDirBlock, "git-dir-edit")
		}
	}
	return nil
}

// mv blocks moving the home directory or the root away; a destination
// there is fine, and so is moving everything here somewhere else.
func (c *command) mv() error {
	moved := sources(c.values())
	for _, w := range c.args {
		if slices.Contains(moved, w.Value) && slices.ContainsFunc(c.held(w), func(v string) bool { return homeOrRoot[v] || c.st.holdsHome(v) }) {
			return c.block("mv of the home directory or root moves everything in it", "mv-home")
		}
	}
	return nil
}

func (c *command) rm() error {
	force, recursive, broad := false, false, false
	for _, w := range c.args {
		recursive = recursive || rmFlag(w.Value, "rR")
		// What a variable holds counts for the block only: the ask below
		// reads the words as written, as allScratch does.
		for _, v := range c.held(w) {
			force = force || rmFlag(v, "rRfF")
			broad = broad || homeOrRoot[v] || wholeCwd[v] || c.st.holdsHome(v)
		}
	}
	if force && broad {
		return c.block("rm with recursive force against root, home, or cwd", "rm-recursive")
	}
	if recursive && (c.st.linksBefore(c.st.at) || !c.st.allScratch(nonOptionsOf(c.args, func(w Word) string { return w.Value }))) {
		c.st.ask("rm -r deletes a directory tree; confirm the path", "rm-recursive")
	}
	return nil
}

// rmFlag is true when v is an rm option holding any of letters, or the long
// form of one.
func rmFlag(v, letters string) bool {
	return shortCluster(v, letters) || v == "--recursive" || v == "--force" && strings.Contains(letters, "f")
}

// rsync asks when it deletes outside scratch: --del and --delete* in its
// destination, --remove-source-files in its sources. An option after an
// operand asks too, since its value could pass for the destination.
func (c *command) rsync() error {
	ops, deletes, removesSources, late := rsyncArgs(c.args)
	if !deletes && !removesSources {
		return nil
	}
	if late || len(ops) < 2 ||
		deletes && !c.st.allScratch(ops[len(ops)-1:]) ||
		removesSources && !c.st.allScratch(ops[:len(ops)-1]) {
		c.st.ask("rsync deletes files outside scratch; confirm the path", "rsync-delete")
	}
	return nil
}

// rsyncArgs is rsync's operands, whether it deletes in the destination or
// removes its sources, and whether an option came after an operand.
func rsyncArgs(args []Word) (ops []Word, deletes, removesSources, late bool) {
	ended := false
	for _, w := range args {
		switch v := w.Value; {
		case !ended && v == "--":
			ended = true
		case !ended && strings.HasPrefix(v, "-"):
			late = late || len(ops) > 0
			deletes = deletes || v == "--del" || strings.HasPrefix(v, "--delete")
			removesSources = removesSources || v == "--remove-source-files" || v == "--remove-sent-files"
		default:
			ops = append(ops, w)
		}
	}
	return ops, deletes, removesSources, late
}

var linkers = nameSet("ln")

// linksBefore is true when an ln in the command can run before or beside
// segment at. A link it makes isn't on disk yet for scratchTarget to
// follow. A segment in a loop, a function body, a branch that may not run,
// or a subshell (one backgrounded with & included) can follow any ln.
func (st *state) linksBefore(at int) bool {
	anywhere := st.segs[at].loop != 0 || st.segs[at].conditional || st.segs[at].subshell
	for i, seg := range st.segs {
		if i > at && !anywhere {
			break
		}
		if runsAny(seg.Calls, linkers) {
			return true
		}
	}
	return false
}
