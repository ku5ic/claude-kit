# Practices

## `git log --oneline -20` before the first commit message

`info`. Kit choice. Read `git log --oneline -20` and match its style before assuming Conventional Commits, per `skills/kit-rules/reference/workflow.md` section 1.

## `git absorb`

`info`. Kit choice. For already-staged hunks, `git absorb` (`skills/kit-rules/reference/tooling.md`), not a hand-written `rebase -i` todo.

## `git check-ignore -v <path>`

`info`. Kit choice. A file ignored for no visible reason is traced with `git check-ignore -v`, which names the matching rule with its file and line, not by reading `.gitignore` files by hand.
