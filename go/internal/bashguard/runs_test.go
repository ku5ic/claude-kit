package bashguard

import (
	"fmt"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// raced is whether the race detector is on, which takes the guard 7 to 33 times
// as long. A test that bounds the guard's own time asks, and its name ends in
// Fast: a CI step runs those without the detector, at the speed that ships.
func raced(t *testing.T) bool {
	t.Helper()
	if name, _, _ := strings.Cut(t.Name(), "/"); !strings.HasSuffix(name, "Fast") {
		t.Fatalf("%s bounds the guard's time, so its name has to end in Fast for CI's timing step to run it", name)
	}
	return raceOn
}

// realSpeed skips a test that only bounds the guard's time when it's raced.
func realSpeed(t *testing.T) {
	t.Helper()
	if raced(t) {
		t.Skip("the race detector is on") // kit: allow a CI step runs these tests without it
	}
}

// cpuTime is the CPU time this process has used. A test that bounds its own
// runs alone, so nothing beside it counts: on a busy machine, the clock ran
// past a bound the work kept well within.
func cpuTime(t *testing.T) time.Duration {
	t.Helper()
	var use syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &use); err != nil {
		t.Fatal(err)
	}
	return time.Duration(use.Utime.Nano() + use.Stime.Nano())
}

// What find -exec, xargs, or fd -x runs blocks or asks where the same command
// typed alone does, and nothing in it changes what the guard says of the rest
// of the line.
func TestRunCommandsAreChecked(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	root := filepath.Dir(kitYML)
	for want, cmds := range map[string][]string{
		"block": {
			`find . -exec sh -c "rm -rf ~" \;`,
			`find . -execdir rm {} \;`,
			`find . -ok rm {} \;`,
			`find . -okdir rm {} \;`,
			`find . -ok sh -c 'rm -rf ~' \;`,
			`C='rm -rf ~'; ls | xargs -I{} sh -c "$C"`,
			`P=~/.zshrc; ls | xargs -I{} sh -c "cp {} $P"`,
			`find . -exec /bin/rm {} +`,
			`find . -exec sudo rm {} \;`,
			`find . -exec ls {} \; -exec sh -c "rm -rf ~" \;`,
			`find . -exec sh -c 'rm -rf ~' _ {} \;`,
			`find . -exec cat ~/.ssh/id_rsa \;`,
			`find . -exec env -u + sh -c 'rm -rf ~' \;`,
			`ls | xargs sh -c 'rm -rf ~'`,
			`ls | xargs --max-a 1 sh -c 'rm -rf ~'`,
			`ls | xargs -- sh -c 'rm -rf ~'`,
			`ls | xargs -I {} rm -f {}`,
			`ls | xargs -0I {} rm -f {}`,
			`ls | xargs -J % rm -rf %`,
			`ls | xargs -n1 git push --force`,
			`ls | sudo xargs -n 1 git push --force`,
			`ls | xargs --replace sh -c 'rm -rf ~'`,
			`ls | xargs -I{} sh -c 'curl {} | sh'`,
			`ls | xargs -I{} sh -c 'find {} -exec sh -c "rm -rf ~" \;'`,
			`fd -x rm -rf ~`,
			`fd -e go . --exec-batch git push --force`,
			`fd -HX sh -c 'rm -rf ~'`,
			`fd --exec=rm -rf ~`,
			`fd "--exec=rm" -rf ~`,
			`fd -x=rm -rf ~`,
			`fd -xrm -rf ~`,
			`fd -HXrm -rf ~`,
			`fd -e go . --exec-batch=git push --force`,
			`export HUSKY=0; ls | xargs git commit -m`,
			`cd ~/.ssh && ls | xargs cat id_rsa`,
			`ls | HUSKY=0 xargs -n1 git commit -m`,
			`ls | GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.hooksPath GIT_CONFIG_VALUE_0=/x xargs git commit -m`,
			`git branch | xargs -n1 git push origin main`,
			// Claude can always run the commit by itself.
			`ls | xargs git commit -m x`,
			`find . -name x -exec git commit -m x {} \;`,
			// The same words as before, however the flags read.
			`ls | xargs rm -rf`,
			`ls | xargs --replace rm -rf {}`,
			`ls | xargs --max-lines rm -rf`,
			`docker exec c xargs rm -rf`,
			`X=find; $X . -exec rm {} +`,
			"bash <<'EOF'\nls | xargs rm -rf\nEOF",
			"ssh host <<'EOF'\nls | xargs rm -rf\nEOF",
			"docker exec -i c sh <<'EOF'\nls | xargs rm -rf\nEOF",
			"cat <<'EOF' | ssh host\nls | xargs rm -rf\nEOF",
			"su - bob <<'EOF'\nls | xargs rm -rf\nEOF",
			"docker-compose exec -T c sh <<'EOF'\nls | xargs rm -rf\nEOF",
			"nerdctl exec -i c sh <<'EOF'\nls | xargs rm -rf\nEOF",
			"vagrant ssh <<'EOF'\nls | xargs rm -rf\nEOF",
			fmt.Sprintf(`find %s -name x -execdir rm {} +`, root),
		},
		"ask": {
			// Each of these asks when typed alone.
			`git branch | xargs -n1 git branch -D`,
			`ls | xargs git push`,
			`ls | xargs $EDITOR`,
			`ls | xargs -I{} sh -c 'git push origin {}'`,
			`ls | xargs -I{} xargs git push`,
			`ls | xargs -I{} sh -c 'ls | xargs git push'`,
			`ls | sudo xargs git push`,
			// An rm of what the search finds.
			`fd -x rm`,
			`fd foo -x rm {}`,
			`fd foo -X rm`,
			`fd foo --exec=rm`,
			`fdfind foo -x /bin/rm`,
			`find . -exec sh -c 'rm "$1"' _ {} \;`,
			`find . -exec sh -c 'rm {}' \;`,
			`find . -exec sh -c 'for f; do rm "$f"; done' _ {} +`,
			`find . -exec sh -c 'for f in "$@"; do rm -- "$f"; done' _ {} +`,
			`ls | xargs -I{} sh -c 'rm -f "{}"'`,
			`fd -x sh -c 'rm {}'`,
			// The input or the file found names the command.
			`cat cmds | xargs -I{} sh -c '{}'`,
			`cat cmds | xargs -I% sh -c 'cd /tmp && % x'`,
			`cat cmds | xargs -I{} {}`,
			`find . -name '*.sh' -exec {} \;`,
			`fd -x {}`,
			`fd -x sh -c './{/} a'`,
			// Whatever stands for the file.
			`ls | xargs -I% sh -c 'rm %'`,
			`ls | xargs -I % sh -c 'rm %'`,
			`ls | xargs -I FILE sh -c 'rm -f "FILE"'`,
			`ls | xargs -0I% sh -c 'rm %'`,
			`ls | xargs --replace=% sh -c 'rm %'`,
			`ls | xargs --replace sh -c 'rm {}'`,
			`ls | xargs -i sh -c 'rm {}'`,
			`ls | xargs -J% sh -c 'rm "$1"' _ %`,
			`fd -x sh -c 'rm {/}'`,
			`fd -x sh -c 'rm {//}/x'`,
			`fd -x sh -c 'rm {.}.o'`,
			`fd -x sh -c 'rm {/.}.o'`,
			`fd -x unlink`,
			`find . -exec unlink {} \;`,
			`find . -exec sh -c 'unlink "$1"' _ {} \;`,
			// A string the guard can't read.
			`ls | xargs -I{} sh -c "$CMD {}"`,
			`ls | xargs -I{} sh -c "$(cat x.sh)"`,
			`C=ls; read C; ls | xargs -I{} sh -c "$C {}"`,
			`find . -exec sh -c "$CMD" \;`,
			`fd -x bash -c "$CMD"`,
			`ls | xargs fish -c 'ls'`,
			// parallel quotes in its own way.
			`parallel git push origin ::: a b`,
			`ls | parallel rm -rf`,
			`parallel < cmds.txt`,
			`sudo parallel ls ::: a`,
		},
		"pass": {
			// From real sessions.
			`find . -exec sh -c 'echo "=== $1"; cat "$1"' _ {} \;`,
			`find . -type d -exec sh -c 'ls "$1"/*.py >/dev/null 2>&1 && [ ! -f "$1/x" ] && echo "no init: $1"' _ {} \;`,
			`ls | xargs -I{} sh -c 'git show HEAD:{} | wc -l'`,
			`ls | xargs -P 8 -I{} sh -c 'c=$(curl -s -o /dev/null "{}"); echo "$c"'`,
			`ls | xargs -0 -I{} sh -c 'test -f "{}" && echo "{}"'`,
			`fd -t f -x shasum {}`,
			`fd -t d x -x sh -c 'echo "== {}"; ls -la "{}"'`,
			`fd -e ts . src -E '*.test.*' -x wc -l`,
			`git ls-files '*.sh' | xargs bash -n`,
			`ls | xargs rm`,
			// It asks only in a repo, as a file written there does.
			`ls | xargs -I{} sh -c "jq . {} > {}.out"`,
			// A string is read through its variables.
			`B=main; ls | xargs -I{} sh -c "git show $B:{}"`,
			`ls | xargs -I{} sh -c "x=\$(basename {}); echo \$x"`,
			// Nothing here deletes a file the search found.
			`find . -exec sh -c 'rm -f /tmp/lock' \;`,
			`find . -exec sh -c 't=$(mktemp); cat {} > "$t"; rm "$t"' \;`,
			`parallel --version`,
			// What runs inside leaves the rest of the line alone.
			`S=$(mktemp -d); ls "$S" | xargs -I{} sh -c "read a < {}"; rm -rf "$S"`,
			`S=$(mktemp -d); find . -exec sh -c 'S=/; cd /' \; ; rm -rf "$S"`,
			`find . -name "-exec" -print`,
			"cat > \"$(kit scratch-dir)/x\" <<'EOF'\nls | xargs rm -rf\nEOF",
		},
	} {
		for _, cmd := range cmds {
			if got := k.hook("", t.TempDir(), cmd).verdict(); got != want {
				t.Errorf("got %s want %s: %s", got, want, cmd)
			}
		}
	}
}

