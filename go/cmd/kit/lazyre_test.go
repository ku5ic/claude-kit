package main

import (
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/lazyre"
)

// This package imports every other, so All is every pattern of the binary.
// One that doesn't compile would panic only in the hook that first uses it.
func TestEveryLazyPatternCompiles(t *testing.T) {
	t.Parallel()
	patterns := lazyre.All()
	if len(patterns) == 0 {
		t.Fatal("no patterns")
	}
	for _, re := range patterns {
		re()
	}
}
