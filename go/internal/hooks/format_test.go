package hooks

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/cache"
	"github.com/ku5ic/claude-kit/go/internal/config"
	"github.com/ku5ic/claude-kit/go/internal/sources"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// formatEnv is one format-dispatch case. Formatter binaries are recording
// stubs: each appends "<name> <args>" to calls and changes nothing. The
// project's sit in its node_modules/.bin; on_edit's are on PATH.
type formatEnv struct {
	t                       *testing.T
	k                       *sandbox
	tmp, stubs, calls, repo string
}

// formatSetup sets PATH to the stubs, then a bash 4+ ahead of macOS
// /bin/bash, then git.
func formatSetup(t *testing.T) *formatEnv {
	t.Helper()
	tmp := testutil.Physical(t, t.TempDir())
	e := &formatEnv{t: t, k: newSandbox(t), tmp: tmp, stubs: filepath.Join(tmp, "stubs"), calls: filepath.Join(tmp, "calls"), repo: filepath.Join(tmp, "repo")}
	for _, name := range []string{"prettier", "mdformat"} {
		e.stub(filepath.Join(e.stubs, name), name)
	}
	for _, name := range []string{"prettier", "biome"} {
		e.stub(filepath.Join(e.repo, "node_modules/.bin", name), "project-"+name)
	}
	path := []string{e.stubs}
	for _, tool := range []string{"bash", "git"} {
		if p, err := exec.LookPath(tool); err == nil {
			path = append(path, filepath.Dir(p))
		}
	}
	t.Setenv("PATH", strings.Join(append(path, "/usr/bin", "/bin"), ":"))
	testutil.Git(t, e.repo, "init", "-q", "-b", "main")
	testutil.Write(t, filepath.Join(e.repo, ".gitignore"), "node_modules\n")
	return e
}

// stub writes an executable that records "<label> <args>".
func (e *formatEnv) stub(path, label string) {
	testutil.Stub(e.t, path, `echo "`+label+` $*" >>"`+e.calls+"\"\n")
}

func (e *formatEnv) format(file string) result {
	e.t.Helper()
	testutil.Write(e.t, file, "content\n")
	return e.k.run("format-dispatch", map[string]any{"tool_input": map[string]any{"file_path": file}, "cwd": e.repo})
}

// callsWant checks the recorded calls, trailing newlines trimmed.
func (e *formatEnv) callsWant(want string) {
	e.t.Helper()
	if got := strings.TrimRight(read(e.t, e.calls), "\n"); got != want {
		e.t.Errorf("calls %q, want %q", got, want)
	}
}

var fixerProposal = testutil.FixerProposal

