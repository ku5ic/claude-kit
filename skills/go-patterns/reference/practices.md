# Practices

From Code Review Comments, Effective Go, the Go blog, and the package docs. They hold on every Go version.

## `panic` for a normal error

`warning`. Code Review Comments: "Don't use panic for normal error handling." Return an `error`. A library keeps any `panic` and `recover` inside its own package.
