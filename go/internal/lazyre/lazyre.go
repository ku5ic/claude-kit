// Package lazyre holds patterns that compile on first use. Each hook call is
// a new process, and compiling every package's patterns at its start cost
// more than a short hook's own work.
package lazyre

import (
	"regexp"
	"sync"
)

var all []func() *regexp.Regexp

// New is expr's pattern, compiled the first time it's called for. A package
// variable holds it. An expr that doesn't compile panics there, so a test
// compiles All.
func New(expr string) func() *regexp.Regexp {
	re := sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(expr) })
	all = append(all, re)
	return re
}

// All is every pattern New has made.
func All() []func() *regexp.Regexp { return all }