// Not parallel: each case sets PATH.
func TestFormatDispatch(t *testing.T) {
	t.Run("a file nothing claims is left untouched", func(t *testing.T) {
		e := formatSetup(t)
		e.k.classify(e.repo, envelope(t, nil, nil, nil))
		e.format(filepath.Join(e.repo, "a.ts")).Want(t, 0)
		e.callsWant("")
	})
	t.Run("the project's lint-staged fixer formats the edited file, a path with spaces as one argument", func(t *testing.T) {
		e := formatSetup(t)
		testutil.Write(t, filepath.Join(e.repo, "package.json"), `{"lint-staged":{"*.ts":"prettier --write"}}`)
		entry := sources.Entry{Source: "lint-staged", File: "package.json", Name: "*.ts", Dir: ".", Body: sources.Body{Text: "prettier --write"}, Files: []string{"*.ts"}, PassFiles: true, Stage: "pre-commit"}
		e.k.classify(e.repo, envelope(t, []map[string]any{verdict(entry, map[string]any{"role": "fixer", "mutates": true})}, nil, nil))
		e.format(filepath.Join(e.repo, "src", "my file.ts")).Want(t, 0)
		e.callsWant("project-prettier --write src/my file.ts")
	})
	t.Run("a Prettier config and a [tool.ruff] table each format by evidence", func(t *testing.T) {
		e := formatSetup(t)
		testutil.Write(t, filepath.Join(e.repo, ".prettierrc"), "{}\n")
		testutil.Write(t, filepath.Join(e.repo, "pyproject.toml"), "[tool.ruff]\n")
		e.stub(filepath.Join(e.repo, ".venv/bin/ruff"), "ruff")
		testutil.Write(t, filepath.Join(e.repo, ".gitignore"), "node_modules\n.venv\n")
		e.k.classify(e.repo, envelope(t, nil, nil, []map[string]any{fixerProposal("prettier --write", ".prettierrc", "*.ts"), fixerProposal("ruff format", "pyproject.toml", "*.py")}))
		e.format(filepath.Join(e.repo, "a.ts")).Want(t, 0)
		e.format(filepath.Join(e.repo, "b.py")).Want(t, 0)
		e.callsWant("project-prettier --write --ignore-unknown a.ts\nruff format b.py")
	})
	t.Run("two formatters claiming a file leave it alone", func(t *testing.T) {
		e := formatSetup(t)
		testutil.Write(t, filepath.Join(e.repo, ".prettierrc"), "{}\n")
		testutil.Write(t, filepath.Join(e.repo, "biome.json"), "{}\n")
		e.k.classify(e.repo, envelope(t, nil, nil, []map[string]any{fixerProposal("prettier --write", ".prettierrc", "*.ts"), fixerProposal("biome format --write", "biome.json", "*.ts")}))
		e.format(filepath.Join(e.repo, "a.ts")).Want(t, 0)
		e.callsWant("")
	})
	t.Run("prettierd's stdout replaces the file through a symlink, which stays one; a failure leaves it", func(t *testing.T) {
		e := formatSetup(t)
		testutil.Stub(t, filepath.Join(e.stubs, "prettierd"), "[[ -e "+strconv.Quote(filepath.Join(e.tmp, "fail"))+" ]] && { echo partial; exit 1; }\necho formatted\n")
		e.k.classify(e.repo, envelope(t, nil, nil, nil))
		testutil.Write(t, filepath.Join(e.repo, "AGENTS.md"), "x\n")
		link := filepath.Join(e.repo, "CLAUDE.md")
		if err := os.Symlink("AGENTS.md", link); err != nil {
			t.Fatal(err)
		}
		e.k.run("format-dispatch", map[string]any{"tool_input": map[string]any{"file_path": link}, "cwd": e.repo}).Want(t, 0)
		if got := read(t, filepath.Join(e.repo, "AGENTS.md")); got != "formatted\n" {
			t.Errorf("AGENTS.md = %q", got)
		}
		if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
			t.Error("CLAUDE.md is no longer a symlink")
		}
		testutil.Touch(t, filepath.Join(e.tmp, "fail"))
		e.format(filepath.Join(e.repo, "b.md")).Want(t, 0)
		if got := read(t, filepath.Join(e.repo, "b.md")); got != "content\n" {
			t.Errorf("b.md = %q after a failed run", got)
		}
	})
	t.Run("a project fixer that can't run stops on_edit, and says why", func(t *testing.T) {
		e := formatSetup(t)
		testutil.Write(t, filepath.Join(e.repo, ".prettierrc"), "{}\n")
		testutil.Write(t, filepath.Join(e.repo, "package.json"), `{"devDependencies":{"dprint":"1"}}`)
		e.k.classify(e.repo, envelope(t, nil, nil, []map[string]any{fixerProposal("dprint fmt", ".prettierrc", "*.md")}))
		e.format(filepath.Join(e.repo, "a.md")).Want(t, 0)
		e.callsWant("")
		// What kit explain stop prints as the last per-edit run.
		if report := read(t, cache.EditReport(e.k.paths.CacheDir(), e.repo)); !strings.HasPrefix(report, "SKIP fix (evidence .prettierrc) (dprint declared in package.json but not installed") {
			t.Errorf("per-edit report:\n%s", report)
		}
	})
	t.Run("an overlay's on_edit rule for .toml runs", func(t *testing.T) {
		e := formatSetup(t)
		e.stub(filepath.Join(e.stubs, "taplo"), "taplo")
		e.k.classify(e.repo, envelope(t, nil, nil, nil))
		e.k.overlay(read(t, e.k.paths.Overlay) + "on_edit:\n  - {globs: [\"*.toml\"], run: [{cmd: \"taplo fmt {file}\"}]}\n")
		e.format(filepath.Join(e.repo, "a.toml")).Want(t, 0)
		e.callsWant("taplo fmt " + filepath.Join(e.repo, "a.toml"))
	})
	t.Run("a file name never runs as code in an on_edit cmd or note", func(t *testing.T) {
		e := formatSetup(t)
		e.stub(filepath.Join(e.stubs, "taplo"), "taplo")
		e.k.classify(e.repo, envelope(t, nil, nil, nil))
		e.k.overlay(read(t, e.k.paths.Overlay) + "on_edit:\n  - {globs: [\"*.toml\"], run: [{cmd: \"taplo '{file}'\"}], note: \"taplo -c 'x {file}'\"}\n")
		name := "a$(touch ran).toml"
		testutil.Touch(t, filepath.Join(e.repo, name))
		r := e.format(filepath.Join(e.repo, name))
		r.Want(t, 0)
		r.Has(t, "SKIP note: taplo")
		e.callsWant("taplo " + filepath.Join(e.repo, name))
		if exists(filepath.Join(e.repo, "ran")) {
			t.Error("the file name ran as code")
		}
	})
	t.Run("a cmd whose tool is only on PATH under another name falls through to the next", func(t *testing.T) {
		e := formatSetup(t)
		e.stub(filepath.Join(e.stubs, "fdfind"), "fdfind")
		e.stub(filepath.Join(e.stubs, "taplo"), "taplo")
		// bash and git alone, so no real fd beside them answers for the stub.
		tools := t.TempDir()
		for _, tool := range []string{"bash", "git"} {
			if p, err := exec.LookPath(tool); err == nil {
				if err := os.Symlink(p, filepath.Join(tools, tool)); err != nil {
					t.Fatal(err)
				}
			}
		}
		t.Setenv("PATH", strings.Join([]string{e.stubs, tools, "/usr/bin", "/bin"}, ":"))
		e.k.classify(e.repo, envelope(t, nil, nil, nil))
		e.k.overlay(read(t, e.k.paths.Overlay) + "on_edit:\n  - {globs: [\"*.toml\"], run: [{cmd: \"fd {file}\"}, {cmd: \"taplo fmt {file}\"}]}\n")
		e.format(filepath.Join(e.repo, "a.toml")).Want(t, 0)
		e.callsWant("taplo fmt " + filepath.Join(e.repo, "a.toml"))
	})
	t.Run("an on_edit rule whose only cmd is empty leaves the earlier rule's chain", func(t *testing.T) {
		e := formatSetup(t)
		e.stub(filepath.Join(e.stubs, "taplo"), "taplo")
		e.k.classify(e.repo, envelope(t, nil, nil, nil))
		e.k.overlay(read(t, e.k.paths.Overlay) + "on_edit:\n  - {globs: [\"*.toml\"], run: [{cmd: \"taplo fmt {file}\"}]}\n  - {globs: [\"*.toml\"], run: [{cmd: \"\"}]}\n")
		e.format(filepath.Join(e.repo, "a.toml")).Want(t, 0)
		e.callsWant("taplo fmt " + filepath.Join(e.repo, "a.toml"))
	})
	t.Run("a shell file's shellcheck note shows its output on stderr", func(t *testing.T) {
		e := formatSetup(t)
		testutil.Stub(t, filepath.Join(e.stubs, "shellcheck"), "echo \"SC2086 in $1\" >&2\nexit 1\n")
		e.k.classify(e.repo, envelope(t, nil, nil, nil))
		r := e.format(filepath.Join(e.repo, "run.sh"))
		r.Want(t, 0)
		if want := "SC2086 in " + filepath.Join(e.repo, "run.sh"); !strings.Contains(r.Stderr, want) {
			t.Errorf("stderr lacks %q:\n%s", want, r.Stderr)
		}
	})
}

