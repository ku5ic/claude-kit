package bashguard

import (
	"encoding/json"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/ku5ic/claude-kit/go/internal/hook"
	"github.com/ku5ic/claude-kit/go/internal/layout"
	"github.com/ku5ic/claude-kit/go/internal/slop"
)

var (
	// The gh flags that carry PR text, by the spellings pflag accepts, to
	// one name. Per subcommand: pr review's -c is a bool, merge's -t the
	// commit subject.
	textFlags    = map[string]string{"-b": "body", "--body": "body", "-F": "body-file", "--body-file": "body-file", "-t": "title", "--title": "title"}
	mergeFlags   = map[string]string{"-b": "body", "--body": "body", "-F": "body-file", "--body-file": "body-file", "-t": "subject", "--subject": "subject"}
	commentFlags = map[string]string{"-c": "comment", "--comment": "comment"}
	releaseFlags = map[string]string{"-n": "body", "--notes": "body", "-F": "body-file", "--notes-file": "body-file", "-t": "title", "--title": "title"}
	apiFlags     = map[string]string{"-f": "raw-field", "--raw-field": "raw-field", "-F": "field", "--field": "field", "--input": "input"}
	apiBools     = "i"
	// The glab flags that carry merge request, issue, note, and release text.
	glabText    = map[string]string{"-d": "description", "--description": "description", "--description-file": "description-file", "-t": "title", "--title": "title"}
	glabNote    = map[string]string{"-m": "message", "--message": "message"}
	glabMerge   = map[string]string{"-m": "message", "--message": "message", "--squash-message": "squash-message"}
	glabRelease = map[string]string{"-N": "notes", "--notes": "notes", "-F": "notes-file", "--notes-file": "notes-file", "-n": "name", "--name": "name"}
	// posts are the gh and glab subcommands that post text, each with the
	// flags that carry it and its short flags that take no value. Both tools'
	// api commands take apiFlags.
	posts = map[string]map[string]map[string]postFlags{
		"gh": {
			"pr": {"create": {textFlags, "defw"}, "edit": {textFlags, ""}, "comment": {textFlags, "ew"}, "review": {textFlags, "acr"},
				"merge": {mergeFlags, "dmrs"}, "close": {commentFlags, "d"}, "reopen": {commentFlags, ""}, "revert": {textFlags, "d"}},
			"issue": {"create": {textFlags, "ew"}, "edit": {textFlags, ""}, "comment": {textFlags, "ew"},
				"close": {commentFlags, ""}, "reopen": {commentFlags, ""}},
			"release": {"create": {releaseFlags, "dp"}, "edit": {releaseFlags, ""}},
		},
		"glab": {
			"mr":      {"create": {glabText, "fwy"}, "update": {glabText, "fry"}, "note": {glabNote, ""}, "merge": {glabMerge, "drsy"}},
			"issue":   {"create": {glabText, "cy"}, "update": {glabText, "cp"}, "note": {glabNote, ""}},
			"release": {"create": {glabRelease, ""}, "update": {glabRelease, ""}},
		},
	}
	// hostAliases are the other names gh and glab give those subcommands.
	hostAliases = map[string]string{"new": "create", "comment": "note", "accept": "merge"}
	// prKeys are the API fields that hold PR text: GitLab's merge requests
	// and issues call the body description.
	prKeys = []string{"body", "title", "description"}
)

// postFlags are a subcommand's flags that carry text, by textFlags' kind of
// map, and its short flags that take no value (bools).
type postFlags struct {
	text  map[string]string
	bools string
}

// CheckPR is guard-pr: it scans the text a gh command posts to a pull
// request, an issue, or a release (body, title, comment, review, notes) for
// AI tells, as guard-commit scans a commit message. Text it can't read (a
// pipe on stdin, a file the command writes first, an expansion) blocks,
// since no check would see it.
//
// It reads gh and glab alike.
func CheckPR(h *hook.Hook) error {
	if h.Payload.Err != nil {
		return h.Payload.Err
	}
	var det *slop.Detector
	for _, t := range hostTexts(h.Payload.String(hook.KeyInputCommand), h.Home, h.Payload.Cwd(), h.Shell) {
		if t.unread != "" {
			return h.Block("can't read the text of "+t.where+": "+t.unread+"\n"+
				layout.KV("do", "give it inline, in "+readableForms), "unread-text")
		}
		if det == nil {
			det = detector(h) // once per command, not per text
		}
		if err := scanSlop(h, det, t.text, "pr", t.where); err != nil {
			return err
		}
	}
	return nil
}

