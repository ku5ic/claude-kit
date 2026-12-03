# Testing

Traps and practices for `_test.go` files.

## `t.Fatal` or `t.FailNow` from a goroutine the test started

`failure`. `FailNow` must be called from the goroutine running the test or benchmark function.

Enforced by: `vet` `testinggoroutine` and `staticcheck` `SA2002`, both on by default.

## `t.Setenv` or `t.Chdir` in a parallel test

`warning`. Neither can be used in a parallel test or one with parallel ancestors.

## `time.Sleep` to wait in a test

`warning`. The Go blog: "Using real time in tests causes slow and flaky tests." Use `testing/synctest` on 1.25+.
