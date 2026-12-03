# Anti-patterns

Severity rubric: `skills/report-format`.

Contents: rewriting and pushing (`--force`, a bare `--force-with-lease`, `--committer-date-is-author-date`, `filter-branch`, merges in a rebase, a deleted todo line), secrets (a committed secret, catch-all adds, `.gitignore`), discarding work (`--no-verify`, `reset --hard`, `--discard-changes` and `restore`, `stash`), and reading history (`--follow` and rename detection, merge diffs, simplified history).

## `git push --force` to a shared branch, after a rebase or `--amend`

`failure`. A forced non-fast-forward push loses the remote's history, and everyone who based work on it has to repair theirs. Follow `skills/kit-rules/reference/workflow.md` section 1. With `push.default=matching` or several push refspecs, `--force` also overwrites refs other than the current branch.

## A bare `git push --force-with-lease` while something fetches in the background

`warning`. A lease with no expected value checks against the remote-tracking ref, which a background `git fetch` updates, so it overwrites work you never saw. Add `--force-if-includes`, as in practices.md.

## `git rebase --committer-date-is-author-date`

`warning`. Git's history walking assumes committer dates never decrease, and Git 2.53 updated the docs to discourage the option.

## `git filter-branch`

`warning`. Its docs say its pitfalls mangle history silently and its use is not recommended. Use `git filter-repo`.

## `git rebase` over a branch with merge commits

`warning`. A rebase drops merge commits by default and linearizes the branch, losing any conflict resolution made in them. Pass `--rebase-merges` to keep them, and re-apply their resolutions by hand.

## A line deleted from a `rebase -i` todo list

`warning`. `rebase.missingCommitsCheck` defaults to `ignore`, so the commit is dropped without a word. Use the `drop` command, and set the check to `error` as in tooling.md.

## `.env` or a private key in a commit

`failure`. Revoke or rotate it first. A later commit that deletes it leaves it in every earlier commit. A history rewrite comes after rotation, only for data that can't be rotated, and collaborators then rebase rather than merge, or one merge brings it back.

Enforced by: `gitleaks` default rules, on by default once a hook or CI step runs it.

## `git add .` or `git commit -a`

`warning`. A catch-all add stages secret files the moment they appear; GitHub's docs say to avoid both. `-a` also skips new files, so a commit can miss one. Stage paths by name.

## A repo with no `.gitignore` entry for its secret files

`info`. Add patterns such as `.env` and `*.key` to `.gitignore`, as GitHub's docs advise.

## `git commit --no-verify` or `git push --no-verify`

`warning`. It skips the `pre-commit` and `commit-msg` hooks, or `pre-push`, so local commitlint and gitleaks checks don't run. Use it only when you know which hook blocks you and why skipping it is safe this once.

## `git reset --hard` as a routine undo

`warning`. It overwrites uncommitted changes and may overwrite untracked files. Use `git reset --soft HEAD~1`, which keeps the index, or `--keep`. After a merge in a dirty tree, `git reset --merge ORIG_HEAD` keeps local changes that `--hard` would discard.

## `git switch --discard-changes` or `git restore <path>`

`warning`. Both throw away local changes, and `git restore` removes a tracked file the restore source doesn't have. Stash or commit first.

## `git stash` before switching, with new untracked files

`warning`. A plain stash leaves untracked files behind; `-u` stashes them. A dropped or cleared stash entry can't be recovered through git's normal safety mechanisms, only by hunting unreachable commits with `git fsck`.

## `git log --follow` on a folder, or a count across a path

`warning`. `--follow` works only for a single file, so a folder's history, or a count across a path, stops at a rename. Say so when the folder was renamed in the window.

## `git log --follow` across a rename that also rewrote the file

`info`. Rename detection defaults to 50% similarity, so a file renamed and more than half rewritten in one commit reads as a delete and an add, and the history stops there. `-M<n>%` lowers the threshold; `-M100%` finds exact renames only, and `--no-renames` turns detection off.

## `git log -p` or `-S` across merge commits

`info`. Unless a `--diff-merges` variant is given, merge commits show no diff and don't match search options such as `-S`, so a change made in a merge is invisible.

## `git log -- <path>` to find every commit that touched a file

`info`. History simplification follows one parent at each merge, so a commit that changed the file can be missing. Add `--full-history`.
