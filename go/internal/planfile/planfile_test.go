package planfile

import "testing"

func TestNextIsTheFirstOpenStepWhole(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		plan string
		want Position
		ok   bool
	}{
		"an open step after ticked ones": {
			plan: "# Plan\n\n- [ ] not a step\n\n## Steps\n\n- [x] 1. One.\n- [ ] 2. Two.\n- [ ] 3. Three.\n\n## Notes\n\n- [ ] no step\n",
			want: Position{Step: "- [ ] 2. Two.", Line: 8, N: 2, Total: 3, Open: 2}, ok: true,
		},
		"a step over several lines": {
			plan: "## Steps\r\n* [ ] 1. One\r\ncarries on.\r\n\r\n  A paragraph.\r\n\r\n  - [ ] a part\r\n  ```sh\r\nrun\r\n  ```\r\n\r\n* [ ] 2. Two.\r\n",
			want: Position{Step: "* [ ] 1. One\ncarries on.\n\n  A paragraph.\n\n  - [ ] a part\n  ```sh\nrun\n  ```", Line: 2, N: 1, Total: 3, Open: 3}, ok: true,
		},
		"a step before a plain item": {
			plan: "## Steps\n- [ ] 1. One\n- a note\n",
			want: Position{Step: "- [ ] 1. One", Line: 2, N: 1, Total: 1, Open: 1}, ok: true,
		},
		"a step before text of its own": {
			plan: "## Steps\n- [ ] 1. One\n\nThe rest waits.\n",
			want: Position{Step: "- [ ] 1. One", Line: 2, N: 1, Total: 1, Open: 1}, ok: true,
		},
		"under a phase's heading": {
			plan: "## Steps\n\n### Build\n- [x] 1. One\n\n### Ship ###\n- [ ] 2. Two\n### Later\n",
			want: Position{Heading: "Ship", Step: "- [ ] 2. Two", Line: 7, N: 2, Total: 2, Open: 1}, ok: true,
		},
		"a checkbox in a code block": {
			plan: "## Steps\n```md\n### Sample\n- [ ] sample\n```\n- [X] 1. One\n- [ ] 2. Two\n",
			want: Position{Step: "- [ ] 2. Two", Line: 7, N: 2, Total: 2, Open: 1}, ok: true,
		},
		"a comment in a code block": {
			plan: "## Steps\n- [x] 1. One\n\n```sh\n# run it\n```\n\n- [ ] 2. Two\n# Notes\n- [ ] no step\n",
			want: Position{Step: "- [ ] 2. Two", Line: 8, N: 2, Total: 2, Open: 1}, ok: true,
		},
		"a sample plan in a code block": {
			plan: "# Plan\n```md\n## Steps\n- [ ] sample\n```\n## Steps\n- [ ] 1. One\n",
			want: Position{Step: "- [ ] 1. One", Line: 7, N: 1, Total: 1, Open: 1}, ok: true,
		},
		"no Steps heading": {
			plan: "# Plan\n## Build\n- [ ] One\n",
			want: Position{Heading: "Build", Step: "- [ ] One", Line: 3, N: 1, Total: 1, Open: 1}, ok: true,
		},
		"every step ticked":    {plan: "## Steps\n- [x] 1. One\n  - [X] a part\n", want: Position{Total: 2}},
		"no step":              {plan: "## Steps\n\nNone yet.\n"},
		"an empty plan":        {},
		"an unclosed fence":    {plan: "## Steps\n```\n- [ ] 1. One\n"},
		"a step on no newline": {plan: "- [ ]", want: Position{Step: "- [ ]", Line: 1, N: 1, Total: 1, Open: 1}, ok: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, ok := Next([]byte(tt.plan))
			if got != tt.want || ok != tt.ok {
				t.Errorf("got %+v, %v\nwant %+v, %v", got, ok, tt.want, tt.ok)
			}
		})
	}
}
