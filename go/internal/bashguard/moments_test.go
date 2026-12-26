package bashguard

import (
	"slices"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/config"
)

func TestMoments(t *testing.T) {
	t.Parallel()
	commit, report := []string{config.MomentCommit}, []string{config.MomentReport}
	for _, tc := range []struct {
		name, cmd string
		want      []string
	}{
		{"git add stages files", "git add a.go", commit},
		{"git stage is its other name", "git stage a.go", commit},
		{"git -C names another folder", "git -C /tmp/x add -A", commit},
		{"a second command in the line counts", "cd /tmp && git add .", commit},
		{"git diff reads a diff", "git diff --cached | head -50", commit},
		{"git diff inside a substitution", "echo \"$(git diff --stat)\"", commit},
		{"gh pr diff reads a PR's", "gh pr diff 12", commit},
		{"gh's own flags may come first", "gh -R o/r pr diff 12", commit},
		{"glab mr diff reads an MR's", "glab mr diff 12", commit},
		{"kit scratch-dir asks for a report's path", "kit scratch-dir review x", report},
		{"the checkout's kit too", "KIT_DEV=1 bin/kit scratch-dir review x", report},
		{"a path kept in a variable", "F=$(kit scratch-dir review x) && echo \"$F\"", report},
		{"both in one command", "git diff > \"$(kit scratch-dir review x)\"", []string{config.MomentCommit, config.MomentReport}},
		{"git status does neither", "git status --short", nil},
		{"git log does neither", "git log --oneline -5", nil},
		{"git commit alone is too late for a note", "git commit -q -m x", nil},
		{"a word in quotes is no command", "echo 'git add a.go; kit scratch-dir x'", nil},
		{"a file named diff", "cat diff", nil},
		{"diff itself compares files, not a change", "diff a b", nil},
		{"another kit command", "kit plan", nil},
		{"gh pr view reads no diff", "gh pr view 12", nil},
		{"npm add stages nothing", "npm add left-pad", nil},
		{"an empty command", "", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := Moments(tc.cmd, "/home/u", "/tmp", "bash"); !slices.Equal(got, tc.want) {
				t.Errorf("Moments(%q) = %v, want %v", tc.cmd, got, tc.want)
			}
		})
	}
}
