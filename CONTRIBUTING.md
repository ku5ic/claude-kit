# Contributing

Bugs and ideas go in a GitHub issue. A guard bypass is a security report, so follow [SECURITY.md](SECURITY.md) instead.

## Before you change anything

- **Find the owner.** `CLAUDE.md` maps every rule topic to the one file that owns it. Change a topic in its owner, or nowhere; every other file links to it.
- **Check the decisions.** `docs/adr/` records why things are the way they are. A change that contradicts an accepted ADR comes with a new ADR that amends or supersedes it, as `CLAUDE.md` describes, which also says when a change needs an ADR at all.
- **Adding a language or framework?** [docs/adding-a-stack.md](docs/adding-a-stack.md) says what each needs and which skill does it.

## Set up

You need Go (the `go` directive in `go/go.mod`), `git`, and bash, on macOS or Linux.

```sh
go/build.sh          # once, and again after a version bump
export KIT_DEV=1     # bin/kit now builds from go/ and rebuilds when it changes
bin/kit help
```

`go/build.sh` builds the release binaries for the `plugin.json` version; the launcher tests need this platform's one. With `KIT_DEV=1`, `bin/kit` runs `bin/kit-dev-<os>-<arch>` instead, and the release binaries stay as `go/build.sh` left them. A dev build that fails or can't start leaves the last good one running, and each call says so until a file under `go/` changes. In this repo, call `bin/kit`, never a `kit` on PATH, which is the installed release.

## Test

- **Everything CI runs:** `KIT_DEV=1 bin/kit run-checks --all`, or without `--all` for what changed since `main`. It reads the steps from `.github/workflows/ci.yml`, which are golangci-lint, `go vet`, deadcode, `go test -race`, the guard's timing tests without `-race`, the chat bundle check, the plugin version check, shellcheck, Prettier on `mods/`, `claude plugin validate`, and `claude plugin test`.
- **Go tests:** `go test ./...` in `go/`. End-to-end tests live in `go/e2e`, and `go/e2e/kit_repo_test.go` checks that the kit's own files agree.

## Mods

Where mods live and how they load: [`mods/index.ts`](mods/index.ts). A mod imports only the plugin's own files and runs with no Node; `mods/package.json` holds only dev tools. Write one with the `plugin-authoring` skill, which also writes the API's types into the session.

- **Try it:** `claude --plugin-dir .` loads this checkout, and an edit to `mods/` reloads when the turn ends.
- **Check it:** `claude plugin validate .` type-checks `mods/`, and the tests run on a staged copy, as the `claude plugin test` step in `.github/workflows/ci.yml` does. `pnpm install` in `mods/` brings in the Prettier that `pnpm run format:check` runs against `mods/.prettierrc.json`, in CI too, and `mods/tsconfig.json` brings the `*.test.ts` files into your editor's TypeScript project.

## Brand assets

The SVGs in `docs/assets/` are the sources: the mark, and the lockup for light and dark backgrounds. Every PNG is rendered from them with `rsvg-convert` and ImageMagick, so after an SVG changes:

```sh
rsvg-convert -w 512 -h 512 docs/assets/claude-kit-mark.svg -o .claude-plugin/icon.png
rsvg-convert -w 1100 docs/assets/claude-kit-lockup-light-bg.svg | magick -size 1280x640 xc:'#ECE6DA' - -gravity center -composite social-preview.png
```

The second is GitHub's social preview, uploaded by hand in the repository's Settings, not committed. Keep the background off the mark's tile colour, `#1F3A3D`, or the tile disappears into it.

## The chat bundle

The `release` workflow builds the claude.ai chat zip. `kit bundle chat --check` validates what would go in it, and CI runs it too, so a bundled skill can't gain a Claude Code dependency unnoticed. Mark up what differs in chat with the comment markers `go/internal/chatbundle` reads, since Claude Code reads that text too. A bundled `write-*` skill with no chat note of its own gets the shared one.

## Pull requests and releases

- Work on a feature branch off `main`. PRs into `main` are squash-merged.
- A release too large for one review is a stack instead. Cut `release/<version>` from `main`, and open one PR per layer, the first into that branch and each next one into the layer below it. Once every layer is approved, merge them together with `gh stack merge --squash`, because a layer squashed alone forces a rebase of every layer above it. One PR then takes the release branch to `main`, so installs get the release whole.
- A PR into `main` that changes `go/`, `hooks/hooks.json`, or `mods/`, tests aside, bumps `.claude-plugin/plugin.json` `version`, and CI fails it otherwise. A fresh install pairs `main`'s hooks with the released binary for the current version, so a change without a bump would run new hooks on an old binary.
- Merging a version bump releases `v<version>`. The `release` workflow publishes it with the binaries and the chat zip, and installs take hooks, binaries, and rules only from a version bump.
- A release that breaks the hooks or the binary gets its squash commit reverted, never fixed forward. The revert puts `version` back on the previous release, whose tag already exists, so installs return to that binary with no new release. The fix ships later in its own version bump.
- A failed `release` run leaves `main` on a version with no tag and no binaries. Until a run publishes them, a freshly updated install runs with every guard off, and its SessionStart message says so. Once CI on that commit passes, rerun the failed `release` workflow in the Actions tab. If CI stays red, revert the squash commit as above.
