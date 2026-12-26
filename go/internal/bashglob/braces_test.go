package bashglob

import (
	"strings"
	"testing"
	"time"
)

// A { that closes no group is text, and reading past many of them is one pass.
func TestBracesTakesNoLongerForUnclosedBraces(t *testing.T) {
	t.Parallel()
	open := strings.Repeat("{", 10_000)
	for name, glob := range map[string]string{
		"braces":       open + ".pem",
		"lists":        strings.Repeat("{a,", 3500) + ".pem",
		"before lists": open + strings.Repeat("{a,b}", 10),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			start := time.Now()
			Braces(glob)
			if took := time.Since(start); took > time.Second {
				t.Errorf("took %s", took)
			}
		})
	}
}
