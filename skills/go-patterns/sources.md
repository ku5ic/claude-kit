# go-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Release History: https://go.dev/doc/devel/release
- Go Code Review Comments: https://go.dev/wiki/CodeReviewComments
- Effective Go: https://go.dev/doc/effective_go
- Go FAQ: https://go.dev/doc/faq
- The Go Memory Model: https://go.dev/ref/mem
- Package context: https://pkg.go.dev/context

### Version notes

Checked: 2026-12-20 against https://go.dev/doc/devel/release, https://go.dev/dl/?mode=json, and the release notes at https://go.dev/doc/go1.27, https://go.dev/doc/go1.26, https://go.dev/doc/go1.25

- 1.27 (2026-08-19; 1.27.5 and 1.26.12 the supported releases on 2026-12-08): generic methods; `encoding/json` on v2 with `GOEXPERIMENT=nojsonv2`; `uuid`; `stdversion` in `go test`; removed GODEBUG settings.
- 1.26 (2026-02-10): `new(expr)`; `errors.AsType`; `go fix` modernizers; `T.ArtifactDir`; `ReverseProxy.Director` and PKCS #1 v1.5 encryption deprecated.
- 1.25 (2025-08-12): `sync.WaitGroup.Go`; `testing/synctest` GA; vet `waitgroup` and `hostport`; the 1.21 to 1.24 nil-check bug fixed.

### Claims

- The `go` directive sets the language version: https://go.dev/doc/toolchain. GODEBUG defaults follow it: https://go.dev/doc/godebug. `stdversion` reports newer symbols: https://go.dev/doc/go1.23

## reference/upgrades.md

### Claims

