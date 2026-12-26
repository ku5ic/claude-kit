package classify

import (
	"strings"
	"testing"
)

func TestCalls(t *testing.T) {
	t.Parallel()
	for body, want := range map[string]string{
		"out=\"$(go tool deadcode -test ./...)\"\n[ -z \"$out\" ] || { echo \"$out\"; exit 1; }": "go tool deadcode -test ./...",
		"jq -re .version plugin.json | grep -Eq '^[0-9]+$'":                                      "jq -re .version plugin.json | grep -Eq ^[0-9]+$",
		"find scripts -name '*.sh' -exec shellcheck -S warning {} +":                             "find scripts -name *.sh -exec shellcheck -S warning {} + | shellcheck -S warning",
		"env FOO=1 eslint . && (cd web && npm test)":                                             "eslint . | npm test",
		"git ls-files | xargs --replace shellcheck {}":                                           "git ls-files | xargs --replace shellcheck {} | shellcheck {}",
		"git ls-files | xargs -0n 1 shellcheck":                                                  "git ls-files | xargs -0n 1 shellcheck | shellcheck",
		"find . -exec shellcheck {} + -exec shfmt {} +":                                          "find . -exec shellcheck {} + -exec shfmt {} + | shellcheck",
		"fd -e sh -x shellcheck":                                                                 "fd -e sh -x shellcheck",
		"$RUNNER test":                                                                           "$",
	} {
		if calls, ok := Calls(body); !ok || flat(calls) != want {
			t.Errorf("%q: got %q (ok %v), want %q", body, flat(calls), ok, want)
		}
	}
	if _, ok := Calls("if then"); ok {
		t.Error("a body that doesn't parse is not ok")
	}
}

// Words reads past a variable argument; Calls stops at it.
func TestWordsKeepAVariableArgument(t *testing.T) {
	t.Parallel()
	body := `git -C "$REPO" worktree add /tmp/r && $RUNNER test`
	if calls, _ := Calls(body); flat(calls) != "git -C | $" {
		t.Errorf("Calls: got %q", flat(calls))
	}
	if calls, _ := Words(body); flat(calls) != "git -C $ worktree add /tmp/r | $" {
		t.Errorf("Words: got %q", flat(calls))
	}
}

// flat is calls as one line: each call's words, calls joined by " | ".
func flat(calls [][]string) string {
	var out []string
	for _, c := range calls {
		out = append(out, strings.Join(c, " "))
	}
	return strings.Join(out, " | ")
}

func TestStatements(t *testing.T) {
	t.Parallel()
	got, ok := Statements("cd web && poetry run pytest -q\nnpx eslint . | tee out || true\nexport A=1 && make lint")
	want := []string{"cd web", "poetry run pytest -q", "npx eslint . | tee out || true", "export A=1", "make lint"}
	if !ok || strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got %q, want %q", got, want)
	}
}

// Single judges model output, so code handed to an interpreter in any
// spelling isn't one plain command.
func TestSingleRefusesInlineCode(t *testing.T) {
	t.Parallel()
	for body, want := range map[string]bool{
		"bash scripts/lint.sh -check {files}":       true,
		"node scripts/lint.js -express {files}":     true,
		"bash -o pipefail scripts/a.sh -check":      true,
		"bash -x scripts/a.sh -check":               true,
		"bash -- scripts/a.sh -c x":                 true,
		"sh lint -check":                            true,
		"node --require ./setup.js scripts/a.js -p": true,
		"python -W ignore scripts/a.py -c cfg":      true,
		"python3 -Wignore scripts/a.py -c cfg":      true,
		"perl -I lib scripts/a.pl -e":               true,
		"bun scripts/lint.ts -express":              true,
		"bash -o pipefail -c x":                     false,
		"bash -oo pipefail errexit -c x":            false,
		"bash -o pipefail -o errexit -c x":          false,
		"bash +o history -c x":                      false,
		"bash +c x":                                 false,
		"bash --rcfile ./my.rc -c x":                false,
		"bash {-o,pipefail} -c x":                   false,
		"python -W ignore -c x":                     false,
		"python -W -- -c x":                         false,
		"python -m pytest tests/ -c x":              false,
		"node -r ./setup.js -e x":                   false,
		"node --conditions ./dev.js -e x":           false,
		"tsx -C ./dev.js -e x":                      false,
		"ts-node -I ./dist.js -e x":                 false,
		"ruby -X ./dir -e x":                        false,
		"ksh -R ./xref.txt -c x":                    false,
		"deno repl --eval x":                        false,
		"bun run -e x":                              false,
		"bun -d a.b=1 -e x":                         false,
		"bash scripts/a.sh node -e x":               false,
		"node inspect -e x":                         false,
		`bash \-o pipefail -c x`:                    false,
		"bash {-x,-o} pipefail -c x":                false,
		"bash -c x":                                 false,
		"bash -ec x":                                false,
		"bash -euo pipefail -c x":                   false,
		"bash -oc pipefail x":                       false,
		"/bin/sh -xc x":                             false,
		"pnpm exec node -pe x":                      false,
		"node --eval=x":                             false,
		"python3 -Ic x":                             false,
		"python3.12 -cx":                            false,
		"perl -ne x":                                false,
		"perl -pi -E x":                             false,
		"ruby -ne x":                                false,
		"php -r x":                                  false,
		"fish --command=x":                          false,
		"fish -D 5 -c x":                            false,
		"bash -euo pipefail scripts/a.sh":           true,
		"python3 -Werror -m pytest":                 true,
		"python3 -m pytest -xce":                    true,
		"python3 -mpytest -xce":                     true,
		"node -rts-node/register a.ts":              true,
		"node --test":                               true,
		"ruby -Ilib -rtest a.rb":                    true,
		"pytest -ec":                                true,
		"php -l a.php":                              true,
		"eslint . --ext .cjs --max-warnings":        true,
	} {
		if got := Single(body); got != want {
			t.Errorf("Single(%q) = %v, want %v", body, got, want)
		}
	}
}