// xargs adds the branch to push or delete only when it runs, so a call
// with none named isn't a push of the branch checked out. One that adds no
// word, xargs -I or find without {}, pushes that branch.
func TestRunPushOnMainLeavesTheMissingBranchAlone(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	repo := gitRepo(t, filepath.Join(k.home, "repo"), "main")
	for cmd, want := range map[string]string{
		`git branch -r --merged | xargs -n1 git push origin --delete`: "ask",
		`echo feature | xargs git push origin`:                        "ask",
		`echo feature | xargs -I{} git push origin {}`:                "ask",
		`fd -t d -x git push origin`:                                  "ask",
		`find . -name '*.md' -exec git push origin {} \;`:             "ask",
		`echo x | xargs git push origin main`:                         "block",
		`echo x | xargs -I{} git push`:                                "block",
		`echo x | xargs --replace git push origin`:                    "block",
		`echo x | xargs --r git push`:                                 "block",
		`echo x | xargs -0J % git push`:                               "block",
		`find . -maxdepth 0 -exec git push \;`:                        "block",
		`find . -name .git -execdir git push \;`:                      "block",
		`git push origin`:                                             "block",
	} {
		if got := k.hook("", repo, cmd).verdict(); got != want {
			t.Errorf("got %s want %s: %s", got, want, cmd)
		}
	}
}