- 1.27.5 and 1.26.12 security fixes: https://go.dev/doc/devel/release
- 1.27 rows (generic methods, json v2, `uuid`, `stdversion` in `go test`, removed GODEBUG settings, timer channels always unbuffered): https://go.dev/doc/go1.27
- 1.26 rows (`new(expr)`, `errors.AsType`, `go fix`, `ArtifactDir`, `ReverseProxy.Director`, PKCS #1 v1.5, ignored random parameters, `testing/cryptotest`, `url.Parse` colons, 307 redirects, `go mod init`): https://go.dev/doc/go1.26
- Run `go fix` on each toolchain update, fixes gated by file version: https://go.dev/blog/gofix
- 1.25 rows (`WaitGroup.Go`, `synctest`, `GOMAXPROCS`, `CrossOriginProtection`): https://go.dev/doc/go1.25
- 1.24 rows (generic aliases, `tool` directives, `T.Context`, `B.Loop`, `T.Chdir`, `crypto/rand.Read`, RSA 1024, `Seed` no-op, `os.Root`, `AddCleanup`, `omitzero`, vet `printf`, `crypto/cipher` deprecations, `x509sha1`): https://go.dev/doc/go1.24
- `T.Context` canceled just before Cleanup: https://pkg.go.dev/testing#T.Context
- 1.23 rows (iterators, timer channels gated by the `go` line, `godebug` directive): https://go.dev/doc/go1.23
- 1.22 rows (loop variables, range over int, `ServeMux`, `math/rand/v2`, `slices` zeroing, TLS 1.2 minimum, `PointerTo`, `sql.Null[T]`): https://go.dev/doc/go1.22
- Loop variables gated by the `go` line: https://go.dev/wiki/LoopvarExperiment
- 1.21 `panic(nil)` and `panicnil` for a `go` line of 1.20 or lower: https://go.dev/doc/go1.21, https://go.dev/doc/godebug
- 1.27, `tls.Config.Rand` is deprecated: https://go.dev/doc/go1.27

## reference/anti-patterns.md

### Claims

- `_` discards: https://go.dev/wiki/CodeReviewComments (Handle Errors). errcheck `check-blank` off: https://raw.githubusercontent.com/golangci/golangci-lint/v2.16.0/.golangci.reference.yml
- `err ==` and assertions on wrapped errors: https://pkg.go.dev/errors. errorlint: https://github.com/polyfloyd/go-errorlint
- `%v` against `%w`: https://pkg.go.dev/fmt#Errorf, https://go.dev/blog/go1.13-errors
- Nil pointer in an `error` interface: https://go.dev/doc/faq (Why is my nil error value not equal to nil?)
- `errors.As` panics on a bad target: https://pkg.go.dev/errors#As. vet `errorsas`: https://pkg.go.dev/golang.org/x/tools/go/analysis/passes/errorsas
- Result used before its error, the 1.21 to 1.24 nil check: https://go.dev/doc/go1.25
- Goroutine leaks: https://go.dev/wiki/CodeReviewComments (Goroutine Lifetimes)
- `wg.Add` before `Wait`: https://pkg.go.dev/sync#WaitGroup. vet `waitgroup`: https://pkg.go.dev/golang.org/x/tools/go/analysis/passes/waitgroup. `SA2000`: https://staticcheck.dev/docs/checks/
- Races and map access: https://go.dev/ref/mem, https://go.dev/doc/faq, https://go.dev/doc/articles/race_detector
- Copying `sync` types and `*T` values: https://pkg.go.dev/sync, https://go.dev/wiki/CodeReviewComments (Copying)
- `once.Do` and a panic: https://pkg.go.dev/sync#Once.Do
- `lostcancel`: https://pkg.go.dev/golang.org/x/tools/go/analysis/passes/lostcancel. Nil Context and key types: https://pkg.go.dev/context, https://go.dev/blog/context. `SA1012`, `SA1029`: https://staticcheck.dev/docs/checks/
- Context in a struct, and the interface exception: https://pkg.go.dev/context, https://go.dev/wiki/CodeReviewComments (Contexts). containedctx: https://github.com/sivchari/containedctx
- `String` recursion: https://go.dev/doc/effective_go (Printing), https://pkg.go.dev/fmt. vet `printf`: https://pkg.go.dev/golang.org/x/tools/go/analysis/passes/printf
- `defers`, `slog`, `hostport` analyzers: https://pkg.go.dev/cmd/vet, https://go.dev/doc/go1.22, https://go.dev/doc/go1.25
- `math/rand` keys: https://go.dev/wiki/CodeReviewComments (Crypto Rand)

## reference/practices.md

### Claims

- Wrapping as API, `%v` on purpose: https://go.dev/blog/go1.13-errors
- `errors.Join`: https://pkg.go.dev/errors#Join
- Panics, in-band errors, error flow, error strings, contexts, interfaces, receivers, initialisms, package names, named results, empty slices, pass values, synchronous functions, dot imports: https://go.dev/wiki/CodeReviewComments
- Context values and the `ctx` parameter: https://pkg.go.dev/context
- Pointer to an interface: https://go.dev/doc/faq
- Getters, panics inside a package: https://go.dev/doc/effective_go
- `ST1001`, `ST1003`, `ST1005`, `ST1006`, `ST1016`: https://staticcheck.dev/docs/checks/. revive `indent-error-flow` off by default: https://raw.githubusercontent.com/golangci/golangci-lint/v2.16.0/pkg/lint/lintersdb/builder_linter.go

## reference/tooling.md

### Claims

- `go vet` runs all analyzers: https://pkg.go.dev/cmd/vet
- `go test`'s vet subset: https://pkg.go.dev/cmd/go (Test packages), whose list omits `slog`; `defaultVetFlags` in https://raw.githubusercontent.com/golang/go/go1.27.0/src/cmd/go/internal/test/test.go
- golangci-lint 2.16.0 and its default linters: https://golangci-lint.run/docs/product/changelog/, https://golangci-lint.run/docs/welcome/quick-start/, https://raw.githubusercontent.com/golangci/golangci-lint/v2.16.0/pkg/lint/lintersdb/builder_linter.go
- golangci-lint's govet and staticcheck defaults: https://raw.githubusercontent.com/golangci/golangci-lint/v2.16.0/pkg/golinters/govet/govet.go, https://raw.githubusercontent.com/golangci/golangci-lint/v2.16.0/.golangci.reference.yml
- staticcheck's own defaults: https://staticcheck.dev/docs/configuration/
- Race detector scope and overhead: https://go.dev/doc/articles/race_detector
- gofmt, goimports, golangci-lint formatters: https://pkg.go.dev/cmd/gofmt, https://pkg.go.dev/golang.org/x/tools/cmd/goimports, https://golangci-lint.run/docs/formatters/
- gosec `G104`: https://github.com/securego/gosec/blob/master/RULES.md

## reference/testing.md

### Claims

- `FailNow` from the test goroutine, `Setenv` and `Chdir` in parallel tests: https://pkg.go.dev/testing. `testinggoroutine`: https://pkg.go.dev/cmd/vet. `SA2002`: https://staticcheck.dev/docs/checks/
- Real time in tests: https://go.dev/blog/synctest
