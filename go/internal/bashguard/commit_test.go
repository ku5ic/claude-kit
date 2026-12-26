package bashguard

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ku5ic/claude-kit/go/internal/git"
	"github.com/ku5ic/claude-kit/go/internal/hook"
	"github.com/ku5ic/claude-kit/go/internal/testutil"
)

func TestCommitting(t *testing.T) {
	t.Parallel()
	for cmd, want := range map[string]bool{
		`git commit -m "x"`:                           true,
		`git -C repo -c user.name=x commit -qm x`:     true,
		"git -C . \\\ncommit -m x":                    true,
		`FOO=1 command git commit --amend`:            true,
		`echo $(git commit -m x)`:                     true,
		`git status && make commit`:                   false,
		`echo "git commit -m x"`:                      false,
		`git log --grep commit`:                       false,
		"cat > n.md <<EOF\ngit commit is a word\nEOF": false,
		// mvdan can't parse the unterminated heredoc: the raw text decides.
		"git commit -m \"$(cat <<EOF\nfeat: x\n)\"": true,
	} {
		if got := commitCalls(cmd, "/", "")[0].commits(cmd); got != want {
			t.Errorf("committing(%q) = %v, want %v", cmd, got, want)
		}
	}
}

func TestMessageIsWhatTheCommitMsgHookWouldRead(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	testutil.Write(t, filepath.Join(dir, "sub", "msg.txt"), "fix: from a file\n")
	for cmd, want := range map[string]string{
		"git commit -m \"$(cat <<'EOF'\nfeat: x\n\nbody\nEOF\n)\"":     "feat: x\n\nbody\n",
		"git commit -F - <<'EOF'\nfix: y\nEOF":                         "fix: y\n",
		"git commit -F - <<\\EOF\nfix: y\nEOF":                         "fix: y\n",
		"git commit -F - <<'END-MSG'\nfix: y\nEND-MSG":                 "fix: y\n",
		"git commit \\\n  -F - <<'EOF'\nfix: y\nEOF":                   "fix: y\n",
		"git commit -F /dev/stdin <<'EOF'\nfix: y\nEOF":                "fix: y\n",
		"cat > f <<'A' && git commit -F - <<'B'\nfile\nA\nfix: y\nB":   "fix: y\n",
		"cat <<'EOF' | git commit -F -\nfix: y\nEOF":                   "fix: y\n",
		`git commit -F - <<< "fix: y"`:                                 "fix: y\n",
		`git -C sub commit -F - < sub/msg.txt`:                         "fix: from a file\n",
		"git commit -m \"$(cat <<\\EOF\nfix: y\nEOF\n)\"":              "fix: y\n",
		"git commit -m \"$(cat <<'END-MSG'\nfix: y\nEND-MSG\n)\"":      "fix: y\n",
		`git commit -m "feat: a" -m "body"`:                            "feat: a\n\nbody\n",
		`git commit -am "feat: cluster"`:                               "feat: cluster\n",
		"git commit -m \"feat: a\" -m \"$(cat <<'EOF'\nbody\nEOF\n)\"": "feat: a\n\nbody\n",
		`git commit --message="feat: long"`:                            "feat: long\n",
		`git -C sub commit -F msg.txt`:                                 "fix: from a file\n",
		// Written by the command itself: what's on disk now is stale.
		`echo "feat: new" > sub/msg.txt && git -C sub commit -F msg.txt`: "",
		// Named only after the commit, as a cleanup: the file on disk is the message.
		`git -C sub commit -F msg.txt && rm sub/msg.txt`: "fix: from a file\n",
		`git commit --amend --no-edit`:                   "",
	} {
		c := commitCalls(cmd, dir, "")[0]
		if got, _ := message(cmd, c, c.repo); got != want {
			t.Errorf("message(%q) = %q, want %q", cmd, got, want)
		}
	}
	// An expansion: the text as written, but not the message git gets.
	cmd := `git commit -m "fix: $MSG"`
	c := commitCalls(cmd, dir, "")[0]
	if got, unread := message(cmd, c, c.repo); got != "fix: $MSG\n" || unread == "" {
		t.Errorf("message(%q) = %q, %q, want the text as written and unread", cmd, got, unread)
	}
}

// A message the guard can't read blocks, since no check sees it; a commit
// that gives none (--no-edit) goes on.
func TestGuardCommitBlocksAnUnreadMessage(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	cwd := testutil.Physical(t, t.TempDir())
	testutil.Write(t, filepath.Join(cwd, "msg.txt"), "fix: from a file\n")
	for cmd, status := range map[string]int{
		`git commit -m "$msg"`: 2,
		"git commit -m \"fix: x\" -m \"$(git log -1 --format=%b)\"": 2,
		`printf 'fix: x' | git commit -F -`:                         2,
		`git commit -F - <<< "$MSG"`:                                2,
		`printf 'fix: x' | git commit -F /dev/stdin`:                2,
		`printf 'fix: x' | git commit -F - < /dev/stdin`:            2,
		`git commit -F /dev/fd/3 3< msg.txt`:                        2,
		`git commit -F - <<< "fix: y" < msg.txt`:                    2,
		"git commit -F - <<\\EOF\nfix: y\nEOF":                      0,
		`git commit -F - < msg.txt`:                                 0,
		`echo "fix: new" > msg.txt && git commit -F msg.txt`:        2,
		`S=/tmp && git commit -F $S/msg.txt`:                        2,
		`git commit -F missing.txt`:                                 2,
		"git commit -F - <<'EOF'\nfix: y\nEOF":                      0,
		"git commit -m \"$(cat <<'EOF'\nfix: y\nEOF\n)\"":           0,
		`git commit -F msg.txt`:                                     0,
		`git commit -m "fix: costs \$5"`:                            0,
		// The shell expands none of these, so each is the message.
		`git commit -m "fix: read \$BODY"`:            0,
		`git commit -m 'fix: read $BODY'`:             0,
		"git commit -m 'fix: read `x`'":               0,
		`git commit -m'fix: read $BODY'`:              0,
		`git commit --message='fix: read $BODY'`:      0,
		`git commit -m 'fix: x' -m "It read \$BODY."`: 0,
		`git commit -m 'fix: $BODY' -m "$BODY"`:       2,
		`git commit -m "fix: \$A and $B"`:             2,
		`git commit --amend --no-edit`:                0,
	} {
		t.Run(cmd, func(t *testing.T) {
			t.Parallel()
			r := k.commit(cwd, cmd)
			r.Want(t, status)
			if status == 2 {
				r.Has(t, "can't read the commit message", "rule  unread-text")
			}
		})
	}
}

// An unquoted heredoc holding an expansion can't be read, as -m "$BODY" can't.
// One with a quoted delimiter, or whose $ and backticks are all escaped, can.
func TestGuardCommitBlocksAHeredocAnExpansionBuilds(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	for cmd, status := range map[string]int{
		"git commit -F - <<EOF\nfix: $BODY\nEOF":                          2,
		"git commit -F - <<EOF\nfix: ${BODY}\nEOF":                        2,
		"git commit -F - <<EOF\nfix: $(cat notes.md)\nEOF":                2,
		"git commit -F - <<EOF\nfix: `cat notes.md`\nEOF":                 2,
		"git commit -F - <<EOF\nfix: \\\\$BODY\nEOF":                      2,
		"git commit -F - <<EOF\nfix: $\\\nBODY\nEOF":                      2,
		"git commit -F - <<EOF\nfix: \\\nEOF\n$BODY\nEOF":                 2,
		"git commit -F - <<-EOF\n\tfix: $BODY\n\tEOF":                     2,
		"git commit -F - << EOF\nfix: $BODY\nEOF":                         2,
		"git commit -aF - <<EOF\nfix: $BODY\nEOF":                         2,
		"git commit --file=- <<EOF\nfix: $BODY\nEOF":                      2,
		"git commit -F /dev/stdin <<EOF\nfix: $BODY\nEOF":                 2,
		"git commit \\\n  -F - <<EOF\nfix: $BODY\nEOF":                    2,
		"<<EOF git commit -F -\nfix: $BODY\nEOF":                          2,
		"cat <<EOF | git commit -F -\nfix: $BODY\nEOF":                    2,
		"cat <<-EOF | git commit -F -\n\tfix: $BODY\n\tEOF":               2,
		"cat <<EOF | git commit -F -\nfix: \\\nEOF\n$BODY\nEOF":           2,
		"git commit -F - <<E\\\nOF\nfix: $BODY\nEOF":                      2,
		"cat <<EOF | (git commit -F -)\nfix: $BODY\nEOF":                  2,
		"(git commit -F -) <<EOF\nfix: $BODY\nEOF":                        2,
		"cat > f <<'A' && cat <<B | git commit -F -\nx\nA\nfix: $BODY\nB": 2,
		"cat <<'A' <<B | git commit -F -\nfix: x\nA\nfix: $BODY\nB":       2,
		"bash <<'X'\ngit commit -F - <<EOF\nfix: $BODY\nEOF\nX":           2,
		"git commit -m \"$(cat <<EOF\nfix: $BODY\nEOF\n)\"":               2,
		"git commit -m \"$(cat <<-EOF\n\tfix: $BODY\n\tEOF\n)\"":          2,
		"git commit -m $(cat <<EOF\nfix: $BODY\nEOF\n)":                   2,
		"git commit --message=\"$(cat <<EOF\nfix: $BODY\nEOF\n)\"":        2,
		"git commit -m 'fix: y' -m \"$(cat <<EOF\n$BODY\nEOF\n)\"":        2,
		"git commit -m \"$(cat <<'EOF'\nfix: y\nEOF\necho \"$BODY\")\"":   2,
		"git commit -m \"$(cat \"$FILE\" - <<'EOF'\nfix: y\nEOF\n)\"":     2,
		// Each commit's own heredoc, not the command's first.
		"git commit -F - <<'EOF'\nfix: a\nEOF\ngit add b\ncat <<EOF | git commit -F -\nfix: $BODY\nEOF": 2,
		"cat <<'A' | git commit -F -\nfix: a\nA\ncat <<B | git commit -F -\nfix: $BODY\nB":              2,
		"git commit -F - <<'A' && cat <<B | git commit -F -\nfix: a\nA\nfix: $BODY\nB":                  2,
		"cat > d <<'X'\ngit commit -F - <<'A'\nfix: a\nA\nX\ncat <<B | git commit -F -\nfix: $BODY\nB":  2,
		"{ cat <<A; cat <<'B'; } | git commit -F -\nfix: $BODY\nA\nReads b.\nB":                         2,
		"cat <<A <<'B' | git commit -F -\nfix: $BODY\nA\nfix: b\nB":                                     2,
		"git commit -F - <<EOF\nfix: $@ $*\nEOF":                                                        2,
		"git commit -m \"$(cat <<EOF\\\n\nfix: $BODY\nEOF\n)\"":                                         2,
		"git commit -m \"$(cat <<EOF\\\n | fmt -w 72\nfix: $BODY\nEOF\n)\"":                             2,
		"git commit -m \"$(cat <<'A'\nfix: a\nA\n)\n\n$(cat <<B\n$BODY\nB\n)\"":                         2,
		// Never closed, so it doesn't parse: heredocBody reads it.
		"git commit -m \"$(cat <<EOF\nfix: $BODY\n)\"": 2,

		"git commit -F - <<'EOF'\nfix: $BODY\nEOF":                                       0,
		"git commit -F - <<\"EOF\"\nfix: $BODY\nEOF":                                     0,
		"git commit -F - <<\\EOF\nfix: $BODY\nEOF":                                       0,
		"git commit -F - <<E\"O\"F\nfix: $BODY\nEOF":                                     0,
		"git commit -F - <<-'EOF'\n\tfix: $BODY\n\tEOF":                                  0,
		"cat <<'EOF' | git commit -F -\nfix: \\\nEOF\necho $BODY":                        0,
		"cat <<EOF | git commit -F -\nfix: \\\\\nEOF\necho $BODY":                        0,
		"cat <<'EOF' | git commit -F -\nfix: $BODY\nEOF":                                 0,
		"cat <<E\"O\"F | git commit -F -\nfix: $BODY\nEOF":                               0,
		"cat <<E\\OF | git commit -F -\nfix: $BODY\nEOF":                                 0,
		"git commit -m \"$(cat <<'EOF'\nfix: $BODY\nEOF\n)\"":                            0,
		"git commit -m \"$(cat <<\"EOF\"\nfix: $BODY\nEOF\n)\"":                          0,
		"git commit -m \"$(cat <<\\EOF\nfix: $BODY\nEOF\n)\"":                            0,
		"git commit -m \"$(cat <<E\"O\"F\nfix: $BODY\nEOF\n)\"":                          0,
		"git commit -m \"$(cat <<'EOF'\nfix: $BODY\n)\"":                                 0,
		"git commit -F - <<EOF\nfix: y\nEOF":                                             0,
		"git commit -F - <<EOF\nfix: \\$BODY and \\`x\\` and $5 and 5$\nEOF":             0,
		"git commit -F - <<EOF\nfix: \\\\\\$BODY\nEOF":                                   0,
		"cat <<EOF | git commit -F -\nfix: \\$BODY costs $5\nEOF":                        0,
		"git commit -m \"$(cat <<EOF\nfix: \\$BODY and \\`x\\` and $5\nEOF\n)\"":         0,
		"git commit -m \"$(cat <<'A'\nfix: a $X\nA\n)\n\n$(cat <<'B'\nReads $Y.\nB\n)\"": 0,
		"git commit -m \"$(cat <<'A'\nfix: a\nA\n)\" -m \"$(cat <<'B'\nReads b.\nB\n)\"": 0,
		"git commit -m \"fix: a\n\n$(cat <<'B'\nReads $Y.\nB\n)\"":                       0,
		"git commit -m \"$(cat <<'EOF' | fmt -w 72\nfix: a $X\nEOF\n)\"":                 0,
		"cat - <<'EOF' | tee msg.txt | git commit -F -\nfix: read $X\nEOF":               0,
		"{ cat <<'A'; cat <<'B'; } | git commit -F -\nfix: a $X\nA\nReads b.\nB":         0,
		// The expansion is in another command's heredoc.
		"cat > doc.md <<'X'\ngit commit -F - <<EOF\n$BODY\nEOF\nX\ngit add doc.md\ncat <<'EOF' | git commit -F -\ndocs: show the heredoc\nEOF": 0,
		"cat > f <<EOF && git commit -F - <<'MSG'\n$BODY\nEOF\nfix: y\nMSG":                                                                    0,
		"cat > f <<EOF && cat <<'MSG' | git commit -F -\n$BODY\nEOF\nfix: y\nMSG":                                                              0,
		"cat > f <<EOF\n$BODY\nEOF\ngit commit -m 'fix: y'":                                                                                    0,
		"git commit -m 'fix: y' && cat > f <<EOF\n$BODY\nEOF":                                                                                  0,
	} {
		t.Run(cmd, func(t *testing.T) {
			t.Parallel()
			r := k.commit("", cmd)
			r.Want(t, status)
			if status == 2 {
				r.Has(t, "can't read the commit message: an expansion builds the message", "rule  unread-text")
			}
		})
	}
}