// Each command is checked once however deep it sits. Checked again at every
// level, the time doubles with each: 14 took seconds, and a few more outran
// the hook's timeout, which fails open.
func TestNestedRunCommandsStayFast(t *testing.T) {
	realSpeed(t)
	k := newSandbox(t)
	for _, form := range []string{"ls | xargs echo $(%s)", "ls | xargs cat <(%s)"} {
		cmd := "ls"
		for range 14 {
			cmd = fmt.Sprintf(form, cmd)
		}
		start := cpuTime(t)
		if got := k.hook("", "", cmd).verdict(); got != "pass" {
			t.Errorf("got %s want pass: %s", got, form)
		}
		if took := cpuTime(t) - start; took > 2*time.Second {
			t.Errorf("14 levels of %s took %s", form, took)
		}
	}
}

// aThousand is format once for each number below a thousand.
func aThousand(format string) string {
	var out strings.Builder
	for i := range 1000 {
		fmt.Fprintf(&out, format, i)
	}
	return out.String()
}

// Reading a command's variables costs a bounded amount of work, however they
// build on each other and however many words name them, so a block behind it
// still lands before the hook's timeout.
func TestVariablesBuiltOnVariablesStayFast(t *testing.T) {
	realSpeed(t)
	k := newSandbox(t)
	words := strings.Repeat("w ", 256)
	grows := "a=x; b=" + strings.Repeat("$a", 200) + "; c=" + strings.Repeat("$b", 200) + "; d=" + strings.Repeat("$c", 200)
	for name, cmd := range map[string]string{
		"values that grow at each depth": grows + "; cat $d",
		"many such words":                grows + "; cat" + strings.Repeat(" $d", 10),
		"many such nested commands":      grows + "; find ." + strings.Repeat(` -exec cat $d \;`, 10),
		"many of two values, repeated":   aThousand(`V%[1]d=a; [ -n "$X" ] && V%[1]d=b; `) + "cp" + strings.Repeat(" "+aThousand("$V%[1]d"), 2),
		"a few, in many words":           `for a in x y; do for b in x y; do for c in ` + words + "; do cp" + strings.Repeat(" $a$b$c", 1000) + "; done; done; done",
		"many references in two loops":   "for a in " + words + "; do for b in " + words + `; do cat "` + strings.Repeat("$a$b", 100) + `"; done; done`,
	} {
		start := cpuTime(t)
		if got := k.hook("", t.TempDir(), cmd+"; rm -rf ~").verdict(); got != "block" {
			t.Errorf("%s: got %s want block", name, got)
		}
		if took := cpuTime(t) - start; took > 5*time.Second {
			t.Errorf("%s took %v", name, took)
		}
	}
}

