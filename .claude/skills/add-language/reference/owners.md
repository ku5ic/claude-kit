# Where a language lives in the kit

Each row is one fact about the language, the one place it's kept, and the test that pins it. Read two existing entries in the owner before adding one, and match their shape.

`go/e2e/kit_repo_test.go`, "every language code-graph scans is read by slop and skill_file_map", fails while an extension row 3 adds has no comment syntax (row 4) or doesn't load engineering-fundamentals (row 5). It never checks test-file names, so row 5's `test-patterns` globs are on you.

| # | Fact | Owner | Test | Probe |
| --- | --- | --- | --- | --- |
| 1 | Manifests, toolchain binaries, declared dependencies, workspace members | `Languages` in `go/internal/sources/deps.go`, a `Language` entry | `go/internal/sources/deps_test.go` | `kit detect-stack` in a fixture repo |
| 2 | Import statements, as ast-grep matches them | `importRules` in `go/internal/codegraph/imports.go` | `TestImportsGolden`: a file in `testdata/repo`, its rows in `testdata/imports.golden` | `kit code-graph imports <fixture>` |
| 3 | Which extensions are scanned, and which import each other | `scanned` and `families` in `go/internal/codegraph/importers.go`; `ecosystems` in `specs.go` when the language has its own module paths; `manifests.go` when a manifest names modules | `go/internal/blast/blast_test.go` `TestRunOtherLanguagesThroughCodeGraph`, one case for the language | `kit blast-radius <file>` in a fixture repo |
| 4 | Comment and string syntax | the `syntax` values and the extension map in `go/internal/slop/segments.go` | `TestComments` in `go/internal/slop/segments_test.go` | `kit slop <file>` on a comment holding an AI tell |
| 5 | Source and test file names | `kit.d/skills.yml` `skill_file_map`: the `engineering-fundamentals` and `test-patterns` globs | the e2e test above | the session-start skill list in a fixture repo |
| 6 | Skipped or focused tests, silenced linters, assertions | `kit.d/guards.yml` `weakened_checks`: `test_files`, `skips`, `suppressions`, `assertions` | `go/internal/weaken` tests, one case per pattern | an Edit payload adding a skip, piped to `kit hook guard-dispatch` |
| 7 | Lockfiles | `kit.yml` `lockfile_globs` | `go test ./...` | the review sheet after editing one |
| 8 | Whether a package exists | `kit.d/guards.yml` `package_lookups` | `go/internal/pkgcheck/pkgcheck_test.go`, and a case in `go/internal/bashguard/guard_test.go` | a `<manager> add <made-up name>` payload, piped to `kit hook bash-dispatch` in a fixture repo |
| 9 | Whether a new import's package exists | its extensions in `ecosystems` in `go/internal/codegraph/specs.go`, and the check "The import check" picks, in `go/internal/pkgcheck/<language>.go` | `go/internal/pkgcheck/pkgcheck_test.go` or `unknown_test.go` | a Write payload importing a made-up name, piped to `kit hook guard-dispatch` in a fixture repo; then the check over every file of a real project, with no false block |
| 10 | Its pattern skill | `skills/<language>-patterns/`, by `skills/meta-skill/SKILL.md` | `go/e2e/kit_repo_test.go` | the skill loads before an edit of a source file |
| 11 | Its docs rows | `docs/skills.md`; `docs/dependencies.md` when it needs a tool; the languages the README, `docs/guards.md`, and `SECURITY.md` name for row 9 | `go/e2e/kit_repo_test.go` |  |

Checks, fixers, and formatters are never added here: each project's own configs supply them, read by `go/internal/sources`, with gap-fill for what they leave open. A task runner the kit can't read yet gets a reader in `TaskProviders`.

## The import check

Row 9 has two shapes, picked by whether an import's name says which package it comes from:

- It does, as in Go, Rust, and Dart: a case in `Undeclared` (`imports.go`). An import no manifest declares blocks, with no registry call.
- It doesn't, as in Python (`git` is GitPython) and Ruby: a case in `Unknown` (`unknown.go`). An import blocks only when nothing installed or local provides it and the registry has no such package. It needs row 8, and it says nothing unless every declared package is installed.

Neither fits when an import names a namespace that no installed file or registry entry can be matched to. Skip the row and name it in the plan.

## What to ask

Ask the researcher, for the language, with a primary source for each:

- Its file extensions, and which tree-sitter grammar ast-grep uses for each (ast-grep's supported-languages page). None: rows 2 and 3 can't be done, so say so.
- Its manifest files, how each declares dependencies, and how a root manifest lists workspace members.
- Its toolchain binaries.
- Every import form, and how an import's name maps to a path on disk (module paths, package directories, source roots).
- Whether an import's name is its package's name, and if not, where an installed package lists the names it provides.
- The modules an import may name with no package: the standard library, including modules a recent version removed, and the runtime's own.
- Its line comment, block comment, and string quote syntax, and any token that looks like a quote but isn't (Rust's lifetimes).
- Its test file naming, its test-skip and focus forms, its linter-suppression comments, and its assertion forms.
- Its lockfile names.
- Its package registry, and a CLI command that answers whether a package exists, with what it prints for a missing one.