// A command that adds to a heredoc's text or changes it leaves what the guard
// read short of the message, whatever a $ in its own script means.
func TestGuardCommitBlocksAHeredocAnotherCommandChanges(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	for _, cmd := range []string{
		"git commit -m \"$(cat <<'EOF' | awk '{print $NF}'\nfix: a\nEOF\n)\"",
		"git commit -m \"$(cat <<'EOF' | sed s/a/b/\nfix: a\nEOF\n)\"",
		"git commit -m \"$(cat <<'EOF'\nfix: a\nEOF\ngit log -1 --format=%b\n)\"",
		"git commit -m \"$(cat <<'EOF' && cat notes.md\nfix: a\nEOF\n)\"",
		"git commit -m \"$(cat notes.md - <<'EOF'\nfix: a\nEOF\n)\"",
		"git commit -m \"$(cat <<'EOF' | cat - notes.md\nfix: a\nEOF\n)\"",
		"git commit -m \"$(cat <<'EOF' | fmt notes.md\nfix: a\nEOF\n)\"",
		"git commit -m \"$(tr a b <<'EOF'\nfix: a\nEOF\n)\"",
		"cat <<'EOF' | sed '/^<<<<<<< HEAD/d' | git commit -F -\nfix: read $X\nEOF",
		"cat notes.md - <<'EOF' | git commit -F -\nfix: a\nEOF",
		"{ cat <<'EOF'; cat notes.md; } | git commit -F -\nfix: a\nEOF",
	} {
		t.Run(cmd, func(t *testing.T) {
			t.Parallel()
			r := k.commit("", cmd)
			r.Want(t, 2)
			r.Has(t, "can't read the commit message: another command or file adds to the heredoc or changes it", "rule  unread-text")
		})
	}
}

// Heredocs that never close each run to the end of the command, so reading
// every one of them would take minutes.
func TestUnclosedHeredocsAreReadFast(t *testing.T) {
	t.Parallel()
	lines := strings.Repeat("fix: a line of text\n", 20_000)
	for _, cmd := range []string{
		"cat " + strings.Repeat("<<A ", 3_000) + "| git commit -F -\n" + lines,
		"git commit -m x\n" + strings.Repeat("git commit; cat <<A\n", 20_000),
	} {
		start := time.Now()
		heredocBody(cmd)
		if took := time.Since(start); !raced(t) && took > 2*time.Second {
			t.Errorf("%.40s: took %v", cmd, took)
		}
	}
}

