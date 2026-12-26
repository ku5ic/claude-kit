package bashguard

import (
	"path/filepath"
	"testing"

	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

// Each case runs guard-pr from a cwd holding tell.md (a tier 1 tell),
// clean.md, and tell.json and clean.json request bodies, against the real
// kit.yml.
func TestGuardPR(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	cwd := testutil.Physical(t, t.TempDir())
	testutil.Write(t, filepath.Join(cwd, "tell.md"), "## Summary\n\nI hope this helps.\n")
	testutil.Write(t, filepath.Join(cwd, "clean.md"), "## Summary\n\nReads the body from disk.\n")
	testutil.Write(t, filepath.Join(cwd, "tell.json"), `{"title": "fix: x", "body": "I hope this helps."}`)
	testutil.Write(t, filepath.Join(cwd, "clean.json"), `{"body": "Reads the body from disk."}`)
	for _, c := range []struct {
		name, cmd string
		status    int
	}{
		{"passthrough: not gh", `echo "I hope this helps."`, 0},
		{"passthrough: gh pr view", `gh pr view 3 --json body`, 0},
		{"block: gh issue create -b", `gh issue create -t x -b "I hope this helps."`, 2},
		{"block: gh issue comment --body-file", `gh issue comment 3 --body-file tell.md`, 2},
		{"passthrough: gh issue view", `gh issue view 3 --json body`, 0},
		{"block: gh issue close --comment", `gh issue close 3 -r "not planned" --comment "I hope this helps."`, 2},
		{"block: gh pr reopen -c", `gh pr reopen 3 -c "I hope this helps."`, 2},
		{"block: gh pr merge --body", `gh pr merge 3 --squash --body "I hope this helps."`, 2},
		{"block: gh pr merge -t subject", `gh pr merge 3 -s -t "I hope this helps"`, 2},
		{"block: pr review's bool -c leaves -b read", `gh pr review 3 -c -b "I hope this helps."`, 2},
		{"passthrough: gh issue review isn't a subcommand", `gh issue review 3 -b "I hope this helps."`, 0},
		{"allow: a clean body", `gh pr create -t "fix: x" -b "Reads the body from disk."`, 0},
		{"block: --body", `gh pr create --title "fix: x" --body "I hope this helps."`, 2},
		{"block: -b", `gh pr comment 3 -b "I hope this helps."`, 2},
		{"block: --body=", `gh pr review 3 --approve --body="I hope this helps."`, 2},
		{"block: a tell in the title", `gh pr edit 3 --title "I hope this helps"`, 2},
		{"block: a $(cat <<EOF) body", "gh pr create -t x -b \"$(cat <<'EOF'\n## Summary\n\nI hope this helps.\nEOF\n)\"", 2},
		{"block: a $(cat file) body", `gh pr create -t x -b "$(cat tell.md)"`, 2},
		{"allow: a $(cat file) title", `gh pr create -t "$(cat clean.md)" -F clean.md`, 0},
		{"block: --body-file", `gh pr edit 3 --body-file tell.md`, 2},
		{"block: -F after a flag with no value", `gh pr create -t x -dF tell.md`, 2},
		{"block: -b after a flag with no value", `gh pr create -t x -wb "I hope this helps."`, 2},
		{"block: -F attached after a flag with no value", `gh release create v1 -dpFtell.md`, 2},
		{"block: pr review -aF", `gh pr review 3 -aF tell.md`, 2},
		{"block: gh api -iF body=@file", `gh api repos/o/r/pulls/3 -iF body=@tell.md`, 2},
		{"allow: an F that is a label", `gh pr create -t x -lF tell.md -b "Reads the body from disk."`, 0},
		{"block: -R before the group", `gh -R o/r pr create -t x --body-file tell.md`, 2},
		{"block: --repo= before the group", `gh --repo=o/r pr create -t x -F tell.md`, 2},
		{"block: -R between the group and its command", `gh pr -R o/r create -t x -F tell.md`, 2},
		{"block: the text before the group", `gh -b "I hope this helps." pr create -t x`, 2},
		{"allow: another command's words as values", `gh issue list --search pr --label create -b "I hope this helps."`, 0},
		{"block: gh pr new is create", `gh pr new -t x -F tell.md`, 2},
		{"block: gh pr revert -F", `gh pr revert 3 -F tell.md`, 2},
		{"allow: --body-file clean", `gh pr edit 3 --body-file clean.md`, 0},
		{"block: -F with a cd first", "cd .. && cd " + filepath.Base(cwd) + " && gh pr edit 3 -F tell.md", 2},
		{"block: -F - from a heredoc", "gh pr comment 3 -F - <<'EOF'\nI hope this helps.\nEOF", 2},
		{"block: -F - from a < file", `gh pr comment 3 -F - < tell.md`, 2},
		{"block: a tell next to a literal dollar amount", `gh pr comment 3 -b "Costs $5. I hope this helps."`, 2},
		{"allow: the tell quoted in the body", `gh pr comment 3 -b 'Bans "I hope this helps".'`, 0},
		{"allow: a dense tier 3 passage is only logged", `gh pr comment 3 -b "A robust, meticulous, comprehensive tool."`, 0},
		{"block: gh api -f body=", `gh api repos/o/r/pulls/3 -X PATCH -f body="I hope this helps."`, 2},
		{"block: gh api --raw-field body=", `gh api repos/o/r/issues/3/comments --raw-field "body=I hope this helps."`, 2},
		{"block: gh api -F body=text", `gh api repos/o/r/issues/3/comments -F "body=I hope this helps."`, 2},
		{"block: gh api -F body=@file", `gh api repos/o/r/pulls/3 -X PATCH -F body=@tell.md`, 2},
		{"allow: gh api -f body=@file is the literal text", `gh api repos/o/r/pulls/3 -X PATCH -f body=@tell.md`, 0},
		{"allow: gh api -F body=@clean file", `gh api repos/o/r/pulls/3 -X PATCH -F body=@clean.md`, 0},
		{"allow: gh api another field", `gh api repos/o/r/pulls/3 -X PATCH -f state="I hope this helps."`, 0},
		{"block: gh api --input JSON body", `gh api repos/o/r/pulls/3 -X PATCH --input tell.json`, 2},
		{"allow: gh api --input clean JSON", `gh api repos/o/r/pulls/3 -X PATCH --input clean.json`, 0},
		{"block: gh api --input JSON inline comment", "gh api repos/o/r/pulls/3/reviews --input - <<'EOF'\n{\"comments\": [{\"path\": \"a.go\", \"body\": \"I hope this helps.\"}]}\nEOF", 2},
		{"block: the second of two $(cat <<EOF) in one body", "gh pr create -t x -b \"$(cat <<'EOF'\nReads a.\nEOF\n)\n\n$(cat <<'EOF'\nI hope this helps.\nEOF\n)\"", 2},
		{"passthrough: glab mr view", `glab mr view 3 -F json`, 0},
		{"block: glab mr create -d", `glab mr create -t "fix: x" -d "I hope this helps."`, 2},
		{"block: glab mr update --description-file", `glab mr update 3 --description-file tell.md`, 2},
		{"allow: glab mr create clean", `glab mr create -t "fix: x" --description-file clean.md`, 0},
		{"block: glab mr note -m", `glab mr note 3 -m "I hope this helps."`, 2},
		{"block: glab mr comment is note", `glab mr comment 3 -m "I hope this helps."`, 2},
		{"block: glab mr accept is merge", `glab mr accept 3 -sm "I hope this helps."`, 2},
		{"block: glab -R before mr new", `glab -R g/p mr new -t x -yd "I hope this helps."`, 2},
		{"block: glab mr note create -m", `glab mr note create 3 -m "I hope this helps."`, 2},
		{"block: glab issue create --description", `glab issue create -t x --description "I hope this helps."`, 2},
		{"block: glab release create -N", `glab release create v1 -N "I hope this helps."`, 2},
		{"allow: glab mr create -m is a milestone", `glab mr create -t "fix: x" -m "I hope this helps." -d "Reads the body."`, 0},
		{"block: glab api -f description=", `glab api projects/1/merge_requests/3 -X PUT -f description="I hope this helps."`, 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := k.pr(cwd, c.cmd)
			r.Want(t, c.status)
			if c.status == 2 {
				r.Has(t, "I hope this helps", "slop-patterns")
			}
		})
	}
}

