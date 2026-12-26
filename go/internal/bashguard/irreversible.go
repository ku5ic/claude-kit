package bashguard

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// hostIrreversible asks before a gh or glab command the code host can't
// undo: deleting a repository or, through the API, anything else, and a
// merge that skips the branch's required reviews and checks.
func (c *command) hostIrreversible() error {
	words := c.values()
	if len(words) < 2 {
		return nil
	}
	// Cobra reads flags before and between subcommands (gh -R o/r pr
	// merge), so the subcommands match in order with any words between.
	_, repoDelete := inOrder(words, "repo", "delete")
	if c.name == "glab" && !repoDelete { // project is its other name for repo
		_, repoDelete = inOrder(words, "project", "delete")
	}
	_, prMerge := inOrder(words, "pr", "merge")
	switch {
	case repoDelete:
		c.st.ask(c.name+" repo delete deletes the repository, its issues, and its pull requests; confirm", "host-irreversible")
	case slices.Contains(words, "api") && apiDeletes(words):
		c.st.ask(c.name+" api with the DELETE method deletes on the code host, which keeps nothing to bring it back; confirm", "host-irreversible")
	case c.name == "gh" && prMerge && slices.ContainsFunc(words, adminSet):
		c.st.ask("gh pr merge --admin merges past the branch's required reviews and checks; confirm", "host-irreversible")
	}
	return nil
}

// apiValueShorts are the short api flags besides -X that take a value, which
// ends a cluster such as -iH; apiValueLongs are the long ones.
const apiValueShorts = "HFfqtp"

var apiValueLongs = []string{"--header", "--field", "--raw-field", "--jq", "--template", "--input", "--hostname", "--preview", "--cache"}

// apiDeletes is whether an api command's words set the DELETE method at any
// point, in any spelling pflag reads: -X DELETE, -XDELETE, -X=DELETE, a
// cluster such as -iXDELETE, and --method or --method=. Every other flag's
// value is skipped, so -H -XGET is a header.
func apiDeletes(words []string) bool {
	for i := 0; i < len(words); i++ {
		w, next := words[i], ""
		if i+1 < len(words) {
			next = words[i+1]
		}
		method, takesNext := "", false
		switch v, ok := strings.CutPrefix(w, "--method="); {
		case ok:
			method = v
		case w == "--method":
			method, takesNext = next, true
		case slices.Contains(apiValueLongs, w):
			takesNext = true
		case strings.HasPrefix(w, "-") && !strings.HasPrefix(w, "--"):
			method, takesNext = shortMethod(w, next)
		}
		if takesNext {
			i++
		}
		if strings.EqualFold(method, "DELETE") {
			return true
		}
	}
	return false
}

// shortMethod reads a short-flag cluster: the method an -X in it sets, and
// whether its last flag takes the next word as its value.
func shortMethod(w, next string) (method string, takesNext bool) {
	for j, r := range w[1:] {
		rest := w[2+j:]
		if r == 'X' {
			if rest = strings.TrimPrefix(rest, "="); rest == "" {
				return next, true
			}
			return rest, false
		}
		if strings.ContainsRune(apiValueShorts, r) {
			return "", rest == ""
		}
		// pflag gives a flag followed by = the rest of the word as its value.
		if strings.HasPrefix(rest, "=") {
			return "", false
		}
	}
	return "", false
}

// adminSet is whether w turns gh pr merge's --admin on.
func adminSet(w string) bool {
	value, set := strings.CutPrefix(w, "--admin=")
	return w == "--admin" || set && !slices.Contains([]string{"false", "0", "f", "F", "FALSE", "False"}, value)
}

// pluginOff asks before a claude command that uninstalls or disables the
// kit, disables every plugin, or removes the kit's marketplace, since every
// guard would stop with it.
func (c *command) pluginOff() error {
	words := c.values()
	// A plugin word can be an option's value (--model plugin), so every
	// one that could start the plugin command is tried.
	for at, w := range words {
		if (w == "plugin" || w == "plugins") && optionsOnly(words[:at]) && switchesOff(words[at+1:], c.st) {
			c.st.ask("this switches off the kit, and every guard with it; confirm", "kit-switch")
			return nil
		}
	}
	return nil
}

// optionsOnly is whether words are options and their values: a word that
// follows an option may be its value.
func optionsOnly(words []string) bool {
	for i, w := range words {
		if !strings.HasPrefix(w, "-") && (i == 0 || !strings.HasPrefix(words[i-1], "-")) {
			return false
		}
	}
	return true
}

// switchesOff is whether rest, the words after claude's plugin command,
// uninstall or disable the kit, disable every plugin, or remove the kit's
// marketplace.
func switchesOff(rest []string, st *state) bool {
	ops := pluginOps(rest)
	if len(ops) == 0 {
		return false
	}
	name, market := st.pluginNames()
	switch {
	case ops[0] == "disable" && slices.ContainsFunc(rest, func(w string) bool { return w == "-a" || w == "--all" }):
		return true
	case slices.Contains([]string{"uninstall", "remove", "disable"}, ops[0]):
		return namesPlugin(ops[1:], name)
	case ops[0] == "marketplace" && len(ops) > 1 && slices.Contains([]string{"remove", "rm"}, ops[1]):
		return namesPlugin(ops[2:], market)
	}
	return false
}

// pluginOps are the operands in rest, past options and the value of
// --scope.
func pluginOps(rest []string) (ops []string) {
	for i := 0; i < len(rest); i++ {
		switch w := rest[i]; {
		case w == "-s" || w == "--scope":
			i++
		case strings.HasPrefix(w, "-"):
		default:
			ops = append(ops, w)
		}
	}
	return ops
}

// namesPlugin is whether any of words, less an @marketplace suffix, is want.
func namesPlugin(words []string, want string) bool {
	return want != "" && slices.ContainsFunc(words, func(w string) bool {
		target, _, _ := strings.Cut(w, "@")
		return target == want
	})
}

// pluginNames are the kit's plugin and marketplace names, read from the
// running plugin's manifests; "" for one that can't be read.
func (st *state) pluginNames() (plugin, marketplace string) {
	read := func(file string) string {
		var m struct{ Name string }
		data, err := os.ReadFile(filepath.Join(st.h.Paths.Root, ".claude-plugin", file))
		if err != nil || json.Unmarshal(data, &m) != nil {
			return ""
		}
		return m.Name
	}
	return read("plugin.json"), read("marketplace.json")
}