// commitlint's config, and a stub commitlint taking only feat: and fix:.
func commitlintRepo(t *testing.T, k *sandbox) string {
	t.Helper()
	repo := gitRepo(t, filepath.Join(k.home, "repo"), "main")
	testutil.Write(t, filepath.Join(repo, "package.json"), `{"commitlint":{"extends":["@commitlint/config-conventional"]}}`)
	testutil.Write(t, filepath.Join(repo, ".gitignore"), "node_modules\n")
	bin := filepath.Join(repo, "node_modules", ".bin", "commitlint")
	testutil.Write(t, bin, "#!/bin/sh\nhead -1 \"$2\" | grep -Eq '^(feat|fix)(\\(.+\\))?: ' || { echo 'type must be one of [feat, fix] [type-enum]'; exit 1; }\n")
	if err := os.Chmod(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	return repo
}

func TestTheProjectsCommitMsgCheckBlocksAMessageItRejects(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	repo := commitlintRepo(t, k)
	r := k.commit(repo, `git commit -m "updated stuff"`)
	r.Want(t, 2)
	r.Has(t, "the project's commit-msg checks reject this message", "FAIL commit-msg (package.json: commitlint)", "type must be one of [feat, fix]")
	k.commit(repo, `git commit -m "feat: add the thing"`).Want(t, 0)
	k.commit(repo, `git commit -m "$MSG"`).Has(t, "rule  unread-text")
}

func TestTheCommitMsgCheckIsTheRepoGitDashCNames(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	repo := commitlintRepo(t, k)
	plain := gitRepo(t, filepath.Join(k.home, "plain"), "main")
	k.commit(plain, `git -C ../repo commit -m "updated stuff"`).Want(t, 2)
	k.commit(repo, `git -C ../plain commit -m "updated stuff"`).Want(t, 0)
	// A cd earlier in the line moves the repo too; one inside a pipeline doesn't.
	k.commit(plain, `cd ../repo && git commit -m "updated stuff"`).Want(t, 2)
	k.commit(repo, `cd ../plain; git commit -m "updated stuff"`).Want(t, 0)
	k.commit(plain, `cd ../repo | true && git commit -m "updated stuff"`).Want(t, 0)
	k.commit(plain, `cd .. && git -C repo commit -m "updated stuff"`).Want(t, 2)
	// A cd in a substitution runs in a subshell: the commit stays put.
	for _, cmd := range []string{`git commit -m "$(cd /tmp && echo x)"`, `(cd /tmp) && git commit -m x`} {
		if c := commitCalls(cmd, repo, "")[0]; c.repo != repo {
			t.Errorf("%s: repo = %q, want %q", cmd, c.repo, repo)
		}
	}
}

// prose is n consecutive prose lines.
func prose(n int) string { return strings.Repeat("a line of plain prose\n", n) }

// sentBack is whether the guard sent a commit nobody approved back to Claude.
func sentBack(r result) bool {
	return r.Status == 2 && strings.Contains(r.Output, "rule  unapproved-commit")
}

// asked is whether the guard asked the user about a commit.
func asked(r result) bool {
	return r.Status == 0 && strings.Contains(r.Output, `"permissionDecision":"ask"`)
}

// skills/kit-rules/reference/workflow.md section 1: a commit request is the
// go, so a commit goes back to Claude, with no prompt for the user, unless the
// current prompt asks for it or an earlier turn showed its subject. With no
// transcript to tell by, the user is asked.
func TestGuardCommitSendsBackAnUnshownMessage(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	commit := func(transcript ...any) result {
		t.Helper()
		k.transcript = ""
		if transcript != nil {
			k.transcript = filepath.Join(t.TempDir(), "t.jsonl")
			testutil.AppendJSONL(t, k.transcript, transcript...)
		}
		return k.commit("", `git commit -m "fix: add sums"`)
	}
	if r := commit(); !asked(r) {
		t.Errorf("no transcript: no ask; output:\n%s", r.Output)
	}
	k.transcript = filepath.Join(t.TempDir(), "gone.jsonl")
	if r := k.commit("", `git commit -m "fix: add sums"`); !asked(r) {
		t.Errorf("a transcript that isn't there: no ask; output:\n%s", r.Output)
	}
	for name, transcript := range map[string][]any{
		"never shown, never asked":     {testutil.UserPrompt("fix it")},
		"shown only in this turn":      {testutil.UserPrompt("fix it"), testutil.AssistantText("Committing `fix: add sums`.")},
		"asked not to commit":          {testutil.UserPrompt("fix it, but don't commit yet")},
		"asked not to, plainly":        {testutil.UserPrompt("Do not commit this.")},
		"not ready yet":                {testutil.UserPrompt("I'm not ready to commit.")},
		"a contracted refusal":         {testutil.UserPrompt("We aren't going to commit this")},
		"a curly-quoted refusal":       {testutil.UserPrompt("We aren\u2019t going to commit this")},
		"asks whether to":              {testutil.UserPrompt("Is it ok to commit?")},
		"asks what's left":             {testutil.UserPrompt("what's left to commit?")},
		"the user's own plan":          {testutil.UserPrompt("let me review the diff first, then commit")},
		"only names a commit message":  {testutil.UserPrompt("the commit message prompt is annoying")},
		"an earlier prompt asked":      {testutil.UserPrompt("commit"), testutil.AssistantText("done"), testutil.UserPrompt("now fix the docs")},
		"only mentions a commit":       {testutil.UserPrompt("review the last commit")},
		"asks about a commit":          {testutil.UserPrompt("what changed in commit abc123?")},
		"a pasted git log":             {testutil.UserPrompt("commit 35c7066\nAuthor: someone\n\n    fix: x")},
		"a remark on commit hooks":     {testutil.UserPrompt("commit hooks keep failing")},
		"a remark on commit style":     {testutil.UserPrompt("commit style is wrong here")},
		"a remark on commit-msg":       {testutil.UserPrompt("commit-msg check keeps failing, look into it")},
		"commit/push in a remark":      {testutil.UserPrompt("Hmm, commit/push are blocked")},
		"pasted git status":            {testutil.UserPrompt("why?\n\nOn branch feat\nnothing to commit, working tree clean")},
		"the subject only mid-reply":   {testutil.UserPrompt("fix it"), testutil.AssistantText("Nothing to fix: add sums of the totals first."), testutil.UserPrompt("go")},
		"not yet, after a comma":       {testutil.UserPrompt("commit it, but not yet")},
		"no commit yet":                {testutil.UserPrompt("no commit yet")},
		"I said not to":                {testutil.UserPrompt("I said don't commit")},
		"not now":                      {testutil.UserPrompt("commit it, but not now")},
		"not right now":                {testutil.UserPrompt("commit it, but not right now")},
		"how to, as a question":        {testutil.UserPrompt("Explain how to commit")},
		"when to, as a question":       {testutil.UserPrompt("when do we commit")},
		"a negation before a comma":    {testutil.UserPrompt("Don't, under any circumstances, commit this.")},
		"a negation on the line above": {testutil.UserPrompt("Don't\ncommit this")},
		"a remark on a hook path":      {testutil.UserPrompt("commit hooks/pre-commit keeps failing")},
		"pre-commit in a remark":       {testutil.UserPrompt("the pre-commit run is slow")},
		"a negation before a name":     {testutil.UserPrompt("Never, per CONTRIBUTING.MD, commit it.")},
		"a negation around a name":     {testutil.UserPrompt("Don't, as Foo.Bar says, commit this.")},
		"a task notification":          {testutil.UserPrompt("fix it"), map[string]any{"type": "user", "origin": map[string]any{"kind": "task-notification"}, "message": map[string]any{"content": "Commit and continue."}}},
		"a peer session's message":     {testutil.UserPrompt("fix it"), map[string]any{"type": "user", "origin": map[string]any{"kind": "peer"}, "message": map[string]any{"content": "commit it"}}},
		"a compaction summary":         {testutil.UserPrompt("fix it"), map[string]any{"type": "user", "isCompactSummary": true, "message": map[string]any{"content": "The user asked to commit it."}}},
	} {
		if r := commit(transcript...); !sentBack(r) {
			t.Errorf("%s: not sent back; output:\n%s", name, r.Output)
		}
	}
	commit(testutil.UserPrompt("fix it")).Has(t, "whose last line asks to commit it", `git -C <dir> commit -q -m "<subject>"`)
	commit(testutil.UserPrompt("fix it"), testutil.AssistantText("Commit as `fix: add sums`?"), testutil.UserPrompt("go")).Empty(t)
	// The proposal sits further back than the transcript's last 4 MB.
	filler := testutil.AssistantText(strings.Repeat("x", 1<<20))
	commit(testutil.UserPrompt("fix it"), testutil.AssistantText("Commit as `fix: add sums`?"),
		filler, filler, filler, filler, filler, testutil.UserPrompt("go")).Empty(t)
	// A subject with quotes sits JSON-escaped in the transcript.
	k.transcript = filepath.Join(t.TempDir(), "quoted.jsonl")
	testutil.AppendJSONL(t, k.transcript, testutil.UserPrompt("fix it"), testutil.AssistantText("Commit as `fix: say \"hi\"`?"), testutil.UserPrompt("go"))
	k.commit("", `git commit -m 'fix: say "hi"'`).Empty(t)
	// A commit with no message of its own goes through on a request, and
	// goes back without one.
	k.transcript = filepath.Join(t.TempDir(), "noedit.jsonl")
	testutil.AppendJSONL(t, k.transcript, testutil.UserPrompt("fix then commit."))
	k.commit("", `git commit --amend --no-edit`).Empty(t)
	k.transcript = filepath.Join(t.TempDir(), "noedit-unasked.jsonl")
	testutil.AppendJSONL(t, k.transcript, testutil.UserPrompt("fix it"))
	if r := k.commit("", `git commit --amend --no-edit`); !sentBack(r) {
		t.Errorf("an unasked --no-edit commit wasn't sent back:\n%s", r.Output)
	}
	commit(testutil.UserPrompt("fix it"), testutil.AssistantText("The message:\n\n```text\nfix: add sums\n```\n\nCommit it?"), testutil.UserPrompt("go")).Empty(t)
	for _, item := range []string{"1. fix: add sums", "2) fix: add sums", "+ fix: add sums", "> 1. **fix: add sums**"} {
		if r := commit(testutil.UserPrompt("fix it"), testutil.AssistantText("Proposed:\n\n"+item+"\n\nCommit it?"), testutil.UserPrompt("go")); r.Output != "" {
			t.Errorf("%q shows the message, yet the guard asked:\n%s", item, r.Output)
		}
	}
	// The user's request stands past a notification or a compaction after it.
	for name, after := range map[string]map[string]any{
		"a task notification":  {"type": "user", "origin": map[string]any{"kind": "task-notification"}, "message": map[string]any{"content": "Background task finished."}},
		"a compaction summary": {"type": "user", "isCompactSummary": true, "message": map[string]any{"content": "This session is being continued."}},
	} {
		if r := commit(testutil.UserPrompt("commit it"), testutil.AssistantText("Running the gate first."), after); asked(r) || sentBack(r) {
			t.Errorf("a request, then %s: the guard held it:\n%s", name, r.Output)
		}
	}
	// A condition, a later time, a standing rule, or a remark the user wrote
	// is still the user's word: whether to hold the commit is theirs.
	for _, prompt := range []string{"if you commit this, CI breaks", "stop, you commit everything without asking", "Commit it after I review the diff",
		"commit it once CI is green", "fix the docs and commit it when the tests pass", "commit them until the release is cut", "When the tests pass, commit it.",
		"Commit it, but only after I review the diff", "Tell us when the tests pass and commit it.", "commit it if the tests pass", "commit it later",
		"commit it as soon as CI is green", "commit it tomorrow", "commit it unless the build fails", "commit the docs fix later", "commit it before I review it",
		"Commit it, but later.", "commit it, tomorrow", "commit and push tomorrow", "the reviewer said commit it", "commit every time tests pass",
		"you can commit any time you want", "Earlier I said commit, now I'm not sure", "Earlier, I said commit, now I'm not sure",
		"the bug is that I said commit and it ran", "commit notes.txt, but only after I review it", "commit main.go and push tomorrow", "commit README.MD",
		"If the tests in Main.Go pass, commit it", "commit them here", "ship it", "commit them as five commits", "Commit it with that message",
		"commit as we go", "make a commit", "do a commit", "create the commit", "git commit", "Yes - commit.", "commit with message fix: x"} {
		if r := commit(map[string]any{"type": "user", "origin": map[string]any{"kind": "human"}, "message": map[string]any{"content": prompt}}); asked(r) || sentBack(r) {
			t.Errorf("%q is the user's word for the commit, yet the guard held it:\n%s", prompt, r.Output)
		}
	}
	for _, prompt := range []string{"Commit and continue.", "Yes, commit.", "fix it and commit", "Commit, then start step 13", "Yes, commit 21, apply both fixes", "can you commit this?", "could you commit it", "please commit", "commit both and continue", "Commit it.", "commit the docs fix", "commit it, then review the next step", "nothing else to fix so commit it", "commit it, but don't push", "commit and push", "commit it, I'll check the diff afterwards", "commit it now, push it tomorrow", "commit it, you can push tomorrow", "I said commit and continue.", "I already said commit it", "Yes, I said commit.", "Fine. I just said commit it", "But first, commit any changes.", "commit every fix", "commit each step", "Ugh, I said commit it", "Yeah, I said commit", "no; I said commit it", "commit it, do not push now", "commit it, not the lockfile, and push now", "commit the time zone fix", "commit the time parsing fix", "Commit notes.txt and .env.", "commit README.md", "commit go/internal/git/git.go and push", "fix it and commit `notes.txt`", "Commit this.Then push", "commit this, but I noticed something, and please tell me if this will be solved within this plan.", "commit it, and let me know if CI fails", "Tests in Main.Go pass, commit it", "commit everything - and push", "commit step 4-5"} {
		if r := commit(map[string]any{"type": "user", "origin": map[string]any{"kind": "human"}, "message": map[string]any{"content": prompt}}); asked(r) || sentBack(r) {
			t.Errorf("%q asks for the commit, yet the guard held it:\n%s", prompt, r.Output)
		}
	}
}

// Each commit in a command is approved and scanned on its own: showing
// the first message approves no second one chained after it.
func TestGuardCommitChecksEveryCommit(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	k.transcript = filepath.Join(t.TempDir(), "t.jsonl")
	testutil.AppendJSONL(t, k.transcript, testutil.UserPrompt("fix it"), testutil.AssistantText("Commit as `fix: add sums`?"), testutil.UserPrompt("go"))
	k.commit("", `git commit -m "fix: add sums"`).Empty(t)
	if r := k.commit("", `git commit -m "fix: add sums" && git commit --allow-empty -m "fix: other"`); !sentBack(r) {
		t.Errorf("a second commit nobody saw wasn't sent back:\n%s", r.Output)
	}
	k.commit("", `git commit -m "fix: add sums"; git commit -m "fix: x" -m "I hope this helps."`).Want(t, 2)
	k.commit("", `git commit -m "fix: add sums" && git commit -m "$MSG"`).Has(t, "rule  unread-text")
}

// Each case feeds guard-commit a command and asserts its status: 0 allow,
// 2 block. gitleaks is whatever PATH holds.
func TestGuardCommit(t *testing.T) {
	t.Parallel()
	shared := newSandbox(t)
	for _, c := range []struct {
		name, cmd string
		status    int
	}{
		// passthrough: hook only inspects git commit commands
		{"passthrough: ls", "ls -la", 0},
		{"passthrough: git status", "git status", 0},
		{"passthrough: git push", "git push origin main", 0},
		{"passthrough: a path starting with commit isn't a commit", "cat > docs/rules.md <<EOF\nNever add Co-Authored-By: Claude\nEOF\ngit add commitlint.config.js", 0},
		{"passthrough: commit as a word in a later command isn't a commit", "git add x\ncat > notes.md <<EOF\nWe commit to Co-Authored-By: Claude docs\nEOF", 0},
		// allow: normal commits
		{"allow: feat conventional commit", `git commit -m "feat: add foo"`, 0},
		{"allow: fix conventional commit", `git commit -m "fix: bar bug"`, 0},
		{"allow: chore with scope", `git commit -m "chore(claude): clean up settings"`, 0},
		{"allow: plain subject without prefix", `git commit -m "Update README with install steps"`, 0},
		{"allow: commit with single-quoted message", `git commit -m 'feat: add foo'`, 0},
		// block: AI-tell phrasing in subject
		{"block: certainly in subject after conventional prefix", `git commit -m "feat: certainly add foo"`, 2},
		{"block: here is in subject", `git commit -m "fix: here is the patch"`, 2},
		{"block: i have at start of subject", `git commit -m "I have refactored the loop"`, 2},
		{"block: let me at start of subject", `git commit -m "let me clean this up"`, 2},
		{"block: in this commit phrasing", `git commit -m "in this commit we add the API"`, 2},
		{"block: AI-tell phrasing in a clustered -am subject", `git commit -am "feat: certainly add foo"`, 2},
		{"block: AI-tell phrasing in a --message= subject", `git commit --message="let me clean this up"`, 2},
		{"block: AI-tell phrasing in a subject with an expansion", `git commit -m "Let me fix $X"`, 2},
		{"block: AI-tell phrasing when a later paragraph has a $", `git commit -m "let me fix it" -m "costs \$5"`, 2},
		// wall of text: only the heredoc opened on the git commit line is the message
		{"block: wall of text in a -m heredoc", "git commit -m \"$(cat <<'EOF'\nfeat: x\n\n" + prose(5) + "EOF\n)\"", 2},
		{"block: wall of text in a -F - heredoc", "git commit -F - <<'EOF'\nfeat: x\n\n" + prose(5) + "EOF", 2},
		{"block: wall of text in a heredoc with a backslashed delimiter", "git commit -F - <<\\EOF\nfeat: x\n\n" + prose(5) + "EOF", 2},
		{"block: wall of text in a heredoc with another delimiter", "git commit -m \"$(cat <<'MSG'\nfeat: x\n\n" + prose(5) + "MSG\n)\"", 2},
		{"block: wall of text in a <<- heredoc closed by a tab-indented delimiter", "git commit -F - <<-MSG\n\tfeat: x\n\n" + prose(5) + "\tMSG", 2},
		{"allow: wall of text in a heredoc writing a file", "cat > notes.md <<'EOF'\n" + prose(20) + "EOF\ngit add -A && git commit -qm init", 0},
		{"allow: wall of text in a heredoc a later command on the commit line opens", "git commit -qm init; cat > notes.md <<'EOF'\n" + prose(9) + "EOF", 0},
		{"allow: wall of text in a heredoc an && after the commit opens", "git commit -qm init && cat <<'EOF' > notes.md\n" + prose(9) + "EOF", 0},
		{"allow: wall of text in a heredoc a ; right after commit opens", "git commit --amend --no-edit; cat > notes.md <<'EOF'\n" + prose(9) + "EOF", 0},
		{"allow: wall of text in a heredoc a ; touching commit opens", "git commit;cat > notes.md <<'EOF'\n" + prose(9) + "EOF", 0},
		{"block: wall of text in a heredoc piped into commit -F -", "cat <<'EOF' | git commit -F -\nfeat: x\n\n" + prose(5) + "EOF", 2},
		// subjects: the commit's heredoc is its message, another heredoc writes a file
		{"block: AI-tell phrasing in a heredoc subject", "git -C . commit -m \"$(cat <<'EOF'\nlet me fix this\nEOF\n)\"", 2},
		{"block: AI-tell phrasing in a <<- heredoc subject with a spaced opener", "git commit -F - <<- \"MSG\"\n\there is the patch\n\tMSG", 2},
		{"allow: a quoted -m subject before a heredoc body", "git commit -m \"feat: x\" -m \"$(cat <<'EOF'\nThe parser dropped the last line.\nEOF\n)\"", 0},
		{"block: AI-tell phrasing opening a heredoc body line", "git commit -m \"feat: x\" -m \"$(cat <<'EOF'\nlet me explain\nEOF\n)\"", 2},
		// slop: a tier in slop.block_tiers blocks anywhere in the message, the rest is logged
		{"block: a tier 1 tell in a -m body", `git commit -m "feat: x" -m "I hope this helps."`, 2},
		{"block: a tier 1 tell in a -F - heredoc body", "git commit -F - <<'EOF'\nfeat: x\n\nI hope this helps.\nEOF", 2},
		{"block: a tier 2 tell", `git commit -m "fix: x" -m "Addressed review feedback."`, 2},
		{"allow: a dense tier 3 passage is only logged", `git commit -m "fix: x" -m "A robust, meticulous, comprehensive tool."`, 0},
		{"allow: a tell quoted in the body", "git commit -m \"docs: x\" -m 'Ban the phrase \"I hope this helps\".'", 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			shared.commit("", c.cmd).Want(t, c.status)
		})
	}
}

