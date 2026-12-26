package bashguard

import (
	"path/filepath"
	"strconv"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// A runner that fetches a package the project doesn't install asks, and
// blocks when the registry has no such package. npx and bunx run a local
// install, so it passes.
func TestRunnersAskBeforeFetchingAPackage(t *testing.T) {
	t.Parallel()
	base := gitRepo(t, t.TempDir(), "main")
	for _, c := range []struct{ cmd, want, has string }{
		{`npx made-up-cli-zz9`, "block", "made-up-cli-zz9 isn't on its registry"},
		{`npx cowsay hi`, "ask", "fetches and runs cowsay"},
		{`npx --yes cowsay@1.6 hi`, "ask", "fetches and runs cowsay@1.6"},
		{`npx -p cowsay cowthink hi`, "ask", "fetches and runs cowsay"},
		{`npx --package=made-up-cli-zz9 x`, "block", "isn't on its registry"},
		{`npm exec cowsay`, "ask", "fetches and runs cowsay"},
		{`bunx cowsay`, "ask", "fetches and runs cowsay"},
		{`bun x made-up-cli-zz9`, "block", "isn't on its registry"},
		{`pnpm dlx cowsay`, "ask", "fetches and runs cowsay"},
		{`pnpm dlx vite`, "ask", "fetches and runs vite"},
		{`yarn dlx made-up-cli-zz9`, "block", "isn't on its registry"},
		{`uvx ruff check`, "ask", "fetches and runs ruff"},
		{`uvx --python 3.12 ruff`, "ask", "fetches and runs ruff"},
		{`uvx --from made-up-pkg x`, "block", "isn't on its registry"},
		{`uvx --with rich made-up-cli-zz9`, "block", "made-up-cli-zz9 isn't on its registry"},
		{`uvx -w made-up-cli-zz9 ruff`, "block", "made-up-cli-zz9 isn't on its registry"},
		{`uvx -wmade-up-cli-zz9 ruff`, "block", "made-up-cli-zz9 isn't on its registry"},
		{`uvx --with rich,made-up-cli-zz9 ruff`, "block", "isn't on its registry"},
		{`uvx --with 'cowsay>=1,<2' ruff`, "ask", "fetches and runs ruff, cowsay>=1,<2,"},
		{`uvx --with 'cowsay[a,b]' ruff`, "ask", "fetches and runs ruff, cowsay[a,b],"},
		{`uv run --with made-up-cli-zz9 python -c 1`, "block", "made-up-cli-zz9 isn't on its registry"},
		{`uv run --python 3.12 --with=cowsay main.py`, "ask", "fetches and runs cowsay"},
		{`uv run main.py --with made-up-cli-zz9`, "pass", ""},
		{`uv run --only-group dev --with made-up-cli-zz9 python`, "block", "isn't on its registry"},
		{`uv run --no-group dev --with made-up-cli-zz9 python`, "block", "isn't on its registry"},
		{`uv run --no-extra x --with made-up-cli-zz9 python`, "block", "isn't on its registry"},
		{`uv run --env-file conf --with made-up-cli-zz9 python`, "block", "isn't on its registry"},
		{`uv run --index https://x.example/simple --with made-up-cli-zz9 python`, "ask", "fetches and runs made-up-cli-zz9"},
		{`uv run --default-index https://x.example --with made-up-cli-zz9 python`, "ask", "fetches and runs made-up-cli-zz9"},
		{`uv run -i https://x.example --with made-up-cli-zz9 python`, "ask", "fetches and runs made-up-cli-zz9"},
		{`uv run -f ./wheels --with made-up-cli-zz9 python`, "ask", "fetches and runs made-up-cli-zz9"},
		{`uv run --index-strategy first-index --with made-up-cli-zz9 python`, "block", "isn't on its registry"},
		{`uv run --isolated --with made-up-cli-zz9 python`, "block", "isn't on its registry"},
		{`uv run --frozen -v --with made-up-cli-zz9 python`, "block", "isn't on its registry"},
		{`uv run --a-flag-uv-adds-later value --with made-up-cli-zz9 python`, "block", "isn't on its registry"},
		{`uv run --a-flag-uv-adds-later value --other value --with made-up-cli-zz9 python`, "block", "isn't on its registry"},
		{`uv --directory sub run --with made-up-cli-zz9 python`, "block", "isn't on its registry"},
		{`uv --cache-dir=c -q run --with made-up-cli-zz9 python`, "block", "isn't on its registry"},
		{`uv --color never run --with made-up-cli-zz9 python`, "block", "isn't on its registry"},
		{`uv --config-file f run --with made-up-cli-zz9 python`, "block", "isn't on its registry"},
		{`uv run -qw made-up-cli-zz9 python`, "block", "isn't on its registry"},
		{`uv run -qwmade-up-cli-zz9 python`, "block", "isn't on its registry"},
		{`uv run -w=made-up-cli-zz9 python`, "block", "isn't on its registry"},
		{`uv run --with cowsay --with made-up-cli-zz9 python`, "block", "isn't on its registry"},
		{`uv run --with made-up-cli-zz9==1.0 python`, "block", "isn't on its registry"},
		{`uv run --with cowsay,made-up-cli-zz9 python`, "block", "isn't on its registry"},
		{`uvx --index https://x.example/simple cowsay`, "ask", "fetches and runs cowsay,"},
		{`uvx --only-group dev made-up-cli-zz9`, "block", "isn't on its registry"},
		{`npx --registry https://x.example cowsay`, "ask", "fetches and runs cowsay,"},
		{`uv run --with ./local python`, "pass", ""},
		{`uv run -- python --with made-up-cli-zz9`, "pass", ""},
		{`uv run --only-group dev pytest`, "pass", ""},
		{`uv run -q main.py`, "pass", ""},
		{`uv run python -c 1 -w made-up-cli-zz9`, "pass", ""},
		{`uv sync`, "pass", ""},
		{`uv run pytest`, "pass", ""},
		{`uvx --with-requirements reqs.txt ruff`, "ask", "fetches and runs ruff"},
		{`uv tool run ruff`, "ask", "fetches and runs ruff"},
		{`pipx run cowsay`, "ask", "fetches and runs cowsay"},
		{`npx github:user/repo`, "ask", "fetches and runs github:user/repo"},
		{`npx @evil/vite`, "block", "@evil/vite isn't on its registry"},
		{`npx vite@99`, "ask", "fetches and runs vite@99"},
		{`npx -p cowsay -p made-up-cli-zz9 x`, "block", "made-up-cli-zz9 isn't on its registry"},
		{`npx -p vite -p cowsay x`, "ask", "fetches and runs cowsay"},
		{`npx vite -p made-up-cli-zz9`, "pass", ""},
		{`npm x cowsay`, "ask", "fetches and runs cowsay"},
		{`npm --yes exec cowsay`, "ask", "fetches and runs cowsay"},
		{`npx vite build`, "pass", ""},
		{`npx ./bin/tool.js`, "pass", ""},
		{`bunx vite`, "pass", ""},
		{`npm exec -- vite`, "pass", ""},
		{`npx --version`, "pass", ""},
		{`pnpm install`, "pass", ""},
		{`npm run build`, "pass", ""},
		{`uv tool list`, "pass", ""},
	} {
		t.Run(c.cmd, func(t *testing.T) {
			t.Parallel()
			k := newSandbox(t)
			dir := copyRepo(t, base)
			testutil.Write(t, filepath.Join(dir, "package.json"), `{"devDependencies":{"vite":"^7"}}`)
			testutil.Write(t, filepath.Join(dir, "node_modules", "vite", "package.json"), `{"name":"vite"}`)
			testutil.Write(t, filepath.Join(dir, "node_modules", ".bin", "vite"), "")
			stub := filepath.Join(t.TempDir(), "lookup")
			testutil.FakeTool(t, stub, filepath.Join(t.TempDir(), "calls"), `case "$1" in cowsay|vite|ruff) exit 0;; esac; echo 'npm error code E404'; echo 'curl: (22) The requested URL returned error: 404'; exit 1`)
			cmd := "[" + strconv.Quote(stub) + ", \"{pkg}\"]"
			testutil.Write(t, filepath.Join(k.claude, "claude-kit.local.yml"), "package_lookups:\n  ecosystems:\n    npm:\n      cmd: "+cmd+"\n    pypi:\n      cmd: "+cmd+"\n      private_cmd: [\"true\"]\n")
			r := k.hook("", dir, c.cmd)
			if got := r.verdict(); got != c.want {
				t.Errorf("got %s want %s:\n%s", got, c.want, r.Output)
			}
			if c.has != "" {
				r.Has(t, c.has)
			}
		})
	}
}
