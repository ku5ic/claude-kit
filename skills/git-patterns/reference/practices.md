# Practices

Contents: commit messages (the project's style, Conventional Commits shape, version bumps, breaking changes, the subject line), history editing (fixups, `git absorb`, a test per commit, force-pushing your own branch), and recovery and inspection (reflog, bisect, worktrees, ignore rules).

## `git log --oneline -20` before the first commit message

`info`. Kit choice. Read `git log --oneline -20` and match its style before assuming Conventional Commits, per `skills/kit-rules/reference/workflow.md` section 1.

## `<type>[optional scope]: <description>`

`info`. A Conventional Commits message is a type, an optional scope in parentheses, an optional `!`, then a colon, a space, and the description. An optional body and optional footers follow, each after one blank line.

Enforced by: commitlint `type-empty`, `subject-empty`, and `header-trim` in `@commitlint/config-conventional`, on by default.

## `feat:`, `fix:`, and the other types

`info`. `feat` bumps MINOR and `fix` bumps PATCH. Every other type (`build`, `chore`, `ci`, `docs`, `style`, `refactor`, `perf`, `test`) bumps nothing unless it carries a breaking change.

Enforced by: commitlint `type-enum`, on by default.

## `feat!:` or a `BREAKING CHANGE:` footer

`info`. A breaking change takes `!` immediately before the colon, or a footer that starts with uppercase `BREAKING CHANGE:` (`BREAKING-CHANGE:` is a synonym). Either bumps MAJOR.

## `git commit -m "<subject>"`

`info`. git's docs advise a summary line of no more than 50 characters, then a blank line, then the body; git treats the text up to the first blank line as the title.

## `git commit --fixup=<commit>`

`info`. Fixups for earlier commits go in as `--fixup` or `--squash` commits, folded by `git rebase -i --autosquash`, which git's docs recommend.

## `git absorb`

`info`. Kit choice. For already-staged hunks, `git absorb` (`skills/kit-rules/reference/tooling.md`), not a hand-written `rebase -i` todo.

## `git rebase -x 'make test'`

`info`. Reordering or editing commits leaves untested intermediate states. `-x` (an `exec` line after each commit) runs the command on each, and a failure stops the rebase.

## `git push --force-with-lease --force-if-includes`

`info`. Force-push your own remote branch with both. `--force-if-includes` refuses the push when the remote tip isn't in your branch's reflog, closing the background-fetch gap; `push.useForceIfIncludes` turns it on for every push.

## `git reflog`

`info`. Commits lost after a bad rebase or reset are in the reflog: find the entry, then branch off `HEAD@{n}`. Entries expire, after 90 days by default and after 30 for commits no longer reachable.

## `git bisect run <cmd>`

`info`. Exit 0 marks the commit good, 1 to 127 except 125 bad, and 125 skips an untestable commit. Any other exit, such as a crash's 128 or above, aborts the bisect. `--first-parent` blames the merge rather than a broken commit inside a merged branch.

## `git worktree add <dir> <branch>`

`info`. Review a branch while another is mid-edit in a second worktree. Delete it with `git worktree remove`, not `rm`.

## `git check-ignore -v <path>`

`info`. Kit choice. A file ignored for no visible reason is traced with `git check-ignore -v`, which names the matching rule with its file and line, not by reading `.gitignore` files by hand.