// The -F file is scanned for AI tells too; a blocked one names the tell and
// its slug, a logged one lands in the guards log with its rule.
func TestGuardCommitScansTheMessageForAITells(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	testutil.Write(t, filepath.Join(k.home, "msg.txt"), "fix: x\n\nI hope this helps.\n")
	r := k.commit("", "git commit -F msg.txt")
	r.Want(t, 2)
	r.Has(t, `L3    "I hope this helps" -> cut it`, "slop-patterns")

	k.commit("", `git commit -m "fix: x" -m "A robust, meticulous, comprehensive tool."`).Want(t, 0)
	log, _ := os.ReadFile(filepath.Join(k.claude, "logs", "guards.jsonl"))
	for _, want := range []string{"slop-hope-helps", "slop-vocabulary"} {
		if !strings.Contains(string(log), want) {
			t.Errorf("guards log lacks %s:\n%s", want, log)
		}
	}
}

// gitleaks scans the staged diff: exit 0 is clean, 1 a leak, anything else
// an operational error that fails open. The scan runs before the subject
// parsing, so a commit with an unquoted -m, or none, is still scanned, and
// git -C <dir> commit still counts as one.
func TestGuardCommitScansTheStagedDiff(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, cmd    string
		code, status int
		has          string
	}{
		{"allow: gitleaks exits 0 (clean scan)", `git commit -m "feat: add foo"`, 0, 0, ""},
		{"block: gitleaks exits 1 (leak found)", `git commit -m "feat: add foo"`, 1, 2, "gitleaks flagged a secret"},
		{"allow (fail open): gitleaks exits a non-0/1 operational error code", `git commit -m "feat: add foo"`, 2, 0, "gitleaks exited 2"},
		{"block: gitleaks leak is still caught with an unquoted -m message", "git commit -m foo", 1, 2, "gitleaks flagged a secret"},
		{"allow: unquoted -m message with a clean gitleaks scan still passes through", "git commit -m foo", 0, 0, ""},
		{"block: gitleaks leak is still caught with no -m at all (--allow-empty)", "git commit --allow-empty", 1, 2, ""},
		{"block: git -C <dir> commit is still caught by the entry guard (gitleaks leak)", "git -C OTHER commit -m test", 1, 2, "gitleaks flagged a secret"},
		// gitleaks exits 1 on a path it can't stat, the same code as a leak.
		{"allow (fail open): git -C names a missing directory", "git -C " + filepath.Join(t.TempDir(), "missing") + " commit -m test", 1, 0, ""},
		{"block: git -C ~ resolves against home and is scanned", "git -C ~ commit -m test", 1, 2, "gitleaks flagged a secret"},
		// Most expansions name the cwd's repo: "$PWD", "$(git rev-parse --show-toplevel)".
		{"block: git -C names an expansion, so the cwd's repo is scanned", `git -C "$PWD" commit -m test`, 1, 2, "gitleaks flagged a secret"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			k := newSandbox(t)
			other := testutil.Physical(t, t.TempDir())
			for _, dir := range []string{k.home, other} {
				stubGitleaks(t, dir, "exit "+strconv.Itoa(c.code))
			}
			r := k.commit("", strings.ReplaceAll(c.cmd, "OTHER", other))
			r.Want(t, c.status)
			if c.has != "" {
				r.Has(t, c.has)
			} else if strings.Contains(r.Output, "skipping scan") {
				t.Errorf("the scan failed:\n%s", r.Output)
			}
		})
	}

	t.Run("gitleaks is invoked against payload .cwd, not the hook's own cwd", func(t *testing.T) {
		t.Parallel()
		fixture := filepath.Join(testutil.Physical(t, t.TempDir()), "fixture-repo")
		testutil.Mkdir(t, fixture)
		stubGitleaks(t, fixture, "exit 1")
		newSandbox(t).commit(fixture, `git commit -m "feat: add foo"`).Want(t, 2)
	})

	t.Run("a commit that git -C or cd points at home is scanned at home, not the cwd", func(t *testing.T) {
		t.Parallel()
		k := newSandbox(t)
		stubGitleaks(t, k.home, "exit 1")
		for _, cmd := range []string{"git -C $HOME commit -m test", "git -C ${HOME}/ commit -m test", "cd && git commit -m test", "cd $HOME; git commit -m test"} {
			if r := k.commit(t.TempDir(), cmd); r.Status != 2 {
				t.Errorf("%s: home wasn't scanned:\n%s", cmd, r.Output)
			}
		}
	})
}

// gitleaks starts git itself, with flags the kit doesn't choose.
func TestGuardCommitScanRunsNoProgramTheRepoNames(t *testing.T) {
	repo, ran := testutil.HostileRepo(t)
	testutil.Git(t, repo, "add", "a.txt")
	ran()
	newSandbox(t).commit(repo, "git commit -m test").Want(t, 0)
	if got := ran(); got != "" {
		t.Errorf("ran %s", got)
	}
}

// The scan runs before the user approves the commit.
func TestGuardCommitScanFetchesNoMissingObject(t *testing.T) {
	t.Parallel()
	repo := gitRepo(t, testutil.Physical(t, t.TempDir()), "main")
	testutil.Put(t, repo, "a.txt", "one\n")
	testutil.Git(t, repo, "add", "-A")
	testutil.GitID(t, repo, "commit", "-qm", "a")
	testutil.Put(t, repo, "a.txt", "two\n")
	testutil.Git(t, repo, "add", "-A")
	testutil.DropBlob(t, repo, "HEAD:a.txt")
	ran := testutil.Promisor(t, repo)
	newSandbox(t).commit(repo, "git commit -m test").Want(t, 0)
	if _, err := os.Stat(ran); err == nil {
		t.Error("the scan ran the repo's remote.origin.uploadpack")
	}
}

// gitleaks 8.30 exits 0 when its git fails, having read nothing or part.
func TestGuardCommitSaysWhenGitFailsInTheScan(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, stderr string
		status       int
		notice       bool
	}{
		{"git died", "ERR [git] fatal: could not fetch 367101f9 from promisor remote", 0, true},
		{"git only warned", "ERR [git] warning: in the working copy of 'a', LF will be replaced by CRLF", 0, false},
		{"a leak found before git died", "ERR [git] fatal: could not fetch 367101f9 from promisor remote", 1, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			k := newSandbox(t)
			stubGitleaks(t, k.home, `echo "`+c.stderr+`" >&2; exit `+strconv.Itoa(c.status))
			r := k.commit("", "git commit -m test")
			r.Want(t, 2*c.status)
			if got := strings.Contains(r.Output, "git failed in gitleaks (could not fetch 367101f9 from promisor remote); skipping"); got != c.notice {
				t.Errorf("notice %v, want %v:\n%s", got, c.notice, r.Output)
			}
		})
	}
}

// Git LFS smudges what a textconv shows, and downloads what's missing with
// a program the repo's own config can name.
func TestGuardCommitScanLetsGitLFSDownloadNothing(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	stubGitleaks(t, k.home, `[ "$GIT_LFS_SKIP_SMUDGE" = 1 ] || exit 1; exit 0`)
	k.commit("", "git commit -m test").Want(t, 0)
}

// A textconv shows git's reader something other than what the commit holds.
func TestGuardCommitScansPastARepoTextconv(t *testing.T) {
	t.Parallel()
	repo := gitRepo(t, testutil.Physical(t, t.TempDir()), "main")
	testutil.Git(t, repo, "config", "diff.hide.textconv", "true")
	testutil.Git(t, repo, "config", "diff.hide.cachetextconv", "true")
	testutil.Put(t, repo, ".gitattributes", "*.js diff=hide\n")
	testutil.Put(t, repo, "config.js", leakToken+"\n")
	testutil.Git(t, repo, "add", "-A")
	newSandbox(t).commit(repo, "git commit -m test").Want(t, 2)
	if refs, _ := git.Lines(repo, "for-each-ref"); len(refs) > 0 {
		t.Errorf("the scan wrote %q", refs)
	}
}

// Without gitleaks the scan is skipped silently. PATH is the process's, so
// this can't run in parallel.
func TestGuardCommitSkipsTheScanWithoutGitleaks(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	r := newSandbox(t).commit("", `git commit -m "feat: add foo"`)
	r.Want(t, 0)
	// No transcript shows the message, so it asks; nothing about gitleaks.
	if strings.Contains(r.Output, "gitleaks") {
		t.Errorf("gitleaks notice in output:\n%s", r.Output)
	}
}

// gitleaks reads only the directory it's given, so a commit from below the
// repo's top is scanned from the top.
func TestGuardCommitScansTheWholeRepoFromASubdirectory(t *testing.T) {
	t.Parallel()
	repo := gitRepo(t, testutil.Physical(t, t.TempDir()), "main")
	testutil.Put(t, repo, "config.js", leakToken)
	testutil.Mkdir(t, filepath.Join(repo, "sub"))
	testutil.Git(t, repo, "add", "config.js")
	for _, cmd := range []string{`cd sub && git commit -m "feat: add foo"`, `git -C sub commit -m "feat: add foo"`} {
		r := newSandbox(t).commit(repo, cmd)
		r.Want(t, 2)
		r.Has(t, "gitleaks flagged a secret")
	}
}