// Text the guard can't read blocks, naming its source, since no check sees
// it; a heredoc or a < file is read.
func TestGuardPRBlocksWhatItCantRead(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	cwd := testutil.Physical(t, t.TempDir())
	testutil.Write(t, filepath.Join(cwd, "tell.md"), "## Summary\n\nI hope this helps.\n")
	testutil.Write(t, filepath.Join(cwd, "clean.md"), "Reads the body from disk.\n")
	for _, c := range []struct {
		name, cmd string
		status    int
	}{
		{"-F - from a pipe", `cat tell.md | gh pr comment 3 -F -`, 2},
		{"-F /dev/stdin from a pipe", `cat tell.md | gh pr comment 3 -F /dev/stdin`, 2},
		{"-F - from a pipe beside another descriptor", `cat tell.md | gh pr comment 3 -F - 3< clean.md`, 2},
		{"-F - from a copied descriptor", `gh pr comment 3 -F - < clean.md <&3`, 2},
		{"a clean -F - from descriptor 0", `gh pr comment 3 -F - 0< clean.md`, 0},
		{"-F - from two redirects", `gh pr comment 3 -F - <<< "Reads it." < tell.md`, 2},
		{"-F - from /dev/stdin in a pipe", `cat tell.md | gh pr comment 3 -F - < /dev/stdin`, 2},
		{"-F - from a variable's here-string", `gh pr comment 3 -F - <<< "$BODY"`, 2},
		{"a clean -F - here-string", `gh pr comment 3 -F - <<< 'Costs $x.'`, 0},
		{"a file the command writes first", "printf x > tell.md && gh pr edit 3 -F tell.md", 2},
		{"a missing file", `gh pr edit 3 -F missing.md`, 2},
		{"a file a shell heredoc writes first", "bash <<'EOF'\nprintf x > tell.md\ngh pr edit 3 -F tell.md\nEOF", 2},
		{"a $(cat file) the command writes first", "printf x > clean.md && gh pr create -t \"$(cat clean.md)\" -F clean.md", 2},
		{"a $(cat file) an expansion names", `gh pr create -t "$(cat $TITLE)" -F clean.md`, 2},
		{"a $(cat file) beside other text", `gh pr create -t "fix: $(cat clean.md)" -F clean.md`, 2},
		{"a body in a variable", `gh pr comment 3 -b "$BODY"`, 2},
		{"a body naming a variable in single quotes", `gh pr comment 3 -b 'Reads $BODY.'`, 0},
		{"a body with an escaped dollar", `gh pr comment 3 -b "Reads \$BODY."`, 0},
		{"a field naming a variable in single quotes", `gh api repos/o/r/pulls/3 -f body='Reads $BODY.'`, 0},
		{"gh api -F body=@-", `cat tell.md | gh api repos/o/r/pulls/3 -X PATCH -F body=@-`, 2},
		{"gh api --input that isn't JSON", `gh api repos/o/r/pulls/3 -X PATCH --input tell.md`, 2},
		{"printf piped to -F -", `printf x | gh pr create -t x -F -`, 2},
		{"gh api body=@- from a pipe", `cat body.md | gh api repos/o/r/pulls/3 -F body=@-`, 2},
		{"a heredoc awk changes", "gh pr create -t x -b \"$(cat <<'EOF' | awk '{print $NF}'\nReads it.\nEOF\n)\"", 2},
		{"a heredoc with another command after it", "gh pr create -t x -b \"$(cat <<'EOF'\nReads it.\nEOF\ngit log -1\n)\"", 2},
		{"a clean -F - heredoc", "gh pr create -t x -F - <<'EOF'\nReads the body from disk.\nEOF", 0},
		{"an empty body from /dev/null", `gh pr create -t x -F /dev/null`, 0},
		{"a clean -F - < file", `gh pr comment 3 -F - < clean.md`, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := k.pr(cwd, c.cmd)
			r.Want(t, c.status)
			if c.status == 2 {
				r.Has(t, "can't read", "rule  unread-text")
			}
		})
	}
}

