package hooks

import (
	"bytes"
	"encoding/json"
	"io"
	"maps"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/gapfill"
	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/hook"
	"github.com/ku5ic/claude-kit/go/internal/project"
	"github.com/ku5ic/claude-kit/go/internal/sources"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// kitRoot is the repo root: the real kit.yml, rules, and hooks.json.
var kitRoot, _ = filepath.Abs("../../..")

func TestMain(m *testing.M) {
	// InjectContext starts `<own executable> enforce classify` in the
	// background; in a test that is this binary, which must not rerun the suite.
	if len(os.Args) > 1 && os.Args[1] == "enforce" {
		os.Exit(0)
	}
	// Cases build their own repos and set what they read; nothing comes from
	// the developer's git config or a CLAUDE_* or KIT_* setting of their own.
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(name, "GIT_") || strings.HasPrefix(name, "CLAUDE") || strings.HasPrefix(name, "KIT_") {
			os.Unsetenv(name)
		}
	}
	for name, value := range map[string]string{
		"GIT_CONFIG_NOSYSTEM": "1", "GIT_CONFIG_GLOBAL": os.DevNull,
		"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@t", "GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@t",
	} {
		os.Setenv(name, value)
	}
	os.Exit(m.Run())
}

// entries are this package's hooks by `kit hook` name, run as cmd/kit's
// cmdHook runs them.
var entries = map[string]func(*hook.Hook) int{
	"guard-dispatch": GuardDispatch,
	"guard-edit":     single("guard-edit", GuardEdit),
	"guard-skills":   single("guard-skills", GuardSkills),
	"skills-nudge":   single("skills-nudge", func(h *hook.Hook) error { return SkillsNudge(h, h.Args) }),
	// cmd/kit passes the files a Bash command reads; args name them.
	"rule-notes":        single("rule-notes", func(h *hook.Hook) error { return RuleNotes(h, h.Args, nil) }),
	"adr-nudge":         single("adr-nudge", ADRNudge),
	"guard-slop":        single("guard-slop", GuardSlop),
	"guard-weaken":      single("guard-weaken", GuardWeaken),
	"guard-imports":     single("guard-imports", GuardImports),
	"guard-tokens":      single("guard-tokens", GuardTokens),
	"guard-handback":    single("guard-handback", GuardHandback),
	"guard-connector":   single("guard-connector", GuardConnector),
	"verify-claims":     single("verify-claims", VerifyClaims),
	"check-citations":   single("check-citations", CheckCitations),
	"check-size":        single("check-size", CheckSize),
	"subagent-slop":     single("subagent-slop", SubagentSlop),
	"chat-slop":         single("chat-slop", ChatSlop),
	"chat-claims":       single("chat-claims", ChatClaims),
	"chat-compress":     single("chat-compress", ChatCompress),
	"log-skills":        single("log-skills", LogSkills),
	"log-denied":        single("log-denied", LogDenied),
	"sanitize-output":   single("sanitize-output", SanitizeOutput),
	"format-dispatch":   single("format-dispatch", FormatDispatch),
	"plan-tick":         single("plan-tick", PlanTick),
	"plan-changes":      single("plan-changes", PlanChanges),
	"plan-mode-context": single("plan-mode-context", PlanModeContext),
	"guard-plan":        single("guard-plan", GuardPlan),
	"reply-length":      single("reply-length", ReplyLength),
	"review-report":     single("review-report", ReviewReport),
	"review-notice":     single("review-notice", ReviewNotice),
	"review-pick":       single("review-pick", ReviewPick),
	"review-checks":     single("review-checks", ReviewChecks),
	"stop-checks":       single("stop-checks", StopChecks),
	"turn-tree":         single("turn-tree", TurnTree),
	"rules-gate":        single("rules-gate", RulesGate),
	// cmd/kit passes bashguard's write targets; these cases name none.
	"bash-edits":    single("bash-edits", func(h *hook.Hook) error { return BashEdits(h, nil) }),
	"bash-baseline": single("bash-baseline", BashBaseline),
	// cmd/kit reads the post's text and where from the command; args name them.
	"check-post":     single("check-post", func(h *hook.Hook) error { return CheckPost(h, h.Args[0], h.Args[1]) }),
	"bash-reports":   single("bash-reports", func(h *hook.Hook) error { return CheckBashReports(h, h.Args) }),
	"edit-seen":      single("edit-seen", MarkEditSeen),
	"inject-context": single("inject-context", InjectContext),
	"compact-note":   single("compact-note", CompactNote),
	// cmd/kit passes bashguard's ScratchRule; this stands in.
	"inject-rules":      single("inject-rules", InjectRules),
	"inject-more-rules": single("inject-more-rules", InjectMoreRules),
	"inject-subagent-context": single("inject-subagent-context", func(h *hook.Hook) error {
		return InjectSubagentContext(h, "SCRATCH-RULE")
	}),
	// As cmd/kit's registry composes them.
	"gate-dispatch": func(h *hook.Hook) int {
		return hook.Run(h, hook.NamedCheck{Name: "rules-gate", Check: RulesGate})
	},
	"handback-dispatch": func(h *hook.Hook) int {
		return hook.Run(h, hook.NamedCheck{Name: "guard-handback", Check: GuardHandback}, hook.NamedCheck{Name: "check-size", Check: CheckSize}, hook.NamedCheck{Name: "check-citations", Check: CheckCitations},
			hook.NamedCheck{Name: "verify-claims", Check: VerifyClaims})
	},
	"connector-dispatch": func(h *hook.Hook) int {
		return hook.Run(h, hook.NamedCheck{Name: "guard-connector", Check: GuardConnector}, hook.NamedCheck{Name: "check-size", Check: CheckSize},
			hook.NamedCheck{Name: "check-compress", Check: CheckCompress}, hook.NamedCheck{Name: "verify-claims", Check: VerifyClaims})
	},
	"plan-dispatch": func(h *hook.Hook) int {
		return hook.Run(h, hook.NamedCheck{Name: "check-size", Check: CheckSize}, hook.NamedCheck{Name: "check-citations", Check: CheckCitations},
			hook.NamedCheck{Name: "guard-plan", Check: GuardPlan}, hook.NamedCheck{Name: "check-compress", Check: CheckCompress}, hook.NamedCheck{Name: "verify-claims", Check: VerifyClaims}, hook.NamedCheck{Name: "plan-changes", Check: PlanChanges})
	},
	"subagent-dispatch": func(h *hook.Hook) int {
		return hook.Run(h, hook.NamedCheck{Name: "subagent-slop", Check: SubagentSlop}, hook.NamedCheck{Name: "check-size", Check: CheckSize}, hook.NamedCheck{Name: "check-citations", Check: CheckCitations},
			hook.NamedCheck{Name: "verify-claims", Check: VerifyClaims})
	},
}