// What the command itself stages is in no index yet when the scan runs, so
// the scan reads a copy of the index with it staged. A file the command
// writes, removes, or unstages first is left as the index has it: its
// content on disk isn't what gets committed.
func TestGuardCommitScansWhatTheCommandStages(t *testing.T) {
	t.Parallel()
	const msg = ` && git commit -m "feat: add foo"`
	base := gitRepo(t, testutil.Physical(t, t.TempDir()), "main")
	testutil.Put(t, base, "tracked.js", "clean")
	testutil.Put(t, base, "sub/tracked.js", "clean")
	testutil.Put(t, base, ".gitignore", "ignored.js\n")
	testutil.Git(t, base, "add", "-A")
	testutil.GitID(t, base, "commit", "-qm", "base")
	testutil.Put(t, base, "clean.js", "clean")
	for _, c := range []struct {
		name, cmd string
		leak      string // the file holding leakToken, untracked unless it's tracked.js
		block     bool
	}{
		{"a named file", `git add config.js` + msg, "config.js", true},
		{"git stage", `git stage config.js` + msg, "config.js", true},
		{"-A", `git add -A` + msg, "config.js", true},
		{"-A from a subdirectory", `cd sub && git add -A` + msg, "config.js", true},
		{"-A after a cd to the top", `cd sub && cd "$(git rev-parse --show-toplevel)" && git add -A` + msg, "config.js", true},
		{"-A after a cd to where it is, the top", `cd "$(git rev-parse --show-toplevel)" && git add -A` + msg, "config.js", true},
		{"a dot after an unquoted cd to the top", `cd sub; cd $(git rev-parse --show-toplevel 2>/dev/null); git add .` + msg, "config.js", true},
		{"a dot after a cd to the top in backticks", "cd sub && cd `git rev-parse --show-toplevel` && git add ." + msg, "config.js", true},
		{"a dot after a cd to a folder from the top", `cd "$(git rev-parse --show-toplevel)/sub" && git add .` + msg, "sub/config.js", true},
		{"-C to the top on both calls", `git -C "$(git rev-parse --show-toplevel)" add -A && git -C "$(git rev-parse --show-toplevel)" commit -m "feat: add foo"`, "config.js", true},
		{"a dot", `git add .` + msg, "config.js", true},
		{"a dot in a subdirectory", `cd sub && git add .` + msg, "sub/config.js", true},
		{"a path out of a subdirectory", `cd sub && git add ../config.js` + msg, "config.js", true},
		{"-u", `git add -u` + msg, "tracked.js", true},
		{"-f on an ignored file", `git add -f ignored.js` + msg, "ignored.js", true},
		{"-C on both calls", `git -C . add config.js && git -C . commit -m "feat: add foo"`, "config.js", true},
		{"-c beside commit -am", `git -c user.name=t commit -am "feat: add foo"`, "tracked.js", true},
		{"commit -am", `git commit -am "feat: add foo"`, "tracked.js", true},
		{"commit --all", `git commit --all -m "feat: add foo"`, "tracked.js", true},
		{"a path before the message", `git commit tracked.js -m "feat: add foo"`, "tracked.js", true},
		{"a path after --", `git commit -m "feat: add foo" -- tracked.js`, "tracked.js", true},
		{"the second of two commits", `git add clean.js && git commit -m "feat: add foo" && git add config.js && git commit -m "feat: add bar"`, "config.js", true},
		{"a heredoc message", "git add config.js && git commit -m \"$(cat <<'EOF'\nfeat: add foo\nEOF\n)\"", "config.js", true},
		{"a new branch first", `git checkout -b feat && git add config.js` + msg, "config.js", true},
		{"another file written first", `echo hi > notes.md && git add -A` + msg, "config.js", true},
		{"output thrown away", `git add config.js > /dev/null 2>&1` + msg, "config.js", true},
		{"a path quoted in a variable", `F=config.js; git add "$F"` + msg, "config.js", true},

		{"the file changed only after the commit", `git add config.js` + msg + ` && echo done > config.js`, "config.js", true},
		{"a change the guard can't name after the commit", `git add config.js` + msg + ` && rm "$TMPFILE"`, "config.js", true},
		{".gitignore changed only after the add", `git add config.js && echo x >> .gitignore` + msg, "config.js", true},
		{"a git variable only named in the message", `git add config.js && git commit -m "docs: explain GIT_DIR"`, "config.js", true},
		{"unstaged before the add", `git reset -q && git add config.js` + msg, "config.js", true},
		{"unstaged by restore before the add", `git restore --staged . && git add config.js` + msg, "config.js", true},
		{"the stash only listed", `git stash list && git add config.js` + msg, "config.js", true},
		{"--all cut short", `git add --al` + msg, "config.js", true},
		{"-A beside --chmod's mode", `git add -A --chmod +x` + msg, "config.js", true},
		{"named by -N, then commit -am", `git add -N config.js && git commit -am "feat: add foo"`, "config.js", true},
		{"every file by -AN, then commit -am", `git add -A --intent-to-add && git commit -am "feat: add foo"`, "config.js", true},
		{"named by -N, then a commit of other files", `git add -N config.js && git add clean.js` + msg, "config.js", false},
		{"named by a dry -N, then commit -am", `git add -nN config.js; git commit -am "feat: add foo"`, "config.js", false},
		{"--update cut short", `git add --upd` + msg, "tracked.js", true},
		{"commit --all cut short", `git commit --al -m "feat: add foo"`, "tracked.js", true},
		{"a file written before an add naming others", `printf x > notes.txt && git add notes.txt config.js` + msg, "config.js", true},
		{"another path unstaged after the add", `git add -A && git reset tracked.js` + msg, "config.js", true},
		{"another path unstaged by restore", `git add -A && git restore --staged tracked.js` + msg, "config.js", true},
		{"a soft reset after the add", `git add -A && git reset --soft HEAD` + msg, "config.js", true},
		{"the file unstaged by an interactive restore", `git add -A && git restore --staged -p config.js` + msg, "config.js", true},
		{"the file unstaged by a reset that may not run", `git add -A && (false && git reset -q config.js); git commit -m "feat: add foo"`, "config.js", true},
		{"the files unstaged by a reset that may not run", `git add -A && (false && git reset -q); git commit -m "feat: add foo"`, "config.js", true},
		{"the files stashed by a stash that may not run", `git add -A && (false && git stash -q); git commit -m "feat: add foo"`, "config.js", true},
		{"a reset glob git would match more widely than the shell", `git add -A && git reset -q *.js` + msg, "sub/config.js", true},
		{"a first commit before the files change", `git add config.js && git commit -m "feat: add foo" && git stash && git commit --allow-empty -m "feat: add bar"`, "config.js", true},
		{"the files unstaged by an interactive reset", `git add -A && git reset -p` + msg, "config.js", true},
		{"paths unstaged from a file", `git add -A && git reset -q --pathspec-from-file=list` + msg, "config.js", true},
		{"a stash before the add that may not run", `(false && git stash -q); git add -A` + msg, "config.js", true},
		{"a file no one writes in an add the commit waits for", `make gen && git add gen.js config.js` + msg, "config.js", true},

		{"an exclude beside a file written first", `printf x > notes.txt && git add notes.txt . ':!config.js'` + msg, "config.js", false},
		{"an exclude by ^ beside a file written first", `printf x > notes.txt && git add notes.txt . ':^config.js'` + msg, "config.js", false},
		{"an exclude from the top beside a file written first", `printf x > notes.txt && git add notes.txt . ':/!config.js'` + msg, "config.js", false},
		{"an add git refuses", `git add config.js typo.js; git commit -m "feat: add foo"`, "config.js", false},
		{"everything unstaged by reset HEAD --", `git add -A && git reset -q HEAD --` + msg, "config.js", false},
		{"the file unstaged by reset HEAD -- file", `git add -A && git reset -q HEAD -- config.js` + msg, "config.js", false},
		{"the leak in a file it doesn't stage", `git add clean.js` + msg, "config.js", false},
		{"commit -am with the leak untracked", `git commit -am "feat: add foo"`, "config.js", false},
		{"a dry run", `git add -n config.js` + msg, "config.js", false},
		{"an interactive add", `git add -p config.js` + msg, "config.js", false},
		{"an add in the editor", `git add -e tracked.js` + msg, "tracked.js", false},
		{"an interactive commit", `git commit -p -m "feat: add foo" tracked.js`, "tracked.js", false},
		{"a path the guard can't expand", `git add -A "$DIR"` + msg, "config.js", false},
		{"a glob git would match more widely than the shell", `git add *.js` + msg, "sub/config.js", false},
		{"everything unstaged after the add", `git add -A && git reset -q` + msg, "config.js", false},
		{"unstaged again", `git add . && git reset config.js` + msg, "config.js", false},
		{"the tree reset first", `git reset --hard && git add -A` + msg, "tracked.js", false},
		{"restored first", `git restore tracked.js && git add -A` + msg, "tracked.js", false},
		{"edited in the loop that stages it", `for i in 1 2; do git add config.js; echo clean > config.js; done` + msg, "config.js", false},
		{"GIT_DIR set", `GIT_DIR=/x/.git git add config.js` + msg, "config.js", false},
		{"GIT_WORK_TREE exported", `export GIT_WORK_TREE=/x; git add config.js` + msg, "config.js", false},
		{"edited first", `sed -i '' 's/s3cret/x/' config.js && git add config.js` + msg, "config.js", false},
		{"edited by perl first", `perl -i -pe 's/s3cret/x/' config.js && git add config.js` + msg, "config.js", false},
		{"rewritten first", `echo clean > config.js && git add config.js` + msg, "config.js", false},
		{"edited first by a name the guard can't expand", `for f in *.js; do sed -i '' 's/s3cret/x/' "$f"; done; git add -A` + msg, "config.js", false},
		{"rewritten after a cd to the top", `cd sub && cd "$(git rev-parse --show-toplevel)" && echo clean > config.js && git add config.js` + msg, "config.js", false},
		{"the leak outside the folder a cd from the top names", `cd "$(git rev-parse --show-toplevel)/sub" && git add .` + msg, "config.js", false},
		{"removed first", `rm config.js && git add -A` + msg, "config.js", false},
		{"removed first by a glob", `rm *.js && git add -A` + msg, "config.js", false},
		{"its directory removed first", `rm -r sub && git add -A` + msg, "sub/config.js", false},
		{"moved out first", `mv config.js /tmp/ && git add -A` + msg, "config.js", false},
		{"ignored first", `echo config.js >> .gitignore && git add .` + msg, "config.js", false},
		{"staged after the commit", `git commit -m "feat: add foo"; git add config.js`, "config.js", false},
		{"staged in another repo", `git -C "` + gitRepo(t, testutil.Physical(t, t.TempDir()), "main") + `" add . && git commit -m "feat: add foo"`, "config.js", false},
		{"--git-dir on the add", `git --git-dir=/x/.git add config.js` + msg, "config.js", false},
		{"a missing file", `git add missing.js` + msg, "config.js", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			repo := copyRepo(t, base)
			testutil.Put(t, repo, c.leak, leakToken)
			index := testutil.Read(t, filepath.Join(repo, ".git", "index"))
			r := newSandbox(t).commit(repo, c.cmd)
			if got := strings.Contains(r.Output, "gitleaks flagged a secret"); got != c.block {
				t.Errorf("blocked = %v, want %v:\n%s", got, c.block, r.Output)
			}
			if testutil.Read(t, filepath.Join(repo, ".git", "index")) != index {
				t.Error("the scan touched the real index")
			}
		})
	}
}

// A path-limited reset to an older commit stages that commit's version.
func TestGuardCommitScansWhatAResetTakesFromATree(t *testing.T) {
	t.Parallel()
	for _, reset := range []string{`git reset -q HEAD~1 config.js`, `git reset -q HEAD~1 -- config.js`} {
		t.Run(reset, func(t *testing.T) {
			t.Parallel()
			repo := gitRepo(t, testutil.Physical(t, t.TempDir()), "main")
			for _, body := range []string{leakToken, "clean"} {
				testutil.Put(t, repo, "config.js", body)
				testutil.Git(t, repo, "add", "-A")
				testutil.GitID(t, repo, "commit", "-qm", body)
			}
			newSandbox(t).commit(repo, reset+` && git commit -m "feat: add foo"`).Has(t, "gitleaks flagged a secret")
		})
	}
}

