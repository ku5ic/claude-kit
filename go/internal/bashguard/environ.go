package bashguard

import (
	"cmp"
	"errors"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/fsx"
	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/hook"
)

// envChange is one change to a child process's environment: clear drops every
// variable, maybe is whether it may drop each one not in keep, unset drops the
// ones it names, and set, NAME=value, comes last. appends are the names in set
// that += adds to.
type envChange struct {
	clear, maybe              bool
	keep, unset, set, appends []string
}

// envFor is the changes, in order, that c's NAME=value words and the wrappers
// in its words[:before] make for what they run. sudo and doas keep only what
// their config names, unless told to keep more.
func (c *Call) envFor(before int) []envChange {
	changes := []envChange{{set: c.Assigns, appends: c.appends}}
	wraps, _ := wrappedBy(c.Words)
	for _, w := range wraps {
		if w.at >= before {
			break
		}
		args, spec := values(c.Words[w.at+1:w.end]), wrappers[w.name]
		var change envChange
		switch w.name {
		case "env":
			change.clear = slices.Contains(optionWords(args, spec), "-") || givesFlag(args, spec, 'i', "--ignore-environment")
			change.unset = optionValues(args, spec, "-u", "--unset")
		case "sudo", "doas":
			change.maybe = !givesFlag(args, spec, 'E', "--preserve-env")
			for _, a := range optionWords(args, spec) {
				if name, list, ok := strings.Cut(a, "="); ok && abbrevOf(name, "--preserve-env") {
					change.keep = append(change.keep, strings.Split(list, ",")...)
				}
			}
		}
		for _, word := range c.Words[w.end:] {
			if !assignment.MatchString(word.Value) {
				break
			}
			change.set = append(change.set, word.Value)
		}
		changes = append(changes, change)
	}
	return slices.DeleteFunc(changes, func(e envChange) bool { return !e.clear && !e.maybe && len(e.unset)+len(e.set) == 0 })
}

// optionWords is each word of args that is an option, by the options spec
// lists: not the value of one, nor anything past --.
func optionWords(args []string, spec wrapperSpec) []string {
	var out []string
	for i := 0; i < len(args) && args[i] != "--" && strings.HasPrefix(args[i], "-"); i++ {
		out = append(out, args[i])
		if takesNextWord(spec, args[i]) {
			i++
		}
	}
	return out
}

// givesFlag is whether args give the flag short, in a cluster too, or long with
// no value, by the options spec lists.
func givesFlag(args []string, spec wrapperSpec, short byte, long string) bool {
	return slices.ContainsFunc(optionWords(args, spec), func(a string) bool {
		if strings.HasPrefix(a, "--") {
			return !strings.Contains(a, "=") && abbrevOf(a, long)
		}
		for j := 1; j < len(a) && !spec.takes("-"+a[j:j+1]); j++ {
			if a[j] == short {
				return true
			}
		}
		return false
	})
}

// unsets is each variable an unset in seg drops, as its word has it, and each
// that a function declares its own with no value, as local D does.
func unsets(seg Segment) []string {
	var out []string
	for _, call := range seg.Calls {
		// Outside a function, a plain declare keeps the value.
		if seg.fn != 0 {
			out = append(out, call.locals...)
		}
		i := lead(call.Words)
		if i >= len(call.Words) || commandName(call.Words[i].Value) != "unset" {
			continue
		}
		args := values(call.Words[i+1:])
		if len(args) > 0 && strings.HasPrefix(args[0], "-") && strings.Contains(args[0], "f") {
			continue
		}
		out = append(out, nonOptions(args)...)
	}
	return out
}

// changeEnv records env, a change the i-th segment makes for a child, or for
// inherited, one the command that runs this one made. now is what a variable
// may hold before it, and by reads each value, at its own segment use.
func (st *shellVars) changeEnv(i int, env envChange, now func(string) []string, by *shellVars, use int) {
	drop := slices.Clone(env.unset)
	if env.clear {
		drop = slices.AppendSeq(drop, maps.Keys(st.holds))
	}
	if env.maybe {
		for name := range st.holds {
			if !slices.Contains(env.keep, name) {
				st.hold(i, name, append(now(name), ""), st.holds[name].anyBlank)
			}
		}
	}
	for _, name := range drop {
		st.hold(i, name, []string{""}, false)
	}
	for _, a := range env.set {
		name, value, _ := strings.Cut(a, "=")
		values, blank := by.readings(use, value), by.emptied(use, value)
		if slices.Contains(env.appends, name) {
			values, blank = appended(now(name), values), blank && by.addsToNothing(use, name)
		}
		st.hold(i, name, values, blank)
		st.exports[name] = append(st.exports[name], exporting{i, true})
	}
}

// appended is what += leaves: each of before with each of values after it, and
// each of values alone, for when nothing set it before.
func appended(before, values []string) []string {
	return distinct(slices.Concat(appendEach(before, values), values))
}

