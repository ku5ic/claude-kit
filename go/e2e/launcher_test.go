package e2e

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// bin/kit picks the binary for this platform and plugin version. These run
// the real launcher, so they need go/build.sh run first (CI builds before
// testing). Its #!/bin/sh is bash on macOS and dash on Debian.
func TestLauncher(t *testing.T) {
	t.Parallel()
	for _, shell := range []string{"bash", "sh", "dash"} {
		t.Run(shell, func(t *testing.T) {
			t.Parallel()
			if _, err := exec.LookPath(shell); err != nil {
				t.Skip(err) // kit: allow Alpine and Fedora have no dash
			}
			testLauncher(t, shell)
		})
	}
}

func testLauncher(t *testing.T, shell string) {
	k := New(t)
	kitFile := func(name string) string { return filepath.Join(kitRoot, name) }
	t.Run("a hook blocks through the built binary", func(t *testing.T) {
		r := k.exec(kitFile("bin/kit"), `{"tool_name":"Bash","tool_input":{"command":"git push --force origin main"}}`, "hook", "guard-bash")
		r.Want(t, 2)
		r.Has(t, "kit bash: BLOCKED ")
	})
	t.Run("a subcommand prints through the built binary", func(t *testing.T) {
		r := k.exec(kitFile("bin/kit"), "", "version")
		r.Want(t, 0)
		if r.Stdout == "" {
			t.Error("version printed nothing")
		}
	})

	// A copy of the launcher with no binary beside it.
	bare := filepath.Join(t.TempDir(), "kit")
	raw, err := os.ReadFile(kitFile("bin/kit"))
	if err != nil {
		t.Fatal(err)
	}
	Write(t, bare, string(raw))
	t.Run("without a binary a hook fails open, printing nothing to stdout", func(t *testing.T) {
		r := k.exec(shell, "{}", bare, "hook", "guard-bash")
		r.Want(t, 0)
		r.Has(t, "kit: no binary for")
		if r.Stdout != "" {
			t.Errorf("stdout = %q", r.Stdout)
		}
	})
	t.Run("without a binary SessionStart tells the user and Claude in one JSON object", func(t *testing.T) {
		r := k.exec(shell, "{}", bare, "hook", "inject-context")
		r.Want(t, 0)
		var out struct {
			SystemMessage      string `json:"systemMessage"`
			HookSpecificOutput struct {
				HookEventName     string `json:"hookEventName"`
				AdditionalContext string `json:"additionalContext"`
			} `json:"hookSpecificOutput"`
		}
		if err := json.Unmarshal([]byte(r.Stdout), &out); err != nil {
			t.Fatalf("stdout is not one JSON object: %v\n%s", err, r.Stdout)
		}
		if !strings.Contains(out.SystemMessage, "guard is off") ||
			out.HookSpecificOutput.HookEventName != "SessionStart" ||
			out.HookSpecificOutput.AdditionalContext != out.SystemMessage {
			t.Errorf("unexpected output:\n%s", r.Stdout)
		}
	})
	t.Run("without a binary a command fails with 127", func(t *testing.T) {
		r := k.exec(shell, "", bare, "version")
		r.Want(t, 127)
		r.Has(t, "build it with go/build.sh")
	})

	// A shell that isn't bash would fail to parse the script and exit 2,
	// which blocks the call.
	t.Run("an exported BASH_VERSION doesn't pass for bash", func(t *testing.T) {
		k := New(t)
		k.Setenv("BASH_VERSION", "5.3")
		k.exec(shell, "", bare, "version").Want(t, 127)
	})

	// In sh's posix mode, a failed redirection on a builtin ends the script
	// with an error, where a hook must fail open.
	t.Run("KIT_DEV in a folder it can't write to fails open", func(t *testing.T) {
		root := t.TempDir()
		Write(t, filepath.Join(root, "bin/kit"), string(raw))
		if err := os.Chmod(filepath.Join(root, "bin"), 0o555); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(filepath.Join(root, "bin"), 0o755) })
		k := New(t)
		k.Setenv("KIT_DEV", "1")
		k.exec(shell, "{}", filepath.Join(root, "bin/kit"), "hook", "guard-bash").Want(t, 0)
	})

	// install is a plugin tree whose plugin.json names version 9.9.9, with
	// no binary yet, and a sandbox whose curl records each run in log, then
	// runs extra.
	install := func(t *testing.T, extra string) (k *Kit, launcher, log string) {
		root := t.TempDir()
		Write(t, filepath.Join(root, "bin/kit"), string(raw))
		Write(t, filepath.Join(root, ".claude-plugin/plugin.json"), `{"name": "claude-kit", "version": "9.9.9"}`)
		stubs := t.TempDir()
		log = filepath.Join(stubs, "curl.log")
		testutil.FakeTool(t, filepath.Join(stubs, "curl"), log, extra)
		k = New(t)
		k.PrependPath(stubs)
		return k, filepath.Join(root, "bin/kit"), log
	}

	// release is a curl that serves a fake binary, and as its .sha256 the
	// checksum of sum's output.
	release := func(sum string) string {
		return `bin='#!/bin/sh\necho fetched "$@"\n'
case "$*" in *.sha256*) ` + sum + ` | { sha256sum 2>/dev/null || shasum -a 256; }; exit ;; esac
while [ "$1" != -o ]; do shift; done
printf "$bin" >"$2"`
	}

	t.Run("a missing binary is downloaded from the matching release once, checksum first", func(t *testing.T) {
		k, launcher, log := install(t, release(`printf "$bin"`))
		r := k.exec(shell, "", launcher, "version")
		r.Want(t, 0)
		r.Has(t, "fetched version")
		k.exec(shell, "", launcher, "version").Has(t, "fetched version")
		calls := testutil.Calls(t, log)
		if len(calls) != 2 {
			t.Errorf("curl ran %d times, want twice, the .sha256 and the binary:\n%s", len(calls), strings.Join(calls, "\n"))
		}
		for _, call := range calls {
			if !strings.Contains(call, "--proto =https --proto-redir =https ") {
				t.Errorf("curl call isn't held to HTTPS: %s", call)
			}
		}
		want := "releases/download/v9.9.9/kit-9.9.9-" + runtime.GOOS + "-" + runtime.GOARCH
		if !strings.Contains(strings.Join(calls, "\n"), want+".sha256") {
			t.Errorf("curl URL lacks %s.sha256:\n%s", want, strings.Join(calls, "\n"))
		}
	})

	t.Run("a download whose checksum doesn't match never runs", func(t *testing.T) {
		k, launcher, _ := install(t, release(`printf 'something else'`))
		r := k.exec(shell, "", launcher, "version")
		r.Want(t, 127)
		r.Has(t, "no binary for")
	})

	t.Run("KIT_DEV builds into bin/ when the launcher is called by a relative path", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		Write(t, filepath.Join(root, "bin/kit"), string(raw))
		Write(t, filepath.Join(root, ".claude-plugin/plugin.json"), `{"name": "claude-kit", "version": "9.9.9"}`)
		Write(t, filepath.Join(root, "go/cmd/kit/main.go"), "package main\n")
		build, err := os.ReadFile(kitFile("go/build.sh"))
		if err != nil {
			t.Fatal(err)
		}
		Stub(t, filepath.Join(root, "go/build.sh"), string(build))
		stubs := t.TempDir()
		// go env answers build.sh's host target; go build -o <out> writes a
		// fake binary at out, as go does.
		Stub(t, filepath.Join(stubs, "go"), `[ "$1" = env ] && exit 0
while [ "$1" != -o ]; do shift; done
mkdir -p "$(dirname "$2")"
printf '#!/bin/sh\necho built "$@"\n' >"$2"
chmod +x "$2"
`)
		k := New(t)
		k.Dir = root
		k.PrependPath(stubs)
		k.Setenv("KIT_DEV", "1")
		r := k.exec(shell, "", "bin/kit", "x")
		r.Want(t, 0)
		r.Has(t, "built x")
		if Exists(filepath.Join(root, "go/bin")) {
			t.Error("the build wrote under go/bin")
		}
	})

	t.Run("KIT_DEV keeps the last good binary when a new build can't start", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		Write(t, filepath.Join(root, "bin/kit"), string(raw))
		Write(t, filepath.Join(root, ".claude-plugin/plugin.json"), `{"name": "claude-kit", "version": "9.9.9"}`)
		main := filepath.Join(root, "go/cmd/kit/main.go")
		Write(t, main, "package main\n")
		build, err := os.ReadFile(kitFile("go/build.sh"))
		if err != nil {
			t.Fatal(err)
		}
		Stub(t, filepath.Join(root, "go/build.sh"), string(build))
		// gostub is a go whose build writes a binary that prints body's
		// first word, or exits 2 at start, as a Go program that panics in
		// init does.
		gostub := func(body string) string {
			dir := t.TempDir()
			Stub(t, filepath.Join(dir, "go"), `[ "$1" = env ] && exit 0
while [ "$1" != -o ]; do shift; done
mkdir -p "$(dirname "$2")"
printf '#!/bin/sh\n`+body+`\n' >"$2"
chmod +x "$2"
`)
			return dir
		}
		run := func(stubs string) Result {
			k := New(t)
			k.Dir = root
			k.PrependPath(stubs)
			k.Setenv("KIT_DEV", "1")
			return k.exec(shell, "", "bin/kit", "x")
		}
		run(gostub(`echo good "$@"`)).Has(t, "good x")
		// The source changes, and the new build panics at start.
		later := time.Now().Add(time.Minute)
		if err := os.Chtimes(main, later, later); err != nil {
			t.Fatal(err)
		}
		r := run(gostub(`echo panic: init >&2; exit 2`))
		r.Want(t, 0)
		r.Has(t, "good x", "the new build can't start")
	})

	t.Run("KIT_DEV says it runs the last good binary when go/ doesn't build, and rebuilds only once go/ changes", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		Write(t, filepath.Join(root, "bin/kit"), string(raw))
		Write(t, filepath.Join(root, ".claude-plugin/plugin.json"), `{"name": "claude-kit", "version": "9.9.9"}`)
		main := filepath.Join(root, "go/cmd/kit/main.go")
		Write(t, main, "package main\n")
		build, err := os.ReadFile(kitFile("go/build.sh"))
		if err != nil {
			t.Fatal(err)
		}
		Stub(t, filepath.Join(root, "go/build.sh"), string(build))
		good, broken := t.TempDir(), t.TempDir()
		Stub(t, filepath.Join(good, "go"), `[ "$1" = env ] && exit 0
while [ "$1" != -o ]; do shift; done
printf '#!/bin/sh\necho good "$@"\n' >"$2"
chmod +x "$2"
`)
		calls := filepath.Join(t.TempDir(), "go.calls")
		testutil.FakeTool(t, filepath.Join(broken, "go"), calls, `[ "$1" = env ] && exit 0
echo "syntax error" >&2
exit 1`)
		run := func(stubs string) Result {
			k := New(t)
			k.Dir = root
			k.PrependPath(stubs)
			k.Setenv("KIT_DEV", "1")
			return k.exec(shell, "", "bin/kit", "x")
		}
		touch := func(path string, at time.Time) {
			if err := os.Chtimes(path, at, at); err != nil {
				t.Fatal(err)
			}
		}
		run(good).Has(t, "good x")
		// The source changes after the good build, and before the broken one.
		touch(filepath.Join(root, "bin", "kit-dev-"+runtime.GOOS+"-"+runtime.GOARCH), time.Now().Add(-2*time.Minute))
		touch(main, time.Now().Add(-time.Minute))
		for range 2 {
			r := run(broken)
			r.Want(t, 0)
			r.Has(t, "good x", "go/ doesn't build; running the last good one")
		}
		builds := func() int {
			n := 0
			for _, c := range testutil.Calls(t, calls) {
				if _, args, _ := strings.Cut(c, "|"); strings.HasPrefix(args, "build") {
					n++
				}
			}
			return n
		}
		if n := builds(); n != 1 {
			t.Errorf("go built %d times for one unchanged source, want once", n)
		}
		touch(main, time.Now().Add(time.Minute))
		run(broken)
		if n := builds(); n != 2 {
			t.Errorf("go built %d times after the source changed, want twice", n)
		}
	})

	// A file saved while go/build.sh runs is newer than the build's start,
	// so the next call builds it, whether the build failed or not.
	t.Run("KIT_DEV rebuilds a source saved during the last build", func(t *testing.T) {
		t.Parallel()
		for _, fails := range []bool{true, false} {
			root := t.TempDir()
			Write(t, filepath.Join(root, "bin/kit"), string(raw))
			Write(t, filepath.Join(root, ".claude-plugin/plugin.json"), `{"name": "claude-kit", "version": "9.9.9"}`)
			main := filepath.Join(root, "go/cmd/kit/main.go")
			Write(t, main, "package main\n")
			build, err := os.ReadFile(kitFile("go/build.sh"))
			if err != nil {
				t.Fatal(err)
			}
			Stub(t, filepath.Join(root, "go/build.sh"), string(build))
			end := "while [ \"$1\" != -o ]; do shift; done\nprintf '#!/bin/sh\\necho good \"$@\"\\n' >\"$2\"\nchmod +x \"$2\"\n"
			if fails {
				end = "echo \"syntax error\" >&2\nexit 1\n"
			}
			stubs, calls := t.TempDir(), filepath.Join(t.TempDir(), "go.calls")
			// The save lands mid-build, a second before the build ends.
			testutil.FakeTool(t, filepath.Join(stubs, "go"), calls, "[ \"$1\" = env ] && exit 0\ntouch "+strconv.Quote(main)+"\nsleep 1\n"+end)
			run := func() {
				k := New(t)
				k.Dir = root
				k.PrependPath(stubs)
				k.Setenv("KIT_DEV", "1")
				k.exec(shell, "", "bin/kit", "x")
			}
			run()
			run()
			n := 0
			for _, c := range testutil.Calls(t, calls) {
				if _, args, _ := strings.Cut(c, "|"); strings.HasPrefix(args, "build") {
					n++
				}
			}
			if n != 2 {
				t.Errorf("build fails=%v: go built %d times, want twice: the save during the first build is newer than its start", fails, n)
			}
		}
	})

	t.Run("a failed download is not retried within a minute", func(t *testing.T) {
		k, launcher, log := install(t, "exit 22")
		k.exec(shell, "{}", launcher, "hook", "inject-context").Want(t, 0)
		k.exec(shell, "{}", launcher, "hook", "inject-context").Want(t, 0)
		if n := len(testutil.Calls(t, log)); n != 1 {
			t.Errorf("curl ran %d times, want once", n)
		}
	})

	t.Run("a guard never downloads, since its timeout is shorter than curl's", func(t *testing.T) {
		k, launcher, log := install(t, "exit 22")
		k.exec(shell, "{}", launcher, "hook", "guard-bash").Want(t, 0)
		if calls := testutil.Calls(t, log); calls != nil {
			t.Errorf("guard-bash ran curl:\n%s", strings.Join(calls, "\n"))
		}
	})

	t.Run("a status line never downloads, since each refresh cancels it", func(t *testing.T) {
		k, launcher, log := install(t, "exit 22")
		k.exec(shell, "{}", launcher, "statusline").Want(t, 127)
		if calls := testutil.Calls(t, log); calls != nil {
			t.Errorf("a status line ran curl:\n%s", strings.Join(calls, "\n"))
		}
	})

	// marketplace is install in Claude Code's layout: the launcher under
	// marketplaces/ku5ic/bin, with nothing beside it, and a fake binary in
	// cache/ku5ic/kit/<version>/bin for each of versions.
	marketplace := func(t *testing.T, extra string, versions ...string) (k *Kit, launcher, log string) {
		k, from, log := install(t, extra)
		plugins := filepath.Join(t.TempDir(), "plugins")
		root := filepath.Join(plugins, "marketplaces/ku5ic")
		testutil.Mkdir(t, filepath.Dir(root))
		if err := os.Rename(filepath.Dir(filepath.Dir(from)), root); err != nil {
			t.Fatal(err)
		}
		for _, v := range versions {
			name := "kit-" + v + "-" + runtime.GOOS + "-" + runtime.GOARCH
			Stub(t, filepath.Join(plugins, "cache/ku5ic/kit", v, "bin", name), "echo cached "+v+" \"$@\"\n")
		}
		return k, filepath.Join(root, "bin/kit"), log
	}
	noCurl := func(t *testing.T, log string) {
		t.Helper()
		if calls := testutil.Calls(t, log); calls != nil {
			t.Errorf("curl ran:\n%s", strings.Join(calls, "\n"))
		}
	}

	t.Run("a marketplace launcher with no binary runs the same version's from the cache, with no download", func(t *testing.T) {
		k, launcher, log := marketplace(t, "exit 22", "9.9.8", "9.9.9")
		for _, args := range [][]string{{"statusline"}, {"hook", "guard-bash"}, {"version"}, {"hook", "inject-context"}} {
			r := k.exec(shell, "{}", append([]string{launcher}, args...)...)
			r.Want(t, 0)
			if got, want := r.Stdout, "cached 9.9.9 "+strings.Join(args, " ")+"\n"; got != want {
				t.Errorf("%v: stdout = %q, want %q", args, got, want)
			}
		}
		noCurl(t, log)
	})

	t.Run("a marketplace launcher never runs another version's", func(t *testing.T) {
		k, launcher, log := marketplace(t, release(`printf "$bin"`), "9.9.8")
		r := k.exec(shell, "", launcher, "statusline")
		r.Want(t, 127)
		if r.Stdout != "" {
			t.Errorf("a status line printed %q", r.Stdout)
		}
		r = k.exec(shell, "{}", launcher, "hook", "guard-bash")
		r.Want(t, 0)
		if r.Stdout != "" {
			t.Errorf("a guard printed %q", r.Stdout)
		}
		noCurl(t, log)
		k.exec(shell, "", launcher, "version").Has(t, "fetched version")
	})

	t.Run("a marketplace launcher with no cache downloads for the CLI alone", func(t *testing.T) {
		k, launcher, log := marketplace(t, release(`printf "$bin"`))
		k.exec(shell, "", launcher, "statusline").Want(t, 127)
		noCurl(t, log)
		k.exec(shell, "", launcher, "version").Has(t, "fetched version")
	})

	t.Run("its own binary comes before the cache's", func(t *testing.T) {
		k, launcher, _ := marketplace(t, "exit 22", "9.9.9")
		Stub(t, filepath.Join(filepath.Dir(launcher), "kit-9.9.9-"+runtime.GOOS+"-"+runtime.GOARCH), "echo own\n")
		if r := k.exec(shell, "", launcher, "version"); r.Stdout != "own\n" {
			t.Errorf("stdout = %q, want its own binary's", r.Stdout)
		}
	})
}