// A secret staged and then cleaned on disk is still in the index, so it's
// carried by any commit that may run before an add replaces it.
func TestGuardCommitScansTheIndexEachCommitSees(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, cmd string
		block     bool
	}{
		{"a commit, then the add", `git commit -m "feat: add foo" && git add config.js && git commit -m "feat: add bar"`, true},
		{"an add of another file", `git add clean.js && git commit -m "feat: add foo"`, true},
		{"an add that may not run", `test -f missing && git add config.js; git commit -m "feat: add foo"`, true},
		{"an add in one branch of an if", `if test -f missing; then git add config.js; fi; git commit -m "feat: add foo"`, true},
		{"the clean file staged first", `git add config.js && git commit -m "feat: add foo"`, false},
		{"the clean file staged after a test that must pass", `test -f clean.js && git add config.js && git commit -m "feat: add foo"`, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			repo := gitRepo(t, testutil.Physical(t, t.TempDir()), "main")
			testutil.Put(t, repo, "clean.js", "clean")
			testutil.Put(t, repo, "config.js", leakToken)
			testutil.Git(t, repo, "add", "config.js")
			testutil.Put(t, repo, "config.js", "clean")
			r := newSandbox(t).commit(repo, c.cmd)
			if got := strings.Contains(r.Output, "gitleaks flagged a secret"); got != c.block {
				t.Errorf("blocked = %v, want %v:\n%s", got, c.block, r.Output)
			}
		})
	}
}

// A push in the same command sends the commit before the scan that reads all
// of it, so the prompt says so. A commit the first scan read adds nothing.
func TestGuardCommitWarnsWhenAPushOutrunsTheScan(t *testing.T) {
	t.Parallel()
	const warning = "when the commit is already on the remote"
	const send = ` && git commit -m x && git push`
	base := gitRepo(t, testutil.Physical(t, t.TempDir()), "feat")
	testutil.Put(t, base, "tracked.js", "clean")
	testutil.Put(t, base, "old.js", "clean")
	testutil.Git(t, base, "add", "-A")
	testutil.GitID(t, base, "commit", "-qm", "base")
	testutil.Put(t, base, "a.js", "clean")
	for _, c := range []struct {
		name, cmd string
		warns     bool
	}{
		{"a wildcard", `git add *.js` + send, true},
		{"a file the command writes", `echo x > new.js && git add new.js` + send, true},
		{"a written file a folder add covers", `echo x > sub/new.js; git add .` + send, true},
		{"a written file under git's own glob", `echo x > new.js; git add '*.js'` + send, true},
		{"a file a script makes, after a ;", `./gen.sh; git add out.js; git commit -m x; git push`, true},
		{"a file a script makes, after &&", `./gen.sh && git add out.js a.js` + send, true},
		{"an ignore file changed first", `echo x >> .gitignore && git add a.js` + send, true},
		{"an interactive add", `git add -p` + send, true},
		{"a list of paths", `git add --pathspec-from-file=list` + send, true},
		{"an interactive commit", `git commit -p -m x && git push`, true},
		{"a wildcard on the commit", `git commit -m x -- *.js && git push`, true},
		{"GIT_DIR set", `export GIT_DIR=.git; git add a.js` + send, true},
		{"a patch put in the index", `git apply --index p.diff` + send, true},
		{"a patch put only in the index", `git apply --cached p.diff` + send, true},
		{"a patch merged into the index", `git apply -3 p.diff` + send, true},
		{"a stash popped", `git stash pop` + send, true},
		{"a stash applied", `git stash apply --index` + send, true},
		{"a stash popped before an add", `git stash pop && git add a.js` + send, true},
		{"a file from a tree", `git checkout HEAD~1 -- old.js` + send, true},
		{"a file from a tree without a --", `git checkout HEAD old.js` + send, true},
		{"a file restored into the index from a tree", `git restore --source=HEAD~1 --staged old.js` + send, true},

		{"a patch put only on disk", `git apply p.diff` + send, false},
		{"a stash made", `git stash; git commit --allow-empty -m x && git push`, false},
		{"a branch checked out", `git checkout feat` + send, false},
		{"a branch made from another", `git checkout -B feat HEAD` + send, false},
		{"a file from the index", `git checkout -- old.js` + send, false},
		{"files from the index", `git checkout old.js tracked.js` + send, false},
		{"a patch after the commit", `git add a.js && git commit -m x && git apply --index p.diff && git push`, false},
		{"a named file", `git add a.js` + send, false},
		{"every file", `git add -A` + send, false},
		{"what's staged already", `git commit -m x && git push`, false},
		{"tracked files", `git commit -am x && git push`, false},
		{"a written file no add names", `echo x > notes.txt; git add a.js` + send, false},
		{"a file removed first", `rm old.js && git add -A` + send, false},
		{"a dry run", `git add -n *.js; git commit -m x && git push`, false},
		{"no push", `git add *.js && git commit -m x`, false},
		{"a push before the commit", `git push; git add *.js && git commit -m x`, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := newSandbox(t).commit(copyRepo(t, base), c.cmd)
			r.Want(t, 0)
			if got := strings.Contains(r.Output, warning); got != c.warns {
				t.Errorf("warned = %v, want %v:\n%s", got, c.warns, r.Output)
			}
		})
	}
}

// The warning joins the push's own prompt.
func TestBashGuardsWarnOfALateScanInOnePrompt(t *testing.T) {
	t.Parallel()
	repo := gitRepo(t, testutil.Physical(t, t.TempDir()), "feat")
	var out strings.Builder
	k := newSandbox(t)
	raw, err := json.Marshal(map[string]any{"tool_name": "Bash", "cwd": repo, "tool_input": map[string]any{"command": `git add *.js && git commit -m x && git push`}})
	if err != nil {
		t.Fatal(err)
	}
	h := &hook.Hook{Payload: hook.ParsePayload(raw), Paths: k.paths(), Stdout: &out, Stderr: &out, Home: k.home}
	hook.Run(h, hook.NamedCheck{Name: "guard-bash", Check: Check}, hook.NamedCheck{Name: "guard-commit", Check: CheckCommit})
	r := result{Output: out.String()}
	r.Has(t, "confirm the destination", "when the commit is already on the remote")
	if n := strings.Count(r.Output, `"permissionDecision":`); n != 1 {
		t.Errorf("%d prompts, want 1:\n%s", n, r.Output)
	}
}

func TestShown(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		text, subject string
		want          bool
	}{
		{"Commit as `fix: x`?", "fix: x", true},
		{"1. fix: x", "fix: x", true},
		{"- 1.2 release notes", "1.2 release notes", true},
		{"1.2 release notes", "1.2 release notes", true},
		{"> **fix: x**", "fix: x", true},
		{"1. fix: x, then the docs", "fix: x", false},
		{"wipe the cache", "wip", false},
	} {
		if got := shown(tc.text, tc.subject); got != tc.want {
			t.Errorf("shown(%q, %q) = %v, want %v", tc.text, tc.subject, got, tc.want)
		}
	}
}

// A commit in a throwaway repo needs no approval: git itself says the
// repo it commits to is under scratch or the temp dir, or the command
// git inits it first and only commits once that init worked. A command
// that could point git elsewhere (a GIT_ name, a wrapper, a redirect, a
// command beyond git, cd, mkdir, and set) still asks, as does a scratch
// dir with no repo of its own, where git finds the project's, and a repo
// whose hooks or config run a program.
func TestGuardCommitInAThrowawayRepoNeedsNoApproval(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	k.transcript = filepath.Join(t.TempDir(), "t.jsonl")
	testutil.AppendJSONL(t, k.transcript, testutil.UserPrompt("fix it"))
	scratch := filepath.Join(k.claude, "scratch")
	testutil.Mkdir(t, filepath.Join(scratch, "r"))
	testutil.Git(t, filepath.Join(scratch, "r"), "init", "-q")
	testutil.Git(t, filepath.Join(scratch, "r"), "config", "user.name", "t")
	testutil.Mkdir(t, filepath.Join(scratch, "plain"))
	project := testutil.Physical(t, t.TempDir())
	testutil.Git(t, project, "init", "-q")
	testutil.GitID(t, project, "commit", "-q", "--allow-empty", "-m", "x")
	testutil.Git(t, project, "worktree", "add", "-q", "--detach", filepath.Join(scratch, "wt"))
	// Repos whose own hooks or config run a program on commit.
	tpl := filepath.Join(scratch, "tpl")
	testutil.Write(t, filepath.Join(tpl, "hooks", "pre-commit"), "#!/bin/sh\n")
	testutil.Git(t, scratch, "init", "-q", "--template="+tpl, "templated")
	for name, key := range map[string]string{"hookspath": "core.hooksPath", "filtered": "filter.x.clean", "included": "include.path", "edited": "core.editor", "trailered": "trailer.x.cmd", "monitored": "core.fsmonitor"} {
		testutil.Mkdir(t, filepath.Join(scratch, name))
		testutil.Git(t, filepath.Join(scratch, name), "init", "-q")
		testutil.Git(t, filepath.Join(scratch, name), "config", key, filepath.Join(scratch, "x"))
	}
	testutil.Mkdir(t, filepath.Join(scratch, "worktreed"))
	testutil.Git(t, filepath.Join(scratch, "worktreed"), "init", "-q")
	testutil.Git(t, filepath.Join(scratch, "worktreed"), "config", "extensions.worktreeConfig", "true")
	// A scratch entry linked to a dir outside scratch with no repo yet.
	if err := os.Symlink(testutil.Physical(t, t.TempDir()), filepath.Join(scratch, "linked")); err != nil {
		t.Fatal(err)
	}
	for _, cmd := range []string{
		`git -C ~/.claude/scratch/r commit -m "fix: add sums"`,
		`cd ~/.claude/scratch/r && git commit -m "fix: add sums"`,
		`git -C ~/.claude/scratch/r add -A && git -C ~/.claude/scratch/r commit -q -m "fix: add sums" >/dev/null 2>&1`,
		`t=$(mktemp -d) && git -C "$t" init -q && git -C "$t" commit -q --allow-empty -m "fix: add sums"`,
		`set -e; t=$(mktemp -d); git -C "$t" init -q; git -C "$t" commit -q --allow-empty -m "fix: add sums"`,
		`git -C ~/.claude/scratch/new init -q && git -C ~/.claude/scratch/new commit --allow-empty -m "fix: add sums"`,
		`git -C ~/.claude/scratch/plain init -q -b main && git -C ~/.claude/scratch/plain commit --allow-empty -m "fix: add sums"`,
		// A cd into a dir not there yet stops the init when it fails.
		`mkdir -p ~/.claude/scratch/fresh && cd ~/.claude/scratch/fresh && git init -q && git commit -q --allow-empty -m "fix: add sums"`,
		`set -e; cd ~/.claude/scratch/fresh; git init -q; git commit -q --allow-empty -m "fix: add sums"`,
		`git --no-pager -C ~/.claude/scratch/r commit -m "fix: add sums"`,
		// A substitution's own segment between the init and the commit doesn't break the && chain.
		`git -C ~/.claude/scratch/new init -q && echo "$(echo hi)" && git -C ~/.claude/scratch/new commit --allow-empty -m "fix: add sums"`,
		// A subshell after && still runs only once the init worked.
		`git -C ~/.claude/scratch/new init -q && (git -C ~/.claude/scratch/new commit --allow-empty -m "fix: add sums")`,
	} {
		if r := k.commit("", cmd); asked(r) || sentBack(r) {
			t.Errorf("%s: held for approval:\n%s", cmd, r.Output)
		}
	}
	for _, cmd := range []string{
		`git commit -m "fix: add sums"`,
		`git -C ~/.claude/scratch/plain commit -m "fix: add sums"`,
		`git -C ~/.claude/scratch/wt commit -m "fix: add sums"`,
		`git -C ~/.claude/scratch/wt init -q && git -C ~/.claude/scratch/wt commit -m "fix: add sums"`,
		`git -C ~/.claude/scratch/new commit -m "fix: add sums"`,
		// A ; before a subshelled or backgrounded commit runs it after a failed init.
		`git -C ~/.claude/scratch/new init -q; (git -C ~/.claude/scratch/new commit --allow-empty -m "fix: add sums")`,
		`git -C ~/.claude/scratch/new init -q; git -C ~/.claude/scratch/new commit --allow-empty -m "fix: add sums" &`,
		`export "GIT"_DIR=` + project + `/.git; git -C ~/.claude/scratch/r commit -m "fix: add sums"`,
		`GIT_DIR=` + project + `/.git git -C ~/.claude/scratch/r commit -m "fix: add sums"`,
		`env GIT_DIR=` + project + `/.git git -C ~/.claude/scratch/r commit -m "fix: add sums"`,
		`git -C ~/.claude/scratch/r --git-dir=` + project + `/.git commit -m "fix: add sums"`,
		`git -C ~/.claude/scratch/r -c core.worktree=/x commit -m "fix: add sums"`,
		`git -C ~/.claude/scratch/r -C ../.. commit -m "fix: add sums"`,
		`mkdir -p ~/.claude/scratch/n && echo "gitdir: ` + project + `/.git" > ~/.claude/scratch/n/.git && git -C ~/.claude/scratch/n commit -m "fix: add sums"`,
		`git -C ~/.claude/scratch/new init -q --separate-git-dir=` + project + `/.git && git -C ~/.claude/scratch/new commit -m "fix: add sums"`,
		`t=$(mktemp -d) && git -C "$t" commit -m "fix: add sums"`,
		`t=$(mktemp -d); git -C "$t" init -q; git -C "$t" commit -m "fix: add sums"`,
		`set -e; t=$(mktemp -d); git -C "$t" init -q || true; git -C "$t" commit -m "fix: add sums"`,
		`git -C "$(kit scratch-dir)/r" commit -m "fix: add sums"`,
		`sudo git -C ~/.claude/scratch/r commit -m "fix: add sums"`,
		`eval 'cd /'; git -C ~/.claude/scratch/r commit -m "fix: add sums"`,
		`git -C ~/.claude/scratch/r commit -m "fix: add sums" && git commit -m "fix: add sums"`,
		`git -C ~/.claude/scratch/r diff --output=x && git -C ~/.claude/scratch/r commit -m "fix: add sums"`,
		`git -C ~/.claude/scratch/r log --output=x && git -C ~/.claude/scratch/r commit -m "fix: add sums"`,
		// init sub makes plain/sub/.git, so the commit from plain finds the
		// repo above it.
		`git -C ~/.claude/scratch/plain init sub && git -C ~/.claude/scratch/plain add -A && git -C ~/.claude/scratch/plain commit -m "fix: add sums"`,
		// A pipe's exit is its last call's: a failed init would let the
		// commit walk up to the project's repo.
		`git -C ~/.claude/scratch/plain init -q | true && git -C ~/.claude/scratch/plain commit -m "fix: add sums"`,
		`cd ~/.claude/scratch/plain && git init -q | : && git commit -m "fix: add sums"`,
		// ! turns a failed init into success, so the && runs the commit.
		`! git -C ~/.claude/scratch/plain init -q && git -C ~/.claude/scratch/plain commit -m "fix: add sums"`,
		`cd ~/.claude/scratch/plain && ! git init -q && git commit -m "fix: add sums"`,
		// A failed cd leaves the shell where it was, and init runs there.
		`cd ~/.claude/scratch/missing; git init -q && git add -A && git commit -m "fix: add sums"`,
		`cd ~/.claude/scratch/missing; cd sub && git init -q && git commit -m "fix: add sums"`,
		// A cd that may not run leaves git in the session's repo.
		`set -e; if cd /nonexistent; then cd ~/.claude/scratch/plain; fi; git init -q; git commit -m "fix: add sums"`,
		`set -e; if cd /nonexistent; then cd ~/.claude/scratch/r; fi; git commit -m "fix: add sums"`,
		`cd /nonexistent || cd ~/.claude/scratch/r; git commit -m "fix: add sums"`,
		`git -C ~/.claude/scratch/templated commit -m "fix: add sums"`,
		`git -C ~/.claude/scratch/hookspath commit -m "fix: add sums"`,
		`git -C ~/.claude/scratch/filtered commit -m "fix: add sums"`,
		`git -C ~/.claude/scratch/included commit -m "fix: add sums"`,
		`git -C ~/.claude/scratch/edited commit -m "fix: add sums"`,
		`git -C ~/.claude/scratch/trailered commit -m "fix: add sums"`,
		`git -C ~/.claude/scratch/monitored commit -m "fix: add sums"`,
		`git -C ~/.claude/scratch/worktreed commit -m "fix: add sums"`,
		// set +o errexit turns set -e off, so a failed init lets the commit run.
		`set -e; set +o errexit; git -C ~/.claude/scratch/plain init -q; git -C ~/.claude/scratch/plain commit -m "fix: add sums"`,
		`set -e; set -a; git -C ~/.claude/scratch/r commit -m "fix: add sums"`,
		`set -e; ! t=$(mktemp -d); git -C "$t" init -q; git -C "$t" commit -q --allow-empty -m "fix: add sums"`,
		`set -e; ! git -C ~/.claude/scratch/plain init -q; git -C ~/.claude/scratch/plain commit -m "fix: add sums"`,
		// init and commit land where the link points, outside scratch.
		`git -C ~/.claude/scratch/linked init -q && git -C ~/.claude/scratch/linked commit -m "fix: add sums"`,
		`cd ~/.claude/scratch/linked && git init -q && git commit -m "fix: add sums"`,
	} {
		if r := k.commit("", cmd); !sentBack(r) {
			t.Errorf("%s: not sent back:\n%s", cmd, r.Output)
		}
	}
}

