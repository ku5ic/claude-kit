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
		text := readRules(t, rules+file)
		for _, want := range wants {
			if !strings.Contains(text, want) {
				t.Errorf("%s doesn't say %q", file, want)
			}
		}
	}
}

// output.md owns the rules for a reader who skims. A session may never open it,
// so SKILL.md repeats the main ones, and report-format holds no copy.
func TestTheSkimmingRulesHaveOneOwner(t *testing.T) {
	t.Parallel()
	const skills = "../../../skills/"
	owner := readRules(t, skills+"kit-rules/reference/output.md")
	hard := readRules(t, skills+"kit-rules/SKILL.md")
	reports := readRules(t, skills+"report-format/SKILL.md")
	for rule, isHard := range map[string]bool{
		"Open with the main point and what the reader has to do,":             true,
		"Say early why it matters to this reader,":                            false,
		"cut what doesn't help the reader understand or act,":                 false,
		"Use short, common words,":                                            false,
		"Past a few sentences, use short sections, the most important first,": true,
		"Bold only what the reader must not miss,":                            true,
		"Make answering easy,":                                                false,
	} {
		if !strings.Contains(owner, rule) {
			t.Errorf("output.md doesn't say %q", rule)
		}
		if isHard && !strings.Contains(hard, rule) {
			t.Errorf("kit-rules' SKILL.md doesn't say %q", rule)
		}
	}
	for _, copied := range []string{"A heading says what's in the section", "Bold only", "most important item first"} {
		if strings.Contains(reports, copied) {
			t.Errorf("report-format's SKILL.md still says %q, which output.md owns", copied)
		}
	}
	if want := "`skills/kit-rules/reference/output.md` section 1"; !strings.Contains(reports, want) {
		t.Errorf("report-format's SKILL.md doesn't point to %s", want)
	}
}

func readRules(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