// unsetNames is unsets with each name a variable holds read.
func (st *shellVars) unsetNames(i int) []string {
	words := unsets(st.segs[i])
	out := make([]string, 0, len(words))
	for _, word := range words {
		out = append(out, st.readings(i, word)...)
	}
	return out
}

// exporting is an export of a variable in segment at, or with on false, an end
// to one.
type exporting struct {
	at int
	on bool
}

// passes is whether a child process at segment use surely has name from its
// parent: an export of it ran by then, and nothing that may have ended it since.
func (st *shellVars) passes(name string, use int) bool {
	for _, e := range slices.Backward(st.exports[name]) {
		switch {
		case e.on && (e.at == inherited || st.ran(e.at, use)):
			return true
		case !e.on && within(st.segs[e.at].scopes, st.segs[use].scopes):
			return false
		}
	}
	return false
}

// within is whether outer, a path of ids, holds inner.
func within(outer, inner []int) bool {
	return len(outer) <= len(inner) && slices.Equal(outer, inner[:len(outer)])
}

// ran is whether segment at ran wherever segment use does: in one of the blocks
// that hold use, or with only && from it to the command that use belongs to.
func (st *shellVars) ran(at, use int) bool {
	set := st.segs[at]
	if !set.piped() && within(set.blocks, st.segs[use].blocks) {
		return true
	}
	for use < len(st.segs) && st.segs[use].shell != set.shell {
		use++
	}
	return use < len(st.segs) && andChain(st.segs, at, use)
}

// assigned is the value each bare assignment in seg sets (R=rm; $R -rf ~),
// for the segments after it. A prefix assignment (R=rm $R) is left out:
// the shell expands $R before it applies.
func assigned(seg Segment) map[string]string {
	vars := map[string]string{}
	for _, call := range seg.Calls {
		assigns := call.Assigns
		switch {
		case len(call.Words) > 0 && call.Words[0].Value == "export":
			// export NAME=value sets NAME as a bare assignment does.
			assigns = slices.DeleteFunc(values(call.Words[1:]), func(w string) bool { return !assignment.MatchString(w) })
		case len(call.Words) > 0:
			continue
		}
		set := map[string]string{} // by the words before, which A=x B=$A reads
		for _, a := range assigns {
			name, value, _ := strings.Cut(a, "=")
			if !call.decl {
				value = replaceVars(value, set)
				if !slices.Contains(call.appends, name) {
					set[name] = value
				}
			}
			vars[name] = value
		}
	}
	return vars
}

// envValue is what one variable may hold where a command runs: texts is each
// value the command gives it, "" for one set to nothing, unread whether it may
// hold another, and exported whether the command may pass it on.
type envValue struct {
	texts            []string
	unread, exported bool
}

// inEnv is what variable name may hold in the environment c runs with.
func (c *command) inEnv(name string) envValue {
	st := c.st
	v := envValue{exported: st.exported[name] || slices.ContainsFunc(st.exports[name], func(e exporting) bool { return e.on })}
	if _, held := st.holding(name, st.segs[st.at]); held || v.exported {
		v.texts, v.unread = st.mayBe(st.at, name, "", refDepth), st.unreadName(name)
		if !st.blank(name, st.at) {
			v.texts = slices.DeleteFunc(v.texts, func(text string) bool { return text == "" })
		}
	}
	for _, env := range c.env {
		if env.clear || slices.Contains(env.unset, name) {
			v = envValue{}
		}
		for _, a := range env.set {
			set, value, _ := strings.Cut(a, "=")
			if set != name {
				continue
			}
			texts, unread := st.readings(st.at, value), st.unreadText(value, st.unreadName)
			if slices.Contains(env.appends, name) {
				texts, unread = appended(v.texts, texts), unread || v.unread
			}
			v = envValue{texts: texts, unread: unread, exported: true}
		}
	}
	return v
}

// managerOff are the values that make each hook manager run no hook.
var managerOff = map[string][]string{"HUSKY": {"0"}, "LEFTHOOK": {"0", "false"}}

// hooksSkipped blocks a git command in the -C folder dir whose environment turns
// the repo's hooks off, and asks when it may, or when it skips some.
func (c *command) hooksSkipped(dir string) error {
	for _, name := range []string{"HUSKY", "LEFTHOOK"} {
		v := c.inEnv(name)
		if !v.exported {
			continue
		}
		if slices.ContainsFunc(v.texts, func(text string) bool { return slices.Contains(managerOff[name], text) }) {
			if err := c.block("HUSKY=0 or LEFTHOOK=0 skips the repo's hooks, as --no-verify does", "git-no-verify"); err != nil {
				return err
			}
		}
		if v.unread {
			c.st.ask("guard-bash can't read what "+name+" holds here, and 0 skips the repo's hooks; confirm it", "hook-skip")
		}
	}
	if v := c.inEnv("SKIP"); v.exported && (v.unread || slices.ContainsFunc(v.texts, func(text string) bool { return text != "" })) {
		c.st.ask("SKIP makes pre-commit skip the hooks it names; confirm it", "hook-skip")
	}
	for _, name := range []string{"GIT_CONFIG_GLOBAL", "GIT_CONFIG_SYSTEM"} {
		if err := c.configSkipsHooks(name, dir); err != nil {
			return err
		}
	}
	return nil
}

