# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| `go vet` | All 35 analyzers, among them `copylocks`, `defers`, `errorsas`, `hostport`, `lostcancel`, `printf`, `slog`, `stdversion`, `testinggoroutine`, `waitgroup` | None; all are on | `go vet ./...` |
| `go test`'s vet | 12 analyzers: `atomic`, `bools`, `buildtag`, `directive`, `errorsas`, `ifaceassert`, `nilfunc`, `printf`, `slog`, `stdversion`, `stringintconv`, `tests` | `-vet=all` for every analyzer | `go test`; `-vet=off` disables it |
| golangci-lint 2.15 | errcheck, govet (36 analyzers, `loopclosure` off at Go 1.22+), ineffassign, staticcheck (all but `ST1000`, `ST1003`, `ST1016`, `ST1020` to `ST1022`), unused | errorlint; containedctx; errcheck `check-blank`; gosec `G104` | `golangci-lint run`, configured in `.golangci.yml` |
| staticcheck | All checks but `SA9003`, `ST1000`, `ST1003`, `ST1016`, `ST1020` to `ST1023` | None for correctness; the off ones are style | `staticcheck ./...` |
| Race detector | Off | `-race` | `go test -race`, `go run -race`; finds only races that happen at run time, at 5 to 10 times the memory and 2 to 20 times the time |
| gofmt, goimports | Formatting only; goimports also adds and removes imports | None | The editor, or golangci-lint's formatters, which are off until `formatters.enable` lists them |
