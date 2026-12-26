package compress

import (
	"fmt"
	"slices"
	"testing"
)

func TestCheckTopWantsFourLabelsUnderTheFirstHeading(t *testing.T) {
	t.Parallel()
	const (
		labels = "- **Result:** It works.\n- **Decide:** none\n- **Risks:** none\n- **Numbers:** 4 steps\n"
		none   = "1 no short top"
	)
	for name, tt := range map[string]struct {
		text string
		want []string
	}{
		"a report":                   {"# Debt: shop\n\nGenerated: today Scope: shop\n\n## TL;DR\n\n" + labels + "\n---\n\n## Findings\n", nil},
		"right under the title":      {"# Plan\n\n" + labels + "\n## Context\n", nil},
		"no title":                   {"## TL;DR\n\n" + labels, nil},
		"no heading at all":          {labels, nil},
		"after frontmatter":          {"---\na: b\n---\n# Plan\n\n## TL;DR\n\n" + labels, nil},
		"the colon outside the bold": {"# Plan\n\n- **Result**: a\n- **Decide**: b\n- **Risks**: c\n- **Numbers**: d\n", nil},
		"no bullets and no bold":     {"# Plan\n\nResult: a\n\nDecide: b\n\nRisks: c\n\nNumbers: d\n", nil},
		"a list under a label":       {"# Plan\n\n- **Result:** a\n- **Decide:**\n  - this one\n  - that one\n- **Risks:** c\n- **Numbers:** d\n", nil},
		"bold with no colon":         {"# Plan\n\n- **Result** a\n- **Decide** b\n- **Risks** c\n- **Numbers** d\n", nil},
		"bold with a full stop":      {"# Plan\n\n**Result.** a\n\n**Decide.** b\n\n**Risks**. c\n\n**Numbers.** d\n", nil},
		"labels as headings":         {"# Plan\n\n## Result\n\na\n\n## Decide\n\n1. b\n\n## Risks\n\n- c\n\n## Numbers\n\n| Steps |\n| --- |\n| 4 |\n\n## Context\n\nWhy.\n", nil},
		"headings under a TL;DR":     {"# Plan\n\n## TL;DR\n\n### **Result**\n\na\n\n### Decide:\n\nb\n\n### Risks\n\nc\n\n### Numbers\n\nd\n", nil},
		"headings that say it":       {"## Result: a\n## Decide: b\n## Risks: c\n## Numbers: d\n", nil},
		"a heading with no text":     {"# Plan\n\n## Result\n\na\n\n## Decide\n\n## Risks\n\nc\n\n## Numbers\n\nd\n", []string{"7 Decide is empty"}},
		"label headings that come late": {"# Plan\n\n## Context\n\nWhy.\n\n## Result\n\na\n\n## Decide\n\nb\n\n## Risks\n\nc\n\n## Numbers\n\nd\n",
			[]string{none}},
		"a label heading after another section": {"# Plan\n\n## Result\n\na\n\n## Decide\n\nb\n\n## Risks\n\nc\n\n## Context\n\nWhy.\n\n## Numbers\n\nd\n",
			[]string{"1 no Numbers"}},
		"headings that only start with a label": {"# Plan\n\n## Result of the run\n\na\n\n## Risks and limits\n\nc\n", []string{none}},
		"bold words that start with a label":    {"# Plan\n\n**Results** a\n\n**Risks and limits** c\n", []string{none}},
		"a line more after the four":            {"# Plan\n\n" + labels + "- **Steps:** one each\n", nil},
		"labels as bold lines":                  {"# Plan\n\n## TL;DR\n\n**Result**\n\na\n\n**Decide:**\n\nb\n\n**Risks**\n\nc\n\n**Numbers**\n\nd\n", nil},
		"a bold line above the TL;DR":           {"# Plan\n\n**Draft, not approved**\n\n## TL;DR\n\n" + labels, nil},
		"windows line endings":                  {"# Plan\r\n\r\n- **Result:** a\r\n- **Decide:** b\r\n- **Risks:** c\r\n- **Numbers:** d\r\n", nil},
		"an empty text":                         {"", []string{none}},
		"no labels":                             {"# Plan\n\n## TL;DR\n\n- It works.\n", []string{none}},
		"the word inside a sentence":            {"# Plan\n\nThe Result: Decide: Risks: Numbers: all here\n", []string{none}},
		"a top that comes late":                 {"# Plan\n\n## Context\n\nWhy.\n\n## TL;DR\n\n" + labels, []string{none}},
		"labels in a code block":                {"# Plan\n\n```markdown\n" + labels + "```\n", []string{none}},
		"one label missing":                     {"# Plan\n\n- **Result:** a\n- **Decide:** b\n- **Numbers:** d\n", []string{"1 no Risks"}},
		"two labels missing":                    {"# Plan\n\n- **Result:** a\n- **Risks:** c\n", []string{"1 no Decide", "1 no Numbers"}},
		"an empty label":                        {"# Plan\n\n- **Result:** a\n- **Decide:**\n- **Risks:** c\n- **Numbers:** d\n", []string{"4 Decide is empty"}},
		"the last label empty":                  {"# Plan\n\n- **Result:** a\n- **Decide:** b\n- **Risks:** c\n- **Numbers:** -\n\n## Context\n\nWhy.\n", []string{"6 Numbers is empty"}},
		"the wrong order":                       {"# Plan\n\n- **Decide:** b\n- **Result:** a\n- **Risks:** c\n- **Numbers:** d\n", []string{"4 Result comes after Decide"}},
		"a label from a later section": {"# Plan\n\n## TL;DR\n\n- **Result:** a\n- **Decide:** b\n- **Risks:** c\n\n## Counts\n\n- **Numbers:** d\n",
			[]string{"1 no Numbers"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var got []string
			for _, f := range CheckTop(tt.text) {
				if f.Kind != Top {
					t.Errorf("kind %q", f.Kind)
				}
				got = append(got, fmt.Sprintf("%d %s", f.Line, f.Text))
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