// configSkipsHooks blocks when the file that variable name puts in place of
// git's own config sets core.hooksPath, and asks when it may or when
// the variable may not reach git. An empty one asks where it drops the user's
// own core.hooksPath, outside scratch.
func (c *command) configSkipsHooks(name, dir string) error {
	v := c.inEnv(name)
	repo := c.st.gitFolder(dir)
	inScratch := func() bool { return c.st.placed(dir) && c.st.h.Paths.IsScratch(cmp.Or(git.Toplevel(repo), repo)) }
	if v.unread {
		c.st.askUnreadConfig(name)
	}
	for _, text := range v.texts {
		if text == "" || text == os.DevNull {
			if name == "GIT_CONFIG_GLOBAL" && c.st.ownHooks() && !inScratch() {
				c.st.ask(name+" drops your own git config, and with it the hooks its core.hooksPath names; confirm it", "hook-skip")
			}
			continue
		}
		switch sets, read := c.st.setsHooksPath(text, repo); {
		case sets && v.exported:
			if err := c.block(name+" names a config that sets core.hooksPath, which skips the repo's hooks, as --no-verify does", "git-no-verify"); err != nil {
				return err
			}
		case sets:
			c.st.ask(name+" names a config that sets core.hooksPath, which skips the repo's hooks if the variable is already exported; confirm it", "hook-skip")
		case !read:
			c.st.askUnreadConfig(name)
		}
	}
	return nil
}

func (st *state) askUnreadConfig(name string) {
	st.ask("guard-bash can't read the git config "+name+" names, which may skip the repo's hooks; confirm it", "hook-skip")
}

// setsHooksPath is whether the git config file sets core.hooksPath for repo.
// read is false when the guard can't tell what git finds in it: the command may
// write it, or its path is relative, which git reads from more than one folder.
func (st *state) setsHooksPath(file, repo string) (sets, read bool) {
	path := st.abs(st.expandPwd(file))
	if strings.ContainsAny(path, "$`"+tooLong) || !fsx.IsFile(path) || st.mayWrite(path) {
		return false, false
	}
	f, err := os.Open(path) // git calls a file it can't open one without the key
	if err != nil {
		return false, false
	}
	defer f.Close()
	if !fsx.IsDir(repo) {
		repo = "" // the command makes it first
	}
	_, err = git.Output(repo, "config", "--file", path, "--includes", "--get", "core.hooksPath")
	exit, failed := errors.AsType[*exec.ExitError](err)
	unset := failed && exit.ExitCode() == 1
	return err == nil, err == nil || unset && filepath.IsAbs(st.expandPwd(st.expand(file)))
}

// mayWrite is whether the whole command writes path, or a file the guard can't
// name.
func (st *state) mayWrite(path string) bool {
	h := st.h
	target := resolveDir(h.Home, "/", path)
	return slices.ContainsFunc(WriteTargets(h.Payload.String(hook.KeyInputCommand), h.Home, h.Payload.Cwd(), h.Shell), func(written string) bool {
		return strings.ContainsAny(written, "$`") || resolveDir(h.Home, "/", written) == target
	})
}

// setsOwnHooks is whether the user's global git config sets core.hooksPath.
func setsOwnHooks() bool {
	_, err := git.Output("", "config", "--global", "--includes", "--get", "core.hooksPath")
	return err == nil
}

// configOpts are git config's options.
var configOpts = gitFlags{
	valued:     "f",
	longValued: []string{"--file", "--blob", "--type", "--default", "--comment", "--url", "--value"},
	long:       []string{"--unset", "--unset-all", "--add", "--replace-all", "--rename-section", "--remove-section"},
}

// writesHooksPath is whether a git config call sets or unsets core.hooksPath,
// or renames or removes the section it's in.
func writesHooksPath(args []string) bool {
	if configReads(args) {
		return false
	}
	verb := ""
	var operands []string
	configOpts.walk(args, func(opt, value string) {
		switch {
		case opt == "":
			operands = append(operands, value)
		case slices.Contains(configOpts.long, opt):
			verb = strings.TrimPrefix(opt, "--")
		}
	})
	if verb == "" && len(operands) > 0 && slices.Contains([]string{"set", "unset", "rename-section", "remove-section"}, operands[0]) {
		verb, operands = operands[0], operands[1:]
	}
	if strings.HasSuffix(verb, "-section") {
		return slices.ContainsFunc(operands, func(section string) bool { return strings.EqualFold(section, "core") })
	}
	return len(operands) > 0 && strings.EqualFold(operands[0], "core.hooksPath") && (verb != "" || len(operands) > 1)
}