// PostText is the text cmd, run from cwd, posts through gh or glab, its
// pieces joined by blank lines, and where each comes from. It leaves out a
// piece it can't read, since guard-pr blocks that command first.
func PostText(cmd, home, cwd, shell string) (text, where string) {
	var texts, wheres []string
	for _, t := range hostTexts(cmd, home, cwd, shell) {
		if t.unread == "" && t.text != "" {
			texts, wheres = append(texts, t.text), append(wheres, t.where)
		}
	}
	return strings.Join(texts, "\n\n"), strings.Join(wheres, ", ")
}

// hostTexts is each piece of text cmd posts through gh or glab, in order.
func hostTexts(cmd, home, cwd, shell string) []prText {
	if !strings.Contains(cmd, "gh") && !strings.Contains(cmd, "glab") {
		return nil
	}
	segs, _ := parseAll(cmd, shell)
	var out []prText
	for w := range walk(segs, home, cwd) {
		if posts[w.name] == nil {
			continue
		}
		out = append(out, newHostCall(w, home).texts()...)
	}
	return out
}

// newHostCall is the walked call w as a hostCall.
func newHostCall(w walked, home string) hostCall {
	// call.start is an offset into seg.src, which for a heredoc fed to a
	// shell is that body, not cmd.
	return hostCall{tool: w.name, args: values(w.call.Words[w.i+1:]), call: w.call, seg: w.seg, before: w.seg.src[:min(w.call.start, len(w.seg.src))], home: home, cwd: w.cwd, dir: w.cwd}
}

// prText is one piece of PR text a gh or glab call posts: where it comes from, and
// its text, or why it can't be read.
type prText struct{ where, text, unread string }

// hostCall reads the text a gh, glab, or git call gives: inline, from a file
// under dir, or from its stdin (a heredoc, its own or piped to it, or a < file under cwd). args are the
// words after the tool's name, and before is the command ahead of the call.
type hostCall struct {
	tool           string
	args           []string
	call           Call
	seg            Segment // the one call is in
	before         string
	home, cwd, dir string
}

// subcommand is the call's group and command (pr create; api has no second),
// and its other args. Cobra reads flags before and between the two, and
// takes the word after one it doesn't know there as its value.
func (s hostCall) subcommand() (group, sub string, rest []string) {
	for i := 0; i < len(s.args); i++ {
		a := s.args[i]
		switch {
		case strings.HasPrefix(a, "-"):
			takesNext := len(a) == 2 || strings.HasPrefix(a, "--") && !strings.Contains(a, "=")
			end := min(i+1+boolInt(takesNext), len(s.args))
			rest = append(rest, s.args[i:end]...)
			i = end - 1
		case group == "" && a != "api":
			group = a
		case group == "":
			return a, "", append(rest, s.args[i+1:]...)
		default:
			return group, a, append(rest, s.args[i+1:]...)
		}
	}
	return group, "", rest
}

// texts is the PR text of the call.
func (s hostCall) texts() []prText {
	group, sub, args := s.subcommand()
	flags, ok := posts[s.tool][group][sub]
	if !ok {
		sub = hostAliases[sub]
		flags, ok = posts[s.tool][group][sub]
	}
	var out []prText
	switch {
	case ok:
		cmd := s.tool + " " + group + " " + sub
		walkFlags(args, flags.text, flags.bools, func(flag, value string) {
			if strings.HasSuffix(flag, "-file") {
				out = append(out, s.read(cmd+" --"+flag, value))
				return
			}
			out = append(out, s.inline(cmd+" --"+flag, value))
		})
	case group == "api":
		walkFlags(args, apiFlags, apiBools, func(flag, value string) {
			if flag == "input" {
				out = append(out, s.inputJSON(value)...)
				return
			}
			key, val, ok := strings.Cut(value, "=")
			if !ok || !slices.Contains(prKeys, key) {
				return
			}
			where := s.tool + " api " + key + " field"
			if file, ok := strings.CutPrefix(val, "@"); ok && flag == "field" {
				out = append(out, s.read(where, file))
				return
			}
			out = append(out, s.inline(where, val))
		})
	}
	return out
}