func single(name string, check hook.Check) func(*hook.Hook) int {
	return func(h *hook.Hook) int { return hook.Run(h, hook.NamedCheck{Name: name, Check: check}) }
}

// sandbox is one case's fake $HOME, with Claude's config dir under it
// holding the logs, caches, and overlay, as `kit hook` sees them.
type sandbox struct {
	t      *testing.T
	home   string // $HOME
	claude string // $HOME/.claude
	paths  config.Paths
	// failsOpen is whether the case's runs fail open. A check that crashes
	// allows, so any other case would read the crash as its answer.
	failsOpen bool
}

// newSandbox reads the real kit.yml and rules.
func newSandbox(t *testing.T) *sandbox {
	t.Helper()
	home := testutil.Physical(t, t.TempDir())
	claude := filepath.Join(home, ".claude")
	testutil.Mkdir(t, filepath.Join(claude, "logs"))
	return &sandbox{t: t, home: home, claude: claude, paths: config.Paths{
		Root:      kitRoot,
		ClaudeDir: claude,
		Base:      filepath.Join(kitRoot, "kit.yml"),
		Overlay:   filepath.Join(claude, "claude-kit.local.yml"),
	}}
}

// newPlugin is a sandbox whose plugin root is its .claude, so it reads the
// kit.yml and rules a case writes there.
func newPlugin(t *testing.T) *sandbox {
	t.Helper()
	k := newSandbox(t)
	k.paths.Root = k.claude
	k.paths.Base = filepath.Join(k.claude, "kit.yml")
	return k
}

// kitYML writes the plugin root's kit.yml (newPlugin sandboxes only).
func (k *sandbox) kitYML(body string) {
	k.t.Helper()
	if k.paths.Root == kitRoot {
		k.t.Fatal("kitYML on a sandbox reading the real kit.yml")
	}
	testutil.Write(k.t, k.paths.Base, body)
}

// overlay writes the user overlay, claude-kit.local.yml.
func (k *sandbox) overlay(body string) {
	k.t.Helper()
	testutil.Write(k.t, k.paths.Overlay, body)
}

// result is one run: its exit status, and its output apart and merged in
// the order it was written.
type result struct {
	Status                 int
	Stdout, Stderr, Output string
}

