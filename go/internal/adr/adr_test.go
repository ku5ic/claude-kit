package adr

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

func TestDir(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  string // relative to root; "" for none
	}{
		{".adr-dir names the folder", map[string]string{".adr-dir": "architecture/decisions\n", "docs/adr/0001-x.md": ""}, "architecture/decisions"},
		{"an empty .adr-dir falls back", map[string]string{".adr-dir": "\n", "docs/adr/0001-x.md": ""}, "docs/adr"},
		{"adr-tools' default comes first", map[string]string{"doc/adr/0001-x.md": "", "docs/decisions/0001-x.md": ""}, "doc/adr"},
		{"MADR's folder", map[string]string{"docs/decisions/0001-x.md": ""}, "docs/decisions"},
		{"none", map[string]string{"README.md": ""}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			for name, body := range tc.files {
				testutil.Put(t, root, name, body)
			}
			want := ""
			if tc.want != "" {
				want = filepath.Join(root, tc.want)
			}
			if got := Dir(root); got != want {
				t.Errorf("Dir = %q, want %q", got, want)
			}
		})
	}
}

// A clone can hold a link to a device or to a folder outside it. Reading
// /dev/zero never ends.
func TestADRsOutsideTheRepoOrNoFileAreLeftOut(t *testing.T) {
	t.Parallel()
	const accepted = "# 1. X\n\n## Status\n\nAccepted\n\n## Decision\n\nUse `a.go`.\n"
	outside := t.TempDir()
	testutil.Put(t, outside, "0001-x.md", accepted)
	link := func(t *testing.T, target, path string) {
		t.Helper()
		if err := os.Symlink(target, path); err != nil {
			t.Fatal(err)
		}
	}
	for name, tt := range map[string]struct {
		setup func(t *testing.T, root string)
		dir   string // relative to root; "" for none
		found int
	}{
		".adr-dir is a device": {func(t *testing.T, root string) {
			link(t, "/dev/zero", filepath.Join(root, ".adr-dir"))
			testutil.Put(t, root, "docs/adr/0001-x.md", accepted)
		}, "docs/adr", 1},
		"an ADR is a device": {func(t *testing.T, root string) {
			testutil.Put(t, root, "docs/adr/0001-x.md", accepted)
			link(t, "/dev/zero", filepath.Join(root, "docs/adr/0002-y.md"))
		}, "docs/adr", 1},
		".adr-dir names a folder outside": {func(t *testing.T, root string) {
			rel, err := filepath.Rel(root, outside)
			if err != nil {
				t.Fatal(err)
			}
			testutil.Put(t, root, ".adr-dir", rel+"\n")
		}, "", 0},
		".adr-dir names a link out": {func(t *testing.T, root string) {
			testutil.Put(t, root, ".adr-dir", "adrs\n")
			link(t, outside, filepath.Join(root, "adrs"))
		}, "", 0},
		"the default folder is a link out": {func(t *testing.T, root string) {
			testutil.Put(t, root, "docs/a.md", "")
			link(t, outside, filepath.Join(root, "docs/adr"))
		}, "", 0},
		"the folder is a link inside": {func(t *testing.T, root string) {
			testutil.Put(t, root, "decisions/0001-x.md", accepted)
			testutil.Put(t, root, "docs/a.md", "")
			link(t, "../decisions", filepath.Join(root, "docs/adr"))
		}, "docs/adr", 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			tt.setup(t, root)
			want := ""
			if tt.dir != "" {
				want = filepath.Join(root, tt.dir)
			}
			got := Dir(root)
			if got != want {
				t.Fatalf("Dir = %q, want %q", got, want)
			}
			if n := len(Accepted(got)); got != "" && n != tt.found {
				t.Errorf("%d accepted, want %d", n, tt.found)
			}
		})
	}
}

func TestAccepted(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, text      string
		accepted        bool
		title, decision string
		cites, notCites string
	}{
		{"adr-tools, accepted", "# 1. Use Go\n\nDate: 2026-01-01\n\n## Status\n\nAccepted\n\n## Context\n\nWhy.\n\n## Decision\n\nHooks live in `go/internal/hooks/`.\n\n## Consequences\n\nMore Go.\n",
			true, "1. Use Go", "Hooks live in `go/internal/hooks/`.", "go/internal/hooks/stop.go", "go/internal/hook.go"},
		{"adr-tools, accepted with a note", "# 2. Amend\n\n## Status\n\nAccepted, amends [1](0001-use-go.md)\n\n## Decision\n\nUse `kit.yml`.\n",
			true, "2. Amend", "Use `kit.yml`.", "kit.yml", "go"},
		{"adr-tools, superseded", "# 3. Old\n\n## Status\n\nSuperseded by [4](0004-new.md)\n\n## Decision\n\nUse `x.go`.\n",
			false, "", "", "", ""},
		{"MADR front matter, accepted", "---\nstatus: accepted\ndate: 2026-01-01\n---\n# Use MADR\n\n## Decision Outcome\n\nChosen option: `docs/decisions/`.\n",
			true, "Use MADR", "Chosen option: `docs/decisions/`.", "docs/decisions/0001-x.md", "docs/adr/0001-x.md"},
		{"MADR front matter, quoted status", "---\nstatus: \"accepted\"\n---\n# Quoted\n\n## Decision Outcome\n\nYes.\n",
			true, "Quoted", "Yes.", "", ""},
		{"MADR front matter, proposed", "---\nstatus: proposed\n---\n# Maybe\n\n## Decision Outcome\n\nUse `y.go`.\n",
			false, "", "", "", ""},
		{"a bare word in backticks names no folder", "# 5. Words\n\n## Status\n\nAccepted\n\n## Decision\n\nWrite it in `go`.\n",
			true, "5. Words", "Write it in `go`.", "", "go/internal/x.go"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			testutil.Put(t, dir, "0001-record.md", tc.text)
			testutil.Put(t, dir, "notes.txt", tc.text)
			got := Accepted(dir)
			if !tc.accepted {
				if len(got) != 0 {
					t.Errorf("Accepted = %+v, want none", got)
				}
				return
			}
			if len(got) != 1 {
				t.Fatalf("Accepted = %+v, want the .md record alone", got)
			}
			a := got[0]
			if a.Path != filepath.Join(dir, "0001-record.md") || a.Title != tc.title || a.Decision != tc.decision {
				t.Errorf("got path %q, title %q, decision %q", a.Path, a.Title, a.Decision)
			}
			if tc.cites != "" && !a.Cites(tc.cites) {
				t.Errorf("doesn't cite %q", tc.cites)
			}
			if tc.notCites != "" && a.Cites(tc.notCites) {
				t.Errorf("cites %q", tc.notCites)
			}
		})
	}
}
