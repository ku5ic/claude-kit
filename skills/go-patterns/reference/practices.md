# Practices

From Code Review Comments, Effective Go, the Go blog, and the package docs. They hold on every Go version.

Contents: errors (wrapping, `errors.Join`, panics, in-band values, early return, error strings), contexts, interfaces and types, names, and concurrency style.

## `%w` on an error that exposes the implementation

`info`. Wrapping makes the wrapped error part of your API. The Go blog: "Do not wrap an error when doing so would expose implementation details." Use `%v` there on purpose.

## `errors.Join(errs...)`

`info`. Joins several errors into one and drops nil ones. `errors.Unwrap` doesn't unwrap a joined error, so match it with `errors.Is` or `errors.As`.

## `panic` for a normal error

`warning`. Code Review Comments: "Don't use panic for normal error handling." Return an `error`. A library keeps any `panic` and `recover` inside its own package.

## An in-band error value such as `-1`, `""`, or `nil`

`info`. Return an extra `error` or `ok bool` result instead.

## `else` after a branch that returns

`info`. Handle the error first and return early, so the normal path keeps a minimal indentation.

Enforced by: `revive` `indent-error-flow`, off by default.

## `errors.New("Failed to load.")`

`info`. An error string starts lowercase and ends without punctuation.

Enforced by: `staticcheck` `ST1005`, on by default.

## `func Load(cfg Config, ctx context.Context)`

`info`. A function that takes a Context takes it first, named `ctx`.

## `context.WithValue` for an optional parameter

`info`. Context values carry only request-scoped data that transits processes and APIs.

## `type Store interface` beside its only implementation

`info`. Declare an interface in the package that uses it, and only once it's used. The implementing package returns a concrete type.

## `*io.Reader`

`info`. The FAQ's answer to whether to use one: "Almost never."

## `func (this *Server)`, or a receiver named differently per method

`info`. A receiver is a short name for its type, the same on every method, never `me`, `this`, or `self`. If in doubt whether the receiver is a pointer, make it one.

Enforced by: `staticcheck` `ST1006`, on by default; `ST1016`, off by default.

## `userId`, `ServeHttp`

`info`. An initialism keeps one case throughout: `userID`, `ServeHTTP`.

Enforced by: `staticcheck` `ST1003`, off by default.

## Package `util`, `common`, or `chubby.ChubbyFile`

`info`. A package name means something, and identifiers don't repeat it.

## A named result to avoid a `var`, or a naked return in a long function

`info`. Name results when they document the function. A naked return is fine only in a function a handful of lines long.

## `GetOwner()` as a getter

`info`. Effective Go: a `Get` prefix on a getter is neither idiomatic nor necessary.

## `s := []string{}` for an empty slice

`info`. Declare `var s []string`. The nil slice is the preferred style.

## `func Area(r *Rect)` only to save a copy

`info`. Pass the value.

## `func Fetch(ctx context.Context) <-chan Result` where a synchronous call would do

`info`. Code Review Comments: "Prefer synchronous functions."

## `import . "pkg"`

`info`. Code Review Comments: don't use `import .` in your programs.

Enforced by: `staticcheck` `ST1001`, on by default.
