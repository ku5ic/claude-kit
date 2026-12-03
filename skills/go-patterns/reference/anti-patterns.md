# Anti-patterns

Severity levels: the report-format skill.

Contents: errors (discards, comparisons, `%v`, nil pointers, `errors.As`, results before errors), goroutines and sync (leaks, `wg.Add`, races, copies, `once.Do`), contexts (cancel, nil, keys, struct fields), and formatting and security (`String`, `defer`, `slog`, host and port, `math/rand`).

## `_ = f()` discarding an error

`failure`. Code Review Comments: "Do not discard errors using `_` variables." Handle the error, return it, or panic only in a truly exceptional case.

Enforced by: `errcheck` `check-blank`, off by default.

## `err == ErrNotFound` on a wrapped error

`failure`. A wrapped error never compares equal, so the branch never runs. Use `errors.Is`, and `errors.AsType` or `errors.As` in place of a type assertion.

Enforced by: `errorlint` `comparison` and `asserts`, off by default.

## `fmt.Errorf("load %s: %v", path, err)` where callers inspect the cause

`warning`. `%v` formats the error into text, so `errors.Is` and `errors.As` can't reach the cause. Use `%w`.

Enforced by: `errorlint` `errorf`, off by default.

## A nil `*MyErr` returned as `error`

`failure`. An interface holding a nil pointer is non-nil, so the caller's `err != nil` is true.

```go
var p *MyErr = nil; return p // non-nil error
return nil                   // declare the result as error, return nil
```

## `errors.As(err, target)` with a non-pointer target

`failure`. `errors.As` panics unless the target is a non-nil pointer to an error type or an interface.

Enforced by: `vet` `errorsas`, on by default.

## `f, err := os.Open(name)` with `f` used before `err` is checked

`failure`. Go 1.21 through 1.24 compiled the nil check after the error check, so the code ran on a nil result. Check `err` first.

```go
f, err := os.Open(name); n := f.Name(); if err != nil { ... }  // wrong
f, err := os.Open(name); if err != nil { ... }; n := f.Name()  // right
```

## `go func() { ch <- v }()` with no receiver and no exit

`failure`. A goroutine blocked on a channel send or receive leaks, since the garbage collector won't end it, and a send on a closed channel panics. Make clear when, or whether, it exits.

## `wg.Add(1)` inside the goroutine it counts

`failure`. An `Add` with a positive delta at zero must happen before `Wait`, which a goroutine's own `Add` doesn't guarantee. Call `Add` before the `go` statement, or use `wg.Go` on 1.25+.

Enforced by: `vet` `waitgroup` (1.25+) and `staticcheck` `SA2000`, both on by default.

## `m[k] = v` in one goroutine and `m[k]` in another, with no lock

`failure`. Unsynchronized map access can crash the program, and a race on a multiword value can corrupt memory. Serialize access with a mutex or a channel.

The race detector finds a race only when it happens at run time.

Enforced by: `go test` `-race`, off by default.

## A copied `sync.Mutex`, `sync.WaitGroup`, or value whose methods take `*T`

`failure`. The `sync` types must not be copied after first use, and a copied `bytes.Buffer` aliases the original's array.

Enforced by: `vet` `copylocks`, on by default.

## `once.Do(f)` where `f` can panic

`warning`. `Do` treats a panic as a return, so later calls return without running `f`.

## A `context.CancelFunc` not called on every path

`warning`. The `context` docs say to call `cancel` as soon as the work in that context completes.

Enforced by: `vet` `lostcancel`, on by default.

## A nil `context.Context`

`warning`. The `context` docs: "Do not pass a nil Context, even if a function permits it."

Enforced by: `staticcheck` `SA1012`, on by default.

## `context.WithValue(ctx, "user", u)` with a built-in key type

`warning`. A string key collides with other packages' keys. Use an unexported key type.

Enforced by: `staticcheck` `SA1029`, on by default.

## A `context.Context` field in a struct

`warning`. Pass `ctx` to each function that needs it. The one exception is a method whose signature must match a standard library interface.

Enforced by: `containedctx`, off by default.

## A `String` method that formats its own receiver with `%v` or `%s`

`failure`. Effective Go: a `String` method that calls `Sprintf` this way recurs into itself indefinitely, and `fmt` doesn't protect against it.

Enforced by: `vet` `printf`, on by default.

## `defer log.Println(time.Since(start))`

`warning`. Vet reports a non-deferred `time.Since` call inside a `defer`, whose result isn't the function's running time.

Enforced by: `vet` `defers`, on by default.

## A `log/slog` call with mismatched keys and values

`warning`. Pass alternating keys and values, or `slog.Attr` values. Vet reports invalid key/value arguments.

Enforced by: `vet` `slog`, on by default.

## `fmt.Sprintf("%s:%d", host, port)` as a dial address

`warning`. The address breaks for an IPv6 host. Use `net.JoinHostPort`.

Enforced by: `vet` `hostport` (1.25+), on by default.

## A key generated with `math/rand` or `math/rand/v2`

`failure`. Code Review Comments: "Do not use package `math/rand` or `math/rand/v2` to generate keys, even throwaway ones." Use `crypto/rand`.