// A repo the session didn't start in runs its own code as it formats: its
// prettier.config.js, or its node_modules.
// Not parallel: each case sets PATH.
func TestFormatDispatchStaysInTheSessionsRepo(t *testing.T) {
	// start is SessionStart in dir, and edit then an edit of file with the
	// payload's cwd in cwd.
	start := func(e *formatEnv, dir string) {
		e.k.run("inject-context", map[string]any{"session_id": "s1", "cwd": dir, "source": "startup"})
	}
	edit := func(e *formatEnv, cwd, file string) {
		testutil.Write(e.t, file, "content\n")
		e.k.run("format-dispatch", map[string]any{"tool_input": map[string]any{"file_path": file}, "cwd": cwd, "session_id": "s1"}).Want(e.t, 0)
	}
	other := func(e *formatEnv) string {
		dir := filepath.Join(e.tmp, "other")
		testutil.Mkdir(e.t, dir)
		testutil.Git(e.t, dir, "init", "-q")
		return dir
	}
	formats := func(e *formatEnv, file string) { e.t.Helper(); e.callsWant("prettier --write " + file) }

	t.Run("another repo's file isn't formatted, even from inside it", func(t *testing.T) {
		e := formatSetup(t)
		start(e, e.repo)
		dir := other(e)
		edit(e, dir, filepath.Join(dir, "a.md"))
		e.callsWant("")
		// A compaction reports the cwd the session moved to.
		e.k.run("inject-context", map[string]any{"session_id": "s1", "cwd": dir, "source": "compact"})
		edit(e, dir, filepath.Join(dir, "a.md"))
		e.callsWant("")
		file := filepath.Join(e.repo, "sub", "a.md")
		edit(e, dir, file)
		formats(e, file)
	})
	t.Run("a repo inside the session's isn't it", func(t *testing.T) {
		e := formatSetup(t)
		start(e, e.repo)
		dir := filepath.Join(e.repo, "vendor", "x")
		testutil.Mkdir(t, dir)
		testutil.Git(t, dir, "init", "-q")
		edit(e, e.repo, filepath.Join(dir, "a.md"))
		e.callsWant("")
	})
	t.Run("a linked worktree is the session's repo, and one that only claims to be isn't", func(t *testing.T) {
		e := formatSetup(t)
		start(e, e.repo)
		testutil.GitID(t, e.repo, "commit", "-q", "--allow-empty", "-m", "init")
		wt := filepath.Join(e.tmp, "wt")
		testutil.Git(t, e.repo, "worktree", "add", "-q", wt)
		fake := filepath.Join(e.tmp, "fake")
		testutil.Write(t, filepath.Join(fake, ".git"), read(t, filepath.Join(wt, ".git")))
		edit(e, wt, filepath.Join(fake, "a.md"))
		e.callsWant("")
		edit(e, wt, filepath.Join(wt, "a.md"))
		formats(e, filepath.Join(wt, "a.md"))
	})
	t.Run("a repo whose core.worktree names the session's isn't it", func(t *testing.T) {
		e := formatSetup(t)
		start(e, e.repo)
		for _, dir := range []string{other(e), filepath.Join(e.repo, "nested")} {
			testutil.Mkdir(t, dir)
			testutil.Git(t, dir, "init", "-q")
			testutil.Git(t, dir, "config", "core.worktree", e.repo)
			edit(e, e.repo, filepath.Join(dir, "a.md"))
		}
		e.callsWant("")
	})
	t.Run("a session outside git formats only files outside git below it", func(t *testing.T) {
		e := formatSetup(t)
		plain := filepath.Join(e.tmp, "plain")
		testutil.Mkdir(t, plain)
		start(e, plain)
		edit(e, plain, filepath.Join(e.repo, "a.md"))
		edit(e, plain, filepath.Join(e.tmp, "elsewhere", "a.md"))
		e.callsWant("")
		edit(e, plain, filepath.Join(plain, "a.md"))
		formats(e, filepath.Join(plain, "a.md"))
	})
	t.Run("with no SessionStart on record, the payload's cwd is the session's repo", func(t *testing.T) {
		e := formatSetup(t)
		dir := other(e)
		edit(e, e.repo, filepath.Join(dir, "a.md"))
		e.callsWant("")
		edit(e, dir, filepath.Join(dir, "a.md"))
		formats(e, filepath.Join(dir, "a.md"))
	})
}

