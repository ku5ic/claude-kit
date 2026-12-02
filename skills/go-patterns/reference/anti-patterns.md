# Anti-patterns

Severity levels: the report-format skill.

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

## `f, err := os.Open(name)` with `f` used before `err` is checked

`failure`. Go 1.21 through 1.24 compiled the nil check after the error check, so the code ran on a nil result. Check `err` first.

```go
f, err := os.Open(name); n := f.Name(); if err != nil { ... }  // wrong
f, err := os.Open(name); if err != nil { ... }; n := f.Name()  // right
```

## `go func() { ch <- v }()` with no receiver and no exit

`failure`. A goroutine blocked on a channel send or receive leaks, since the garbage collector won't end it, and a send on a closed channel panics. Make clear when, or whether, it exits.

## `m[k] = v` in one goroutine and `m[k]` in another, with no lock

`failure`. Unsynchronized map access can crash the program, and a race on a multiword value can corrupt memory. Serialize access with a mutex or a channel.

The race detector finds a race only when it happens at run time.

Enforced by: `go test` `-race`, off by default.

## `once.Do(f)` where `f` can panic

`warning`. `Do` treats a panic as a return, so later calls return without running `f`.

## A `context.Context` field in a struct

`warning`. Pass `ctx` to each function that needs it. The one exception is a method whose signature must match a standard library interface.

Enforced by: `containedctx`, off by default.

## A key generated with `math/rand` or `math/rand/v2`

`failure`. Code Review Comments: "Do not use package `math/rand` or `math/rand/v2` to generate keys, even throwaway ones." Use `crypto/rand`.
