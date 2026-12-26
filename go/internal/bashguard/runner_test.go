package bashguard

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/cache"
	"github.com/ku5ic/claude-kit/go/internal/git"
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
		{`pnpx cowsay`, "ask", "fetches and runs cowsay,"},
		{`pnx cowsay`, "ask", "fetches and runs cowsay,"},
		{`pn dlx cowsay`, "ask", "fetches and runs cowsay,"},
		{`pnpx made-up-cli-zz9`, "block", "made-up-cli-zz9 isn't on its registry"},
		{`pnpx --package=cowsay cowthink`, "ask", "fetches and runs cowsay,"},
		{`npm init cowsay`, "ask", "fetches and runs create-cowsay,"},
		{`npm create cowsay@latest my-app -- --template x`, "ask", "fetches and runs create-cowsay@latest,"},
		{`npm innit cowsay`, "ask", "fetches and runs create-cowsay,"},
		{`npm init -y cowsay`, "ask", "fetches and runs create-cowsay,"},
		{`npm init --init-license MIT cowsay`, "ask", "fetches and runs create-cowsay,"},
		{`npm --yes create cowsay`, "ask", "fetches and runs create-cowsay,"},
		{`npm create -- cowsay`, "ask", "fetches and runs create-cowsay,"},
		{`npm init @me`, "ask", "fetches and runs @me/create,"},
		{`npm init @me@2`, "ask", "fetches and runs @me/create@2,"},
		{`npm init @me/app@2`, "ask", "fetches and runs @me/create-app@2,"},
		{`npm init made-up-cli-zz9`, "block", "create-made-up-cli-zz9 isn't on its registry"},
		{`npm init create-cowsay`, "block", "create-create-cowsay isn't on its registry"},
		{`npm init user/repo`, "ask", "fetches and runs user/repo,"},
		{`npm init github:user/repo`, "ask", "fetches and runs github:user/repo,"},
		{`npm init $NAME`, "ask", "fetches and runs"},
		{`pnpm create cowsay my-app`, "ask", "fetches and runs create-cowsay,"},
		{`pnpm create create-cowsay`, "ask", "fetches and runs create-cowsay,"},
		{`pnpm create @me/create-app`, "ask", "fetches and runs @me/create-app,"},
		{`pnpm --dir sub create cowsay`, "ask", "fetches and runs create-cowsay,"},
		{`pnpm -w dlx cowsay`, "ask", "fetches and runs cowsay,"},
		{`pnpm create -w cowsay`, "ask", "fetches and runs create-cowsay,"},
		{`npm -w packages/a create cowsay`, "ask", "fetches and runs create-cowsay,"},
		{`pn create cowsay`, "ask", "fetches and runs create-cowsay,"},
		{`yarn create cowsay`, "ask", "fetches and runs create-cowsay,"},
		{`yarn create create-cowsay`, "ask", "fetches and runs create-cowsay,"},
		{`yarn create -p cowsay other`, "ask", "fetches and runs cowsay,"},
		{`yarn create made-up-cli-zz9`, "block", "create-made-up-cli-zz9 isn't on its registry"},
		{`bun create cowsay`, "ask", "fetches and runs create-cowsay,"},
		{`bun c cowsay`, "ask", "fetches and runs create-cowsay,"},
		{`bun create user/repo dest`, "ask", "fetches and runs user/repo,"},
		{`bash -c 'npm create cowsay'`, "ask", "fetches and runs create-cowsay,"},
		{`cd /tmp && sudo npm create cowsay`, "ask", "fetches and runs create-cowsay,"},
		{`echo cowsay | xargs -I{} npm create {}`, "ask", "fetches and runs"},
		{`npm create installed`, "pass", ""},
		{`bun create installed`, "pass", ""},
		{`pnpm create installed`, "block", "create-installed isn't on its registry"},
		{`npm init`, "pass", ""},
		{`npm init -y`, "pass", ""},
		{`npm init --yes --scope=@me`, "pass", ""},
		{`npm init --scope @me -y`, "pass", ""},
		{`npm init -y --init-author-name Me --init-type module`, "pass", ""},
		{`npm init -w packages/a -y`, "pass", ""},
		{`npm --version create`, "pass", ""},
		{`pnpm init`, "pass", ""},
		{`pnpm create --help`, "pass", ""},
		{`yarn init -y`, "pass", ""},
		{`bun init my-app`, "pass", ""},
		{`bun create ./page.tsx`, "pass", ""},
		{`npm run create cowsay`, "pass", ""},
	} {
		t.Run(c.cmd, func(t *testing.T) {
			t.Parallel()
			k := newSandbox(t)
			dir := copyRepo(t, base)
			// The developer's own ignore file may name node_modules.
			testutil.Write(t, filepath.Join(dir, ".gitignore"), "!node_modules\n")
			testutil.Write(t, filepath.Join(dir, "node_modules", "create-installed", "package.json"), `{"name":"create-installed"}`)
			testutil.Write(t, filepath.Join(dir, "package.json"), `{"devDependencies":{"vite":"^7"}}`)
			testutil.Write(t, filepath.Join(dir, "node_modules", "vite", "package.json"), `{"name":"vite"}`)
			testutil.Write(t, filepath.Join(dir, "node_modules", ".bin", "vite"), "")
			stub := filepath.Join(t.TempDir(), "lookup")
			testutil.FakeTool(t, stub, filepath.Join(t.TempDir(), "calls"), `case "$1" in cowsay|vite|ruff|create-cowsay|@me/create|@me/create-app) exit 0;; esac; echo 'npm error code E404'; echo 'curl: (22) The requested URL returned error: 404'; exit 1`)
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

// An add from a registry no lookup covers asks. One that names no package
// passes: a help page, or an install of what the project already lists.
func TestAddsFromUncheckedRegistriesAsk(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ cmd, want string }{
		{`dotnet add package Foo`, "ask"},
		{`dotnet add src/App.csproj package Foo`, "ask"},
		{`dotnet add package.csproj package Foo --version 1.0.0`, "ask"},
		{`dotnet add "$PROJ" package Foo`, "ask"},
		{`dotnet add package $NAME`, "ask"},
		{`dotnet add package --version 1.0.0 Foo`, "ask"},
		{`dotnet add package -- Foo`, "ask"},
		{`dotnet package add Foo --project src/App.csproj`, "ask"},
		{`dotnet -d package add Foo`, "ask"},
		{`/usr/local/share/dotnet/dotnet add package Foo`, "ask"},
		{`dotnet.exe add package Foo`, "ask"},
		{`cd src && DOTNET_NOLOGO=1 dotnet add package Foo`, "ask"},
		{`sudo dotnet add package Foo`, "ask"},
		{`echo Foo | xargs dotnet add package`, "ask"},
		{`echo Foo | xargs -I{} dotnet add package {}`, "ask"},
		{`find . -name '*.csproj' -exec dotnet add {} package Foo \;`, "ask"},
		{`bash -c 'dotnet add package Foo'`, "ask"},
		{`f() { dotnet add package "$1"; }; f Foo`, "ask"},
		{`echo numpy | xargs conda install -y`, "ask"},
		{`dart pub add http`, "ask"},
		{`dart pub -C app add dev:test`, "ask"},
		{`flutter pub add http`, "ask"},
		{`flutter --verbose pub add http`, "ask"},
		{`flutter packages add http`, "ask"},
		{`deno add npm:express`, "ask"},
		{`deno -q add jsr:@std/path`, "ask"},
		{`deno install express`, "ask"},
		{`deno i express`, "ask"},
		{`deno install -g -A jsr:@std/http/file-server`, "ask"},
		{`deno install -e npm:express`, "ask"},
		{`deno install --entrypoint https://x.example/mod.ts`, "ask"},
		{`nuget install Foo -OutputDirectory packages`, "ask"},
		{`nuget.exe Install Foo`, "ask"},
		{`nuget install Foo.packages.config`, "ask"},
		{`conda install numpy`, "ask"},
		{`conda install -n env -c conda-forge -y numpy`, "ask"},
		{`conda install -C numpy`, "ask"},
		{`conda install --file reqs.txt numpy`, "ask"},
		{`conda install --file https://x.example/reqs.txt`, "ask"},
		{`conda install --file=https://x.example/reqs.txt`, "ask"},
		{`pixi add numpy`, "ask"},
		{`pixi a numpy`, "ask"},
		{`pixi add --pypi boto3 --feature aws`, "ask"},
		{`luarocks install busted`, "ask"},
		{`luarocks --local install busted`, "ask"},
		{`luarocks --tree lua_modules --lua-version 5.1 install busted`, "ask"},
		{`luarocks --tree install install busted`, "ask"},
		{`swift package add-dependency https://github.com/apple/swift-nio --from 2.0.0`, "ask"},
		{`swift package --package-path ../lib add-dependency https://github.com/apple/swift-nio`, "ask"},
		{`luarocks build lpeg`, "ask"},
		{`luarocks build --tree lua_modules lpeg 1.0`, "ask"},
		{`luarocks install https://x.example/mylib-1.0-1.rockspec`, "ask"},
		{`conda create -y -n env python=3.12 evilpkg`, "ask"},
		{`conda create --clone base evilpkg`, "ask"},
		{`flutter packages pub add http`, "ask"},
		{`flutter pub pub add http`, "ask"},
		{`dotnet tool install Foo`, "ask"},
		{`dotnet tool install -g Foo --version 1.0.0`, "ask"},
		{`dotnet new install Foo`, "ask"},
		{`dotnet new install --add-source ./feed Foo`, "ask"},
		{`dotnet new --install Foo`, "ask"},
		{`dotnet new -i Foo`, "ask"},
		{`pixi global install ripgrep`, "ask"},
		{`pixi g i ripgrep`, "ask"},
		{`pixi global add --environment tools ripgrep`, "ask"},
		{`dart pub global activate melos`, "ask"},
		{`dart pub global activate --source git https://x.example/melos`, "ask"},
		{`flutter pub global activate melos`, "ask"},
		{`flutter packages pub global activate melos`, "ask"},
		{`dart install melos`, "ask"},
		{`curl -s https://x.example/reqs.txt | conda install -y --file /dev/stdin`, "ask"},
		{`conda install --file /dev/fd/0 < <(curl -s https://x.example/reqs.txt)`, "ask"},
		{`conda install -fhttps://x.example/reqs.txt`, "ask"},
		{`conda install -yf https://x.example/reqs.txt`, "ask"},
		{`conda install -yfhttps://x.example/reqs.txt`, "ask"},
		{`conda install --fil=https://x.example/reqs.txt`, "ask"},
		{`conda install --fil https://x.example/reqs.txt`, "ask"},
		{`conda install --shortcuts numpy`, "ask"},
		{`nuget install -configfile NuGet.config Foo`, "ask"},
		{`nuget install -NoCache Foo`, "ask"},
		{`deno install -R=./src express`, "ask"},
		{`deno install -g /dev/stdin`, "ask"},
		{`echo Foo | xargs -n1 nuget install -o packages`, "ask"},
		{`find . -name '*.config' -exec nuget install {} \;`, "ask"},
		{`find . ! -name packages.config -exec nuget install {} \;`, "ask"},
		{`find . -name Foo -o -name packages.config -exec nuget install {} \;`, "ask"},
		{`find . -name packages.config -exec nuget install {}.Foo \;`, "ask"},
		{`find . -name packages.config -exec true {} \; -o -name Foo -exec nuget install {} \;`, "ask"},
		{`find . -name packages.config -printf 'Foo\n' | xargs nuget install`, "ask"},
		{`find . -name packages.config | sed s/x/y/ | xargs nuget install`, "ask"},
		{`{ echo Foo; find . -name packages.config; } | xargs nuget install`, "ask"},
		{`find . -name packages.config | xargs -a names nuget install`, "ask"},
		{`find . -name packages.config | xargs nuget install < names`, "ask"},
		{`fd packages.config -x nuget install {}`, "ask"},
		{`fd Foo -g packages.config -x nuget install {}`, "ask"},
		{`for f in $(cat names); do nuget install "$f"; done`, "ask"},
		{`for f in $(find . -name packages.config) Foo; do nuget install "$f"; done`, "ask"},
		{`for f in $(find . -name packages.config; echo Foo); do nuget install "$f"; done`, "ask"},
		{`find . -name reqs.txt | xargs conda install -y --file`, "ask"},
		{`echo https://x.example/reqs.txt | xargs -n1 conda install -y --file`, "ask"},
		{`echo env numpy | xargs conda install -n`, "ask"},

		{`dotnet build`, "pass"},
		{`dotnet add package --help`, "pass"},
		{`dotnet add package`, "pass"},
		{`dotnet add reference ../package.csproj`, "pass"},
		{`dotnet add src/App.csproj reference ../Lib/Lib.csproj`, "pass"},
		{`dotnet add reference package`, "pass"},
		{`dotnet package list --outdated`, "pass"},
		{`dotnet package search add Foo`, "pass"},
		{`dotnet remove package Foo`, "pass"},
		{`dotnet run -- add package Foo`, "pass"},
		{`dotnet run --project tool add package Foo`, "pass"},
		{`dotnet restore`, "pass"},
		{`echo 'dotnet add package Foo'`, "pass"},
		{`rg 'dotnet add package' docs`, "pass"},
		{`dart pub get`, "pass"},
		{`dart run add http`, "pass"},
		{`dart pub add`, "pass"},
		{`flutter pub get`, "pass"},
		{`flutter run`, "pass"},
		{`deno install`, "pass"},
		{`deno install --frozen`, "pass"},
		{`deno install --os linux --arch arm64`, "pass"},
		{`deno install --entrypoint main.ts`, "pass"},
		{`deno install -c deno.json -e main.ts`, "pass"},
		{`deno task add x`, "pass"},
		{`deno run -A main.ts install x`, "pass"},
		{`nuget install`, "pass"},
		{`nuget install packages.config`, "pass"},
		{`nuget install src/App/packages.config -OutputDirectory packages`, "pass"},
		{`nuget install -o packages Packages.App.config -Source https://api.nuget.org/v3/index.json`, "pass"},
		{`nuget restore App.sln`, "pass"},
		{`conda install --file requirements.txt`, "pass"},
		{`conda install -y -n env -c conda-forge --file requirements.txt`, "pass"},
		{`conda install --file=requirements.txt`, "pass"},
		{`conda install --revision 2`, "pass"},
		{`find . -name reqs.txt -exec conda install -y --file {} \;`, "pass"},
		{`echo env | xargs -I{} conda install -n {} --file reqs.txt`, "pass"},
		{`fd deno.json -x bash -c 'cd {//} && deno install'`, "pass"},
		{`conda activate env`, "pass"},
		{`conda run -n env install x`, "pass"},
		{`conda env list`, "pass"},
		{`pixi add --help`, "pass"},
		{`pixi install`, "pass"},
		{`pixi run add x`, "pass"},
		{`luarocks list`, "pass"},
		{`luarocks --local list`, "pass"},
		{`luarocks make`, "pass"},
		{`swift package resolve`, "pass"},
		{`swift package --package-path ../lib resolve`, "pass"},
		{`swift build`, "pass"},
		{`luarocks build`, "pass"},
		{`luarocks build --tree lua_modules`, "pass"},
		{`luarocks install ./mylib-1.0-1.rockspec`, "pass"},
		{`luarocks install mylib-dev-1.rockspec --local`, "pass"},
		{`luarocks build --tree lua_modules mylib-dev-1.rockspec`, "pass"},
		{`conda create -n env`, "pass"},
		{`conda create -n env --file reqs.txt`, "pass"},
		{`conda create --name env2 --clone env1`, "pass"},
		{`conda create -n env --platform linux-64 --subdir linux-64`, "pass"},
		{`conda install -yf reqs.txt`, "pass"},
		{`flutter packages pub get`, "pass"},
		{`flutter pub global run melos`, "pass"},
		{`dotnet tool restore`, "pass"},
		{`dotnet tool list -g`, "pass"},
		{`dotnet new console -o app`, "pass"},
		{`dotnet new install ./templates`, "pass"},
		{`dotnet new install .`, "pass"},
		{`dotnet new uninstall Foo`, "pass"},
		{`pixi global list`, "pass"},
		{`pixi global sync`, "pass"},
		{`dart pub global activate --source path .`, "pass"},
		{`dart pub global run melos`, "pass"},
		{`nuget install packages.config -configfile NuGet.config`, "pass"},
		{`nuget install packages.config -SolutionDir .`, "pass"},
		{`nuget install packages.config -out packages`, "pass"},
		{`deno install -g -A -f ./cli.ts`, "pass"},
		{`deno install -g -n cli ../tools/cli.ts`, "pass"},
		{`find . -name packages.config -exec nuget install {} -OutputDirectory packages \;`, "pass"},
		{`find . -type f -name packages.config -not -path '*/bin/*' -exec nuget install {} \; | tee log`, "pass"},
		{`find . -name packages.config | xargs -n1 nuget install -o packages`, "pass"},
		{`find . -name packages.config -print0 | xargs -0 -I% nuget install % -o packages`, "pass"},
		{`fd -g packages.config -x nuget install {}`, "pass"},
		{`fd -g packages.config | xargs -n1 nuget install`, "pass"},
		{`for f in $(find . -name packages.config); do nuget install "$f" -OutputDirectory packages; done`, "pass"},
		{`find . -name reqs.txt | xargs -n1 conda install -y --file`, "pass"},
		{`find . -name reqs.txt | xargs -P 2 -n 1 conda install -y --file`, "pass"},
	} {
		t.Run(c.cmd, func(t *testing.T) {
			t.Parallel()
			r := newSandbox(t).hook("", "", c.cmd)
			if got := r.verdict(); got != c.want {
				t.Errorf("got %s want %s:\n%s", got, c.want, r.Output)
			}
			if c.want == "ask" {
				r.Has(t, "adds a dependency")
			}
		})
	}
}

// An add the project's lockfile facts also ask about gets one prompt.
func TestAnAddTwoChecksAskAboutGetsOnePrompt(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	dir := gitRepo(t, testutil.Physical(t, t.TempDir()), "main")
	testutil.Touch(t, filepath.Join(dir, "pixi.lock"))
	testutil.Write(t, filepath.Join(k.claude, "cache", cache.Enforce, cache.RootKey(git.Toplevel(dir))+".json"), `{"managers":[{"dir":".","cites":"pixi.lock","manager":"pixi","add_verbs":["pixi add"]}]}`)
	r := k.hook("", dir, "pixi add numpy")
	if n := strings.Count(r.Output, "adds a dependency"); n != 1 {
		t.Errorf("got %d prompts, want 1:\n%s", n, r.Output)
	}
}
