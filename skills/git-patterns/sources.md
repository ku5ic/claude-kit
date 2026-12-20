# git-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Git release notes: https://github.com/git/git/tree/master/Documentation/RelNotes
- Planned 3.0 changes: https://github.com/git/git/blob/master/Documentation/BreakingChanges.adoc
- Git reference: https://git-scm.com/docs
- Conventional Commits: https://www.conventionalcommits.org/en/v1.0.0/
- Removing sensitive data: https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/removing-sensitive-data-from-a-repository

### Version notes

Checked: 2026-12-20 against https://github.com/git/git/tags, https://github.com/git/git/blob/master/Documentation/BreakingChanges.adoc, and https://www.conventionalcommits.org/en/v1.0.0/

- git 2.56.0 (2026-09-28), 2.56.1 (2026-10-26). 2.56.1 fixes six CVEs. `v2.98.0-rc2` is tagged (2026-12-14) with no final release, and its notes call 2.98 the antepenultimate release before 3.0; 3.0 has no date. Conventional Commits 1.0.0, unchanged.
- 2026-12-02: rewritten to the pattern skill standard. `conventional-commits.md`, `history.md`, and `tools.md` went into the standard files. Cut: repeated merges of `main` into a feature branch, which Pro Git leaves to the team ("it's up to you to decide").

### Claims

- 2.56.0 and 2.56.1 dates, the 2.98.0-rc2 tag: https://github.com/git/git/tags, https://github.com/git/git/blob/master/Documentation/RelNotes/2.98.0.adoc
- Conventional Commits 1.0.0: https://www.conventionalcommits.org/en/v1.0.0/

## reference/upgrades.md

### Claims

- The 3.0 rows (default branch, SHA-256, reftable, `safe.bareRepository`, `whatchanged` and `git log --raw`, `pack-redundant` and `--i-still-use-this`, grafts and `git replace`, `name-rev --annotate-stdin`, `core.commentString=auto`, `.git/branches/` and `.git/remotes/`, `core.preferSymlinkRefs`): https://github.com/git/git/blob/master/Documentation/BreakingChanges.adoc
- 2.56.1 and its backports: https://github.com/git/git/blob/master/Documentation/RelNotes/2.56.1.adoc, https://github.com/git/git/blob/master/Documentation/RelNotes/2.50.2.adoc
- `--show-object-format`: https://git-scm.com/docs/git-rev-parse; `--object-format`: https://git-scm.com/docs/git-init
- `core.commentChar=auto` deprecated in 2.52: https://github.com/git/git/blob/master/Documentation/RelNotes/2.52.0.adoc
- Help exits 0, and the non-unique remote-tracking guess errors, in 2.56: https://github.com/git/git/blob/master/Documentation/RelNotes/2.56.0.adoc
- `checkout.defaultRemote`: https://git-scm.com/docs/git-switch
- `git config` mode options and `--heads` deprecated in 2.46: https://github.com/git/git/blob/master/Documentation/RelNotes/2.46.0.adoc, https://git-scm.com/docs/git-config (Deprecated modes), https://git-scm.com/docs/git-show-ref
- `checkout -B` and other worktrees in 2.44: https://github.com/git/git/blob/master/Documentation/RelNotes/2.44.0.adoc

## reference/anti-patterns.md

### Claims

- `--force` loses history, and overwrites other refs under `matching`: https://git-scm.com/docs/git-push ("a method reserved for a case where you do mean to lose history"); downstream repair: https://git-scm.com/docs/git-rebase (Recovering from upstream rebase), https://git-scm.com/book/en/v2/Git-Branching-Rebasing
- A bare `--force-with-lease` and a background fetch: https://git-scm.com/docs/git-push ("interacts very badly with anything that implicitly runs")
- `--committer-date-is-author-date`: https://git-scm.com/docs/git-rebase ("You should consider if you really need to use this option"), https://github.com/git/git/blob/master/Documentation/RelNotes/2.53.0.adoc
- `filter-branch`: https://git-scm.com/docs/git-filter-branch ("its use is not recommended")
- Rebase drops merge commits: https://git-scm.com/docs/git-rebase ("will simply drop merge commits from the todo list")
- `rebase.missingCommitsCheck` and `drop`: https://git-scm.com/docs/git-rebase, https://git-scm.com/docs/git-config
- A committed secret, rotation first, rebase not merge: https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/removing-sensitive-data-from-a-repository; a deleted secret stays in history and `gitleaks git` reads every commit: https://github.com/gitleaks/gitleaks
- `git add .`, `git commit -a`, and `.gitignore`: the GitHub page above; `-a` skips new files: https://git-scm.com/docs/git-commit ("new files you have not told Git about are not affected")
- `--no-verify`: https://git-scm.com/docs/git-commit ("Bypass the pre-commit and commit-msg hooks"), https://git-scm.com/docs/git-push
- `reset --hard`, `--soft`, `--keep`, `--merge`: https://git-scm.com/docs/git-reset ("may overwrite untracked files")
- `--discard-changes` and `restore`: https://git-scm.com/docs/git-switch ("This is used to throw away local changes"), https://git-scm.com/docs/git-restore ("it will be removed to match the source")
- `stash -u`, unrecoverable drops: https://git-scm.com/docs/git-stash ("they cannot be recovered through the normal safety mechanisms")
- `--follow` single file: https://git-scm.com/docs/git-log ("works only for a single file")
- Merge diffs and `-S`, history simplification and `--full-history`: https://git-scm.com/docs/git-log ("merge commits will not show a diff")
- Rename detection and `-M<n>%`: https://git-scm.com/docs/diff-options ("The default similarity index is 50%")

## reference/practices.md

### Claims

- Match the project's style: `skills/kit-rules/reference/workflow.md` section 1
- Message shape, types and bumps, breaking changes: https://www.conventionalcommits.org/en/v1.0.0/
- commitlint rules: https://commitlint.js.org/reference/rules.html, https://github.com/conventional-changelog/commitlint/tree/master/@commitlint/config-conventional
- Subject line: https://git-scm.com/docs/git-commit (Discussion, "no more than 50 characters")
- `--fixup` and `--autosquash`: https://git-scm.com/docs/git-rebase; `git absorb`: `skills/kit-rules/reference/tooling.md`
- `-x` and untested intermediate steps: https://git-scm.com/docs/git-rebase
- `--force-if-includes`, `push.useForceIfIncludes`: https://git-scm.com/docs/git-push
- Reflog and its expiry: https://git-scm.com/docs/git-reflog ("gc.reflogExpire")
- Bisect exit codes and `--first-parent`: https://git-scm.com/docs/git-bisect ("Any other exit code will abort the bisect process")
- Worktrees: https://git-scm.com/docs/git-worktree
- `check-ignore -v` over reading `.gitignore` by hand: kit choice, set in 909e23e9; what it prints: https://git-scm.com/docs/git-check-ignore

## reference/tooling.md

### Claims

- commitlint 21.3.0 (2026-11-28) and the config-conventional rules and ignores: https://github.com/conventional-changelog/commitlint/releases, https://commitlint.js.org/reference/configuration.html; where it runs: https://commitlint.js.org/guides/local-setup.html, https://commitlint.js.org/guides/ci-setup.html
- gitleaks 8.30.1 (2026-03-21), its default rules and `--staged`: https://github.com/gitleaks/gitleaks/releases, https://github.com/gitleaks/gitleaks/blob/master/cmd/git.go
- Non-fast-forward refusal, `rebase.missingCommitsCheck`, `push.useForceIfIncludes`: https://git-scm.com/docs/git-push, https://git-scm.com/docs/git-config