// An unquoted heredoc holding an expansion can't be read, as --body "$BODY"
// can't.
func TestGuardPRBlocksAHeredocAnExpansionBuilds(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	for cmd, status := range map[string]int{
		"gh pr create -t x --body-file - <<EOF\n$BODY\nEOF":                          2,
		"gh pr create -t x --body-file - <<EOF\n`cat notes.md`\nEOF":                 2,
		"gh pr create -t x -F - <<-EOF\n\t$BODY\n\tEOF":                              2,
		"gh pr comment 3 -F /dev/stdin <<EOF\n$BODY\nEOF":                            2,
		"gh pr create -t x -b \"$(cat <<EOF\n$BODY\nEOF\n)\"":                        2,
		"gh pr create -t \"$(cat <<EOF\nfix: $BODY\nEOF\n)\" -b x":                   2,
		"gh pr create -t x -b \"$(cat <<'EOF'\nReads it.\nEOF\necho $BODY)\"":        2,
		"gh api repos/o/r/pulls/3 -F body=@- <<EOF\n$BODY\nEOF":                      2,
		"gh api repos/o/r/pulls/3 -f body=\"$(cat <<EOF\n$BODY\nEOF\n)\"":            2,
		"gh api repos/o/r/pulls/3 --input - <<EOF\n{\"body\": \"$BODY\"}\nEOF":       2,
		"gh api repos/o/r/pulls/3 --input - <<EOF\n{\"$KEY\": \"Reads it.\"}\nEOF":   2,
		"gh api repos/o/r/pulls/3 --input - <<< \"{\\\"$KEY\\\": \\\"x\\\"}\"":       2,
		"glab mr create -t x -d \"$(cat <<EOF\n$BODY\nEOF\n)\"":                      2,
		"gh pr create -t x -b \"$(cat <<EOF\\\n | fmt -w 72\nReads $BODY.\nEOF\n)\"": 2,
		"gh pr create -t x -F - <<EOF\nReads $@.\nEOF":                               2,
		"gh pr create -t x -F - <<EOF\nReads $*.\nEOF":                               2,
		"cat <<EOF | gh pr create -t x -F -\n$BODY\nEOF":                             2,
		"gh api repos/o/r/pulls/3/reviews --input - <<EOF\n{\"event\": \"COMMENT\", \"body\": \"Reads it.\", \"comments\": [{\"path\": \"a.go\", \"line\": 1, \"body\": \"$BODY\"}]}\nEOF": 2,
		"gh api repos/o/r/pulls/3/reviews --input - <<EOF\n{\"comments\": [{\"path\": \"a.go\", \"$KEY\": \"Reads it.\"}]}\nEOF":                                                           2,
		"gh api repos/o/r/pulls/3/reviews --input - <<EOF\n{\"commit_id\": \"$SHA\", \"comments\": [{\"path\": \"$F\", \"body\": \"Reads it.\"}]}\nEOF":                                    0,
		"gh pr create -t x -b \"$(cat <<'EOF'\nReads a.\nEOF\n)\n\n$(cat <<'EOF'\nReads $b.\nEOF\n)\"":                                                                                     0,
		"cat <<'EOF' | gh pr create -t x -F -\nReads $BODY.\nEOF":                                                                                                                          0,
		"gh pr create -t x --body-file - <<'EOF'\n$BODY\nEOF":                                                                                                                              0,
		"gh pr create -t x --body-file - <<\"EOF\"\n$BODY\nEOF":                                                                                                                            0,
		"gh pr create -t x --body-file - <<\\EOF\n$BODY\nEOF":                                                                                                                              0,
		"gh pr create -t x --body-file - <<E\"O\"F\n$BODY\nEOF":                                                                                                                            0,
		"gh pr create -t x -b \"$(cat <<'EOF'\n$BODY\nEOF\n)\"":                                                                                                                            0,
		"gh pr create -t x -b \"$(cat <<E\"O\"F\n$BODY\nEOF\n)\"":                                                                                                                          0,
		"gh pr create -t x --body-file - <<EOF\nCosts $5, \\$BODY, \\`x\\`.\nEOF":                                                                                                          0,
		"gh pr create -t x -b \"$(cat <<EOF\nCosts $5, \\$BODY, \\`x\\`.\nEOF\n)\"":                                                                                                        0,
		"gh api repos/o/r/pulls/3 --input - <<'EOF'\n{\"body\": \"$BODY\"}\nEOF":                                                                                                           0,
		// The expansion builds no PR text.
		"gh api repos/o/r/pulls/3 --input - <<EOF\n{\"state\": \"$STATE\"}\nEOF":                          0,
		"gh api repos/o/r/pulls/3 --input - <<EOF\n{\"state\": \"$STATE\", \"body\": \"Reads it.\"}\nEOF": 0,
		"gh api repos/o/r/labels -F color=@- <<EOF\n$COLOR\nEOF":                                          0,
		"gh secret set KEY --body-file - <<EOF\n$VALUE\nEOF":                                              0,
		"cat > notes.md <<EOF && gh pr create -t x -b 'Reads it.'\n$BODY\nEOF":                            0,
	} {
		t.Run(cmd, func(t *testing.T) {
			t.Parallel()
			r := k.pr("", cmd)
			r.Want(t, status)
			if status == 2 {
				r.Has(t, "can't read the text of", "an expansion builds the text", "rule  unread-text")
			}
		})
	}
}
