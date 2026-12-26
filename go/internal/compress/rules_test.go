package compress

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// Claude writes by the rules and Check judges by its limits, so the two have
// to name the same numbers.
func TestTheRulesNameTheLimits(t *testing.T) {
	t.Parallel()
	const rules = "../../../skills/kit-rules/"
	for file, wants := range map[string][]string{
		"SKILL.md": {
			fmt.Sprintf("Put at most %d items in a list, %d words in a paragraph or list item, and %d words in a sentence,", listItems, blockWords, sentenceWords),
		},
		"reference/output.md": {
			fmt.Sprintf("Keep a sentence to %d words, and to %d names or numbers,", sentenceWords, sentenceNames),
			fmt.Sprintf("Keep a paragraph or list item to %d words,", blockWords),
			fmt.Sprintf("Put at most %d items in a list", listItems),
			fmt.Sprintf("Give every %d words a heading,", headingWords),
		},
		"reference/workflow.md": {
			"Open a plan with a `## TL;DR`, its labels " + strings.Join(TopLabels, ", ") + ",",
			fmt.Sprintf("at most %d steps under each", listItems),
		},
	} {
		data, err := os.ReadFile(rules + file)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range wants {
			if !strings.Contains(string(data), want) {
				t.Errorf("%s doesn't say %q", file, want)
			}
		}
	}
}