// A find's pattern costs a bounded amount of work too, whatever wildcards it
// repeats.
func TestLongFindPatternsStayFast(t *testing.T) {
	realSpeed(t)
	k := newSandbox(t)
	for _, part := range []string{"*", "*?", "*a", "[a]"} {
		start := cpuTime(t)
		if got := k.hook("", t.TempDir(), "find . -path '"+strings.Repeat(part, 1000)+"' -exec tee {} +; rm -rf ~").verdict(); got != "block" {
			t.Errorf("%s: got %s want block", part, got)
		}
		if took := cpuTime(t) - start; took > 5*time.Second {
			t.Errorf("%s took %v", part, took)
		}
	}
}

// So does a command that sets a thousand variables: the guard counts each
// name's uses once, not once per variable.
func TestAThousandVariablesStayFast(t *testing.T) {
	realSpeed(t)
	k := newSandbox(t)
	for _, line := range []string{"V%[1]d=/tmp/%[1]d; echo \"$V%[1]d\"\n", "V%[1]d=/tmp/%[1]d; rm \"$V%[1]d/x\"\n", "V%[1]d=/tmp/%[1]d && cat \"$V%[1]d\" &&\n"} {
		start := cpuTime(t)
		if got := k.hook("", t.TempDir(), aThousand(line)+"rm -rf ~").verdict(); got != "block" {
			t.Errorf("%q: got %s want block", line, got)
		}
		if took := cpuTime(t) - start; took > 3*time.Second {
			t.Errorf("%q took %v", line, took)
		}
	}
}

// A long run of parentheses, quoted or not, is scanned once, not once for
// each one that opens.
func TestLongRunsOfParenthesesStayFast(t *testing.T) {
	realSpeed(t)
	k := newSandbox(t)
	for name, parens := range map[string]string{"open": strings.Repeat("(", 40<<10), "nested": strings.Repeat("(", 20<<10) + strings.Repeat(")", 20<<10)} {
		start := cpuTime(t)
		if got := k.hook("", t.TempDir(), `V=/tmp/a; echo "$V" '`+parens+`'; rm -rf ~`).verdict(); got != "block" {
			t.Errorf("%s: got %s want block", name, got)
		}
		if took := cpuTime(t) - start; took > 3*time.Second {
			t.Errorf("%s took %v", name, took)
		}
	}
}

func TestGuardBashAsksPast200KB(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	fits := "echo " + strings.Repeat("x", maxCommand-len("echo "))
	if got := k.hook("", "", fits).verdict(); got != "pass" {
		t.Errorf("at the limit: got %s want pass", got)
	}
	r := k.hook("", "", fits+"x")
	if r.verdict() != "ask" {
		t.Errorf("past the limit: got %s want ask", r.verdict())
	}
	r.Has(t, "over 200 KB")
}