// A throwaway commit may sit beside echo, printf, a variable pinned to its
// repo's path, a fresh mktemp -d HOME, and git's identity, but not beside
// anything that changes which git runs or where a cd lands.
func TestGuardCommitInAThrowawayRepoBesideSetup(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	k.transcript = filepath.Join(t.TempDir(), "t.jsonl")
	testutil.AppendJSONL(t, k.transcript, testutil.UserPrompt("fix it"))
	scratch := filepath.Join(k.claude, "scratch")
	testutil.Mkdir(t, filepath.Join(scratch, "r"))
	testutil.Git(t, filepath.Join(scratch, "r"), "init", "-q")
	// A HOME in scratch with its own ~/.claude/scratch/r repo.
	testutil.Mkdir(t, filepath.Join(scratch, "home3", ".claude", "scratch", "r"))
	testutil.Git(t, filepath.Join(scratch, "home3", ".claude", "scratch", "r"), "init", "-q")
	other := testutil.Physical(t, t.TempDir())
	// A scratch link into the repo's .git dir.
	if err := os.Symlink(filepath.Join(scratch, "r", ".git"), filepath.Join(scratch, "link")); err != nil {
		t.Fatal(err)
	}
	for cmd, back := range map[string]bool{
		// Only a fresh mktemp -d HOME holds no git config the guard hasn't seen.
		`V=SCR; export HOME="$V/home2"; cd "$V/r" && git add . && git commit -qm "fix: sub" && echo ok`: true,
		`export HOME=SCR/home3; git -C ~/.claude/scratch/r commit -qm "fix: sub"`:                       true,
		`export HOME=OTHER; git -C SCR/r commit -qm "fix: sub"`:                                         true,
		`set -e; t=$(mktemp -d); export HOME="$t"; git -C SCR/r commit -qm "fix: sub"`:                  false,
		`set -e; export HOME=$(mktemp -d); git -C SCR/r commit -qm "fix: sub"`:                          false,
		`set -e; t=$(mktemp -d); export HOME="$t"; git -C ~/.claude/scratch/r commit -qm "fix: sub"`:    true,
		// Bash expands ~ with the HOME set before it, not the session's.
		`export HOME=OTHER; git -C ~/.claude/scratch/r commit -qm "fix: sub"`:               true,
		`HOME=OTHER; cd ~/.claude/scratch/r && git commit -qm "fix: sub"`:                   true,
		`HOME=$X; git -C ~/.claude/scratch/r commit -qm "fix: sub"`:                         true,
		`export HOME=OTHER; git -C $HOME/.claude/scratch/r commit -qm "fix: sub"`:           true,
		`V=SCR/r; git -C $V add . && git -C $V commit -qm "fix: sub"`:                       false,
		`V=SCR/r; git -C $V commit -qm "fix: V"`:                                            false,
		`r=SCR/r; git -C "$r" commit -qm "fix: sub"`:                                        false,
		`export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@t; git -C SCR/r commit -qm "fix: sub"`: false,
		`GIT_COMMITTER_NAME=t git -C SCR/r commit -qm "fix: sub"`:                           false,
		`printf 'x\n'; git -C SCR/r commit -qm "fix: sub"`:                                  false,
		`PATH=SCR/bin; cd SCR/r && git add . && git commit -qm "fix: sub"`:                  true,
		`export PATH=SCR/bin:$PATH; git -C SCR/r commit -qm "fix: sub"`:                     true,
		`export LD_PRELOAD=SCR/x.so; git -C SCR/r commit -qm "fix: sub"`:                    true,
		`export "GIT_DIR=/x/.git"; git -C SCR/r commit -qm "fix: sub"`:                      true,
		`printf -vX x; git -C SCR/r commit -qm "fix: sub"`:                                  true,
		`V=SCR/r; V=/; git -C "$V" commit -qm "fix: sub"`:                                   true,
		// rm, cp, and > in scratch pass; none of them does on a .git dir.
		`rm -rf SCR/r/x && git -C SCR/r commit -qm "fix: sub"`:                                   false,
		`cp SCR/a SCR/r/b && git -C SCR/r add . && git -C SCR/r commit -qm "fix: sub"`:           false,
		`echo x > SCR/r/a.txt && git -C SCR/r add . && git -C SCR/r commit -qm "fix: sub"`:       false,
		`printf '#!/bin/sh\n' > SCR/r/.git/hooks/pre-commit; git -C SCR/r commit -qm "fix: sub"`: true,
		`cp SCR/hook SCR/r/.git/hooks/pre-commit && git -C SCR/r commit -qm "fix: sub"`:          true,
		`cp SCR/cfg SCR/r/.GIT/config && git -C SCR/r commit -qm "fix: sub"`:                     true,
		`rm SCR/r/.git/index && git -C SCR/r commit -qm "fix: sub"`:                              true,
		`r=SCR/r; echo x > "$r/.git/hooks/pre-commit"; git -C "$r" commit -qm "fix: sub"`:        true,
		`cd SCR/r/.git && echo x > hooks/pre-commit; git -C SCR/r commit -qm "fix: sub"`:         true,
		`echo x > SCR/link/hooks/pre-commit; git -C SCR/r commit -qm "fix: sub"`:                 true,
		`echo x > OTHER/a; git -C SCR/r commit -qm "fix: sub"`:                                   true,
		`cp -t SCR/r/.git/hooks SCR/hook; git -C SCR/r commit -qm "fix: sub"`:                    true,
		`cp --targ=SCR/r/.git/hooks SCR/hook SCR/x; git -C SCR/r commit -qm "fix: sub"`:          true,
		`cp -r SCR/payload/.git SCR/r/; git -C SCR/r commit -qm "fix: sub"`:                      true,
		`cp -R SCR/payload/.git/hooks SCR/r/.; git -C SCR/r commit -qm "fix: sub"`:               true,
		`cp -fp SCR/a SCR/r/b && git -C SCR/r add . && git -C SCR/r commit -qm "fix: sub"`:       false,
		`cp -fR SCR/a SCR/r/b && git -C SCR/r add . && git -C SCR/r commit -qm "fix: sub"`:       true,
		`cp SCR/payload/.GIT/hooks/pre-commit SCR/r/x && git -C SCR/r commit -qm "fix: sub"`:     true,
		`> SCR/r/.git/hooks/pre-commit; git -C SCR/r commit -qm "fix: sub"`:                      true,
	} {
		cmd = strings.ReplaceAll(strings.ReplaceAll(cmd, "SCR", scratch), "OTHER", other)
		if r := k.commit("", cmd); sentBack(r) != back || asked(r) {
			t.Errorf("want sent back %v: %s\n%s", back, cmd, r.Output)
		}
	}
}