// A formatter that fails, or whose child outlives the limit, says so and
// changes nothing later.
func TestOnEditReportsAFailedFormatter(t *testing.T) {
	path := filepath.Join(testutil.Physical(t, t.TempDir()), "a.md")
	testutil.Write(t, path, "content\n")
	bin := t.TempDir()
	testutil.Stub(t, filepath.Join(bin, "bad"), "exit 3\n")
	testutil.Stub(t, filepath.Join(bin, "slow"), `(sleep 2; echo late >"$1") & wait`+"\n")
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	run := func(cmd string, stdout bool, limit time.Duration) string {
		return onEdit([]config.EditCommand{{Cmd: cmd + " {file}", Stdout: stdout}}, path, filepath.Dir(path), time.Now().Add(limit))
	}
	for _, stdout := range []bool{false, true} {
		if got := run("bad", stdout, time.Minute); got != "FAIL on_edit: bad {file} (exit status 3)\n" {
			t.Errorf("stdout %v: %q", stdout, got)
		}
	}
	if got := run("slow", false, 300*time.Millisecond); got != "FAIL on_edit: slow {file} (out of time)\n" {
		t.Errorf("past the limit: %q", got)
	}
	time.Sleep(2500 * time.Millisecond)
	if got := read(t, path); got != "content\n" {
		t.Errorf("the formatter's child wrote %q after the limit", got)
	}
}