// read is the text of file as gh and git read it: - is stdin.
func (s hostCall) read(where, file string) prText {
	t := prText{where: where}
	dir := s.dir
	if file == "-" || stdinFiles[file] {
		switch {
		case s.call.otherFD || len(s.call.Heredocs)+len(s.call.Inputs) > 1:
			t.unread = "its redirects don't say which one is stdin"
			return t
		case len(s.call.Heredocs) > 0:
			t.text = s.call.Heredocs[0]
			if s.call.builtHere {
				t.unread = builtText
			}
			return t
		case len(s.call.Inputs) == 0:
			t, _ = s.piped()
			t.where = where
			return t
		}
		file, dir = s.call.Inputs[0].Value, s.cwd
	}
	t.text, t.unread = readNamed(file, dir, s.home, s.before)
	return t
}

// inputJSON is the PR text fields, at any depth, of the JSON request body
// --input reads. An expansion in another field's value leaves them readable, and
// one in a field's name may name any of them.
func (s hostCall) inputJSON(file string) []prText {
	t := s.read(s.tool+" api --input", file)
	if t.unread != "" && t.unread != builtText {
		return []prText{t}
	}
	var fields map[string]any
	if json.Unmarshal([]byte(t.text), &fields) != nil {
		return []prText{{where: t.where, unread: "the input isn't a JSON object"}}
	}
	built := func(text string) string {
		if t.unread == builtText && expansion.MatchString(text) {
			return builtText
		}
		return ""
	}
	var out []prText
	var collect func(value any)
	collect = func(value any) {
		switch v := value.(type) {
		case []any:
			for _, item := range v {
				collect(item)
			}
		case map[string]any:
			for _, key := range slices.Sorted(maps.Keys(v)) {
				if built(key) != "" {
					out = append(out, prText{where: t.where, unread: builtText})
				}
				if text, ok := v[key].(string); ok && slices.Contains(prKeys, key) {
					out = append(out, prText{where: s.tool + " api --input " + key, text: text, unread: built(text)})
				}
				collect(v[key])
			}
		}
	}
	collect(fields)
	return out
}

// inline is a flag value's text: inlineText, or a "$(cat <file>)" value's file
// as read reads it.
func (s hostCall) inline(where, value string) prText {
	if m := catFile.FindStringSubmatch(value); m != nil {
		return s.read(where, m[1])
	}
	t := inlineText(s.call.Words, value)
	t.where = where
	return t
}

var (
	// expansion is a $ or backtick the shell expands; $5 isn't one.
	expansion = regexp.MustCompile("\\$[({A-Za-z_]|`")
	// catFile is a value that is only "$(cat <file>)", the way pr-publish
	// passes a title, for one unquoted path.
	catFile = regexp.MustCompile(`^\$\(cat ([^\s()'"]+)\)$`)
)

// walkFlags walks args as pflag reads them, up to "--", calling fn with
// the name valued gives each flag it holds and the flag's value: the next
// arg, or attached (--body=x, -bx, -b=x). bools are the short flags that may
// come before one in its group (-dF x). Other flags are skipped; one that
// takes a value leaves it as a positional arg, which no lookup matches.
func walkFlags(args []string, valued map[string]string, bools string, fn func(name, value string)) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			return
		}
		flag, value, attached := strings.Cut(a, "=")
		if !strings.HasPrefix(a, "--") && strings.HasPrefix(a, "-") && len(a) > 2 {
			at := 1
			for at < len(a)-1 && strings.IndexByte(bools, a[at]) >= 0 {
				at++
			}
			flag, value, attached = "-"+a[at:at+1], strings.TrimPrefix(a[at+1:], "="), at < len(a)-1
		}
		name, ok := valued[flag]
		if !ok {
			continue
		}
		if !attached && i+1 < len(args) {
			i++
			value = args[i]
		}
		fn(name, value)
	}
}