// run runs `kit hook <name> args...` in process with payload: a string as
// is, anything else as JSON.
func (k *sandbox) run(name string, payload any, args ...string) result {
	k.t.Helper()
	raw, ok := payload.(string)
	if !ok {
		data, err := json.Marshal(payload)
		if err != nil {
			k.t.Fatal(err)
		}
		raw = string(data)
	}
	entry := entries[name]
	if entry == nil {
		k.t.Fatalf("no hook %q", name)
	}
	var stdout, stderr, merged bytes.Buffer
	h := &hook.Hook{
		Name:    name,
		Args:    args,
		Payload: hook.ParsePayload([]byte(raw)),
		Paths:   k.paths,
		Stdout:  io.MultiWriter(&stdout, &merged),
		Stderr:  io.MultiWriter(&stderr, &merged),
		Home:    k.home,
	}
	status := entry(h)
	if failed := strings.Contains(stderr.String(), "failing open"); failed != k.failsOpen {
		k.t.Errorf("%s failed open: %t, want %t; output:\n%s", name, failed, k.failsOpen, merged.String())
	}
	return result{status, stdout.String(), stderr.String(), merged.String()}
}

// classify answers every config entry at root with envelope, as `kit
// enforce classify` does with a classifier stub replaying it, so the
// gap-fill cache holds the verdicts before a hook reads them.
func (k *sandbox) classify(root, envelope string) {
	k.t.Helper()
	answer := filepath.Join(k.t.TempDir(), "answer.json")
	testutil.Write(k.t, answer, envelope)
	k.overlay("classifier: [" + strconv.Quote(testutil.Replayer(k.t, answer)[0]) + "]\n")
	cfg, _, err := sources.LoadConfig(k.paths)
	if err != nil {
		k.t.Fatal(err)
	}
	root, _ = project.Root(root)
	stated := sources.Entries(cfg, root, project.Subprojects(root))
	gapfill.Run(cfg, gapfill.Options{Root: root, CacheDir: k.paths.CacheDir(), Entries: stated, Ask: true, Timeout: time.Minute})
}

var envelope = testutil.Envelope

// verdict is one entry's answer: its key, and the fields v sets.
func verdict(e sources.Entry, v map[string]any) map[string]any {
	a := map[string]any{"id": gapfill.Key(e), "mutates": false}
	maps.Copy(a, v)
	return a
}

// editPayload is a tool call on path: tool_input.file_path, and the
// session and cwd when set.
func editPayload(tool, path, session, cwd string) map[string]any {
	p := map[string]any{"tool_name": tool, "tool_input": map[string]any{"file_path": path}}
	if session != "" {
		p["session_id"] = session
	}
	if cwd != "" {
		p["cwd"] = cwd
	}
	return p
}

func (r result) Want(t *testing.T, status int) {
	t.Helper()
	if r.Status != status {
		t.Fatalf("status %d, want %d; output:\n%s", r.Status, status, r.Output)
	}
}

func (r result) Has(t *testing.T, subs ...string) {
	t.Helper()
	for _, s := range subs {
		if !strings.Contains(r.Output, s) {
			t.Errorf("output lacks %q:\n%s", s, r.Output)
		}
	}
}

func (r result) Lacks(t *testing.T, subs ...string) {
	t.Helper()
	for _, s := range subs {
		if strings.Contains(r.Output, s) {
			t.Errorf("output has %q:\n%s", s, r.Output)
		}
	}
}

func (r result) Empty(t *testing.T) {
	t.Helper()
	if r.Output != "" {
		t.Errorf("want no output, got:\n%s", r.Output)
	}
}

const denied = `"permissionDecision":"deny"`

// Denied fails unless the hook denied the tool call: exit 0, a deny on
// stdout, nothing on stderr for the user to see.
func (r result) Denied(t *testing.T) {
	t.Helper()
	if r.Status != 0 || !strings.Contains(r.Stdout, denied) || r.Stderr != "" {
		t.Fatalf("want a quiet deny; status %d, output:\n%s", r.Status, r.Output)
	}
}

// Allowed fails unless the hook exited 0 without denying.
func (r result) Allowed(t *testing.T) {
	t.Helper()
	if r.Status != 0 || strings.Contains(r.Stdout, denied) {
		t.Fatalf("want an allow; status %d, output:\n%s", r.Status, r.Output)
	}
}

// repo makes dir a git repository with one empty commit, and returns its
// physical path.
func repo(t *testing.T, dir string) string {
	t.Helper()
	testutil.Mkdir(t, dir)
	dir = testutil.Physical(t, dir)
	testutil.Git(t, dir, "init", "-q")
	testutil.Git(t, dir, "commit", "-q", "--allow-empty", "-m", "init")
	return dir
}

// gitOut runs git in dir and returns its trimmed output.
func gitOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := git.Line(dir, args...)
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return out
}

// read is path's content; a missing file reads as "".
func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return string(data)
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}
