---
name: git-patterns
description: Git patterns for Conventional Commits, rebase, reflog recovery, bisect, worktrees, and stash. Load before any commit, rebase, or other git operation, however small.
---

# Git Patterns

Review checklist and the git behaviors that are easy to get wrong. Command syntax is in the man pages.

## Reference files

Loading this skill isn't enough. Before your next edit, read the file of every row that matches it. The rules live in those files, and this one only points at them.

| Before                                                                                      | Read                                                                   |
| ------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------- |
| Writing a commit message or picking its type                                                | [reference/conventional-commits.md](reference/conventional-commits.md) |
| Recovering lost commits, bisecting, or picking a tool for a rebase, worktree, or force push | [reference/tools.md](reference/tools.md)                               |
| Reading or counting history across a rename                                                 | [reference/history.md](reference/history.md)                           |
| Any commit, rebase, push, or reset                                                          | [reference/anti-patterns.md](reference/anti-patterns.md)               |