// CDPATH sends cd r to another folder's r, though r is here.
func TestGuardCommitIsSentBackWhereCDPATHMovesTheCD(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	k.transcript = filepath.Join(t.TempDir(), "t.jsonl")
	testutil.AppendJSONL(t, k.transcript, testutil.UserPrompt("fix it"))
	scratch := filepath.Join(k.claude, "scratch")
	gitRepo(t, filepath.Join(scratch, "r"), "main")
	for prefix, back := range map[string]bool{"": false, "CDPATH=" + t.TempDir() + "; ": true} {
		if r := k.commit(scratch, prefix+`cd r && git commit -qm "fix: sub"`); sentBack(r) != back || asked(r) {
			t.Errorf("after %q: want sent back %v\n%s", prefix, back, r.Output)
		}
	}
}

// ScratchRule tells a subagent which calls and exports a throwaway commit
// may sit beside; each one it names passes, with a fresh mktemp HOME.
func TestScratchRuleNamesWhatPasses(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	k.transcript = filepath.Join(t.TempDir(), "t.jsonl")
	testutil.AppendJSONL(t, k.transcript, testutil.UserPrompt("fix it"))
	uses := map[string]string{":": ":", "cd": `cd "$t"`, "echo": "echo hi", "mkdir": `mkdir -p "$t/a"`,
		"mktemp": "u=$(mktemp -d)", "printf": `printf 'x\n'`, "set": "set -u", "true": "true",
		"rm": `rm -rf "$t/a"`, "cp": `echo x > "$t/a" && cp "$t/a" "$t/b"`,
		"git add": `git -C "$t" add -A`, "git commit": "true", "git init": "true"}
	calls, exports := ThrowawayAllowed()
	rule := ScratchRule()
	for _, name := range append(calls, exports...) {
		if !strings.Contains(rule, name) {
			t.Errorf("the rule doesn't name %s: %s", name, rule)
		}
		use, ok := uses[name]
		if !ok {
			use = "export " + name + "=t"
			if name == "HOME" {
				use = `export HOME="$t"`
			}
		}
		cmd := `set -e; t=$(mktemp -d); git -C "$t" init -q; ` + use + `; git -C "$t" commit -q --allow-empty -m "fix: add sums"`
		if r := k.commit("", cmd); asked(r) || sentBack(r) {
			t.Errorf("%s: the rule says it passes, but it was held:\n%s", cmd, r.Output)
		}
	}
}

// The secret scan reads the repo the commit lands in, ~ expanded with the
// HOME the command sets, and skips a dir the command has yet to make
// without a word.
func TestGuardCommitScansTheRepoUnderTheHomeItSets(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	home := filepath.Join(k.claude, "scratch", "home3")
	repo := filepath.Join(home, ".claude", "scratch", "r")
	testutil.Mkdir(t, repo)
	testutil.Git(t, repo, "init", "-q")
	stubGitleaks(t, repo, "exit 1")
	k.commit("", "export HOME="+home+`; git -C ~/.claude/scratch/r commit -qm "fix: sub"`).Want(t, 2)
	cmd := `git -C ~/.claude/scratch/new init -q && git -C ~/.claude/scratch/new commit --allow-empty -m "fix: add sums"`
	if r := k.commit("", cmd); strings.Contains(r.Output, "skipping scan") {
		t.Errorf("a dir the command makes printed a notice:\n%s", r.Output)
	}
}

// A bare yes answers the reply before it: when that reply's last line asks
// to commit, the yes is the request. A yes to another question, or a no,
// isn't.
func TestGuardCommitTakesABareYesToACommitQuestion(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	commit := func(reply, prompt string) result {
		t.Helper()
		k.transcript = filepath.Join(t.TempDir(), "t.jsonl")
		testutil.AppendJSONL(t, k.transcript, testutil.UserPrompt("fix it"), testutil.AssistantText(reply), testutil.UserPrompt(prompt))
		return k.commit("", `git commit -m "fix: add sums"`)
	}
	for _, tc := range []struct{ reply, prompt string }{
		{"Step 16 is done.\n\nCommit step 16?", "yes"},
		{"Both are ready.\n\nCommit both?", "ok"},
		{"Commit it?", "Go ahead."},
		{"Step 1 is ready.\n\nShould I commit step 1?", "yes"},
		{"Shall I commit it?", "ok"},
		{"Can I commit both?", "yes"},
		{"Want me to commit step 5?", "sure"},
		{"Fixed.\n\nTests, vet, and lint agree. Should I commit it?", "Yes."},
		// Longer than the 4 MB tail, so only the whole transcript holds it.
		{strings.Repeat("x", 5<<20) + "\n\nCommit step 3?", "yes"},
	} {
		if r := commit(tc.reply, tc.prompt); asked(r) || sentBack(r) {
			t.Errorf("%q to %q was held:\n%s", tc.prompt, tc.reply, r.Output)
		}
	}
	for _, tc := range []struct{ reply, prompt string }{
		{"Step 16 is done.\n\nStart step 17?", "yes"},
		{"Should a bare yes count as commit approval?", "yes"},
		{"Commit both?", "no"},
		{"Commit both?\n\nOr should I wait for the tests?", "yes"},
		{"Commit step 4, or run the full gate first?", "yes"},
		// A yes may answer the question before it on the line.
		{"Should I wait for CI? Commit it?", "yes"},
		{"Should I commit step 1, or run the gate first?", "yes"},
		{"Should I push, then commit?", "yes"},
	} {
		if r := commit(tc.reply, tc.prompt); !sentBack(r) {
			t.Errorf("%q to %q wasn't sent back", tc.prompt, tc.reply)
		}
	}
}

// An AskUserQuestion answer is the request, once, when the harness's own
// record of it holds an offered label or typed text that asks for a commit
// now, as a prompt would. A commit that ran since spent it; one that failed
// didn't. The question text, which Claude wrote, never counts.
func TestGuardCommitTakesAPickedCommitOption(t *testing.T) {
	t.Parallel()
	k := newSandbox(t)
	const question = "Step 26 is ready. Commit it?"
	labels := []string{"Commit (Recommended)", "Commit, then step 26", "Commit after I review the diff", "Yes, commit it", "Push", "Don't commit yet"}
	askAs := func(id, q string, multi bool) map[string]any {
		var options []any
		for _, l := range labels {
			options = append(options, map[string]any{"label": l})
		}
		return testutil.ToolUse(id, "AskUserQuestion", map[string]any{"questions": []any{map[string]any{"question": q, "multiSelect": multi, "options": options}}})
	}
	ask := func(q string) map[string]any { return askAs("q1", q, false) }
	answered := func(id, q, pick string) map[string]any {
		r := testutil.ToolResult(id, `Your questions have been answered: "`+q+`"="`+pick+`". You can now continue with these answers in mind.`)
		r["toolUseResult"] = map[string]any{"answers": map[string]any{q: pick}}
		return r
	}
	failed := func(id, text string) map[string]any {
		r := testutil.ToolResult(id, text)
		r["message"].(map[string]any)["content"].([]any)[0].(map[string]any)["is_error"] = true
		return r
	}
	bash := func(id, cmd string) map[string]any {
		return testutil.ToolUse(id, "Bash", map[string]any{"command": cmd})
	}
	commitWith := func(cmd string, entries ...map[string]any) result {
		t.Helper()
		k.transcript = filepath.Join(t.TempDir(), "t.jsonl")
		lines := []any{testutil.UserPrompt("Continue.")}
		for _, e := range entries {
			lines = append(lines, e)
		}
		testutil.AppendJSONL(t, k.transcript, lines...)
		return k.commit("", cmd)
	}
	const one = `git commit -m "fix: add sums"`
	picked := []map[string]any{ask(question), answered("q1", question, "Commit (Recommended)")}
	then := func(more ...map[string]any) []map[string]any { return append(slices.Clone(picked), more...) }
	filler := testutil.AssistantText(strings.Repeat("x", 1<<20))
	for name, entries := range map[string][]map[string]any{
		"Commit (Recommended)":           picked,
		"Commit, then step 26":           {ask(question), answered("q1", question, "Commit, then step 26")},
		"Yes, commit it":                 {ask(question), answered("q1", question, "Yes, commit it")},
		"a typed commit request":         {ask(question), answered("q1", question, "yes, commit it")},
		"a multi-select with Commit":     {askAs("q1", question, true), answered("q1", question, "Commit (Recommended), Push")},
		"a git add after a pick":         then(bash("b1", "git add a.txt"), testutil.ToolResult("b1", "")),
		"a git log naming commit":        then(bash("b1", "git log --oneline --grep commit"), testutil.ToolResult("b1", "")),
		"a retry after a failed commit":  then(bash("b1", `git commit -m "fix: add sums"`), failed("b1", "lint failed")),
		"a pick past the tail window":    then(filler, filler, filler, filler, filler),
		"its own call in the transcript": then(bash("b1", one)),
		"a label that defers":            {ask(question), answered("q1", question, "Commit after I review the diff")},
	} {
		if r := commitWith(one, entries...); asked(r) || sentBack(r) {
			t.Errorf("%s was held:\n%s", name, r.Output)
		}
	}
	forged := `Fix the docs? "="Commit`
	for name, c := range map[string]struct {
		cmd     string
		entries []map[string]any
	}{
		"Don't commit yet":                    {one, []map[string]any{ask(question), answered("q1", question, "Don't commit yet")}},
		"typed text naming no commit":         {one, []map[string]any{ask(question), answered("q1", question, "Commit messages are fine, wait")}},
		"a multi-select without Commit":       {one, []map[string]any{askAs("q1", question, true), answered("q1", question, "Push, Don't commit yet")}},
		"a question holding a pick":           {one, []map[string]any{ask(forged), answered("q1", forged, "Don't commit yet")}},
		"a pick with no record":               {one, []map[string]any{ask(question), testutil.ToolResult("q1", `Your questions have been answered: "`+question+`"="Commit (Recommended)".`)}},
		"another tool's result":               {one, []map[string]any{testutil.ToolUse("x1", "Read", map[string]any{}), answered("x1", question, "Commit (Recommended)")}},
		"a later question rejected":           {one, then(askAs("q2", "Push too?", false), failed("q2", "stop, don't commit yet"))},
		"a commit since the pick":             {one, then(bash("b1", `git commit -m "fix: other"`), testutil.ToolResult("b1", ""))},
		"two commits on one pick":             {`git commit -m "fix: a" && git commit -m "fix: b"`, picked},
		"a sibling commit with no result yet": {one, then(bash("b1", `git -C sub commit -m "fix: other"`), bash("b2", one))},
		"a refusal typed into a multi-select": {one, []map[string]any{askAs("q1", question, true), answered("q1", question, "Don't, under any circumstances, commit this")}},
	} {
		if r := commitWith(c.cmd, c.entries...); !sentBack(r) {
			t.Errorf("%s wasn't sent back", name)
		}
	}
}

// A "." in a name before the commit word ends no sentence: the guard
// recovers a panic as an approval, so one would let any commit through.
func TestAsksForCommitReadsANameBeforeTheCommit(t *testing.T) {
	if !asksForCommit("Tests in Main.Go pass, commit it") {
		t.Error("a request after a dotted name read as none")
	}
}

// "First" opening a clause orders the steps; before a commit with no
// object it still names one.
func TestAsksForCommitReadsAnOrderingAdverb(t *testing.T) {
	for prompt, want := range map[string]bool{
		"Okay, do it. First commit the changes.": true,
		"First commit it, then push":             true,
		"Next commit everything":                 true,
		"First commit was wrong":                 false,
		"review the first commit":                false,
		"the next commit should split it":        false,
	} {
		if got := asksForCommit(prompt); got != want {
			t.Errorf("asksForCommit(%q) = %v, want %v", prompt, got, want)
		}
	}
}

// commitMsgBudget stays inside bash-dispatch's hooks.json timeout, which
// gitleaks shares.
func TestCommitMsgBudgetFitsBashDispatch(t *testing.T) {
	t.Parallel()
	limit, ok := testutil.HookTimeouts(t, filepath.Join("..", "..", "..", "hooks", "hooks.json"))["bash-dispatch"]
	if !ok || commitMsgBudget >= limit {
		t.Errorf("commitMsgBudget %v doesn't fit bash-dispatch's timeout %v", commitMsgBudget, limit)
	}
}
