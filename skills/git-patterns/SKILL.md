---
name: git-patterns
description: Git patterns for Conventional Commits, rebase, reflog recovery, bisect, worktrees, and stash. Load before any commit, rebase, or other git operation, however small.
---

# Git Patterns

Default assumption: Git 2.56.1 and Conventional Commits 1.0.0, per the Git release notes and the Conventional Commits specification.

A row applies when `git --version` is at least its version. A 3.0 row is scheduled and applies once 3.0 ships.

## Reference files

Loading this skill isn't enough. Before your next edit, read every file in each row that matches it. The rules live in those files, and this one only points at them.

| Before | Read |
| --- | --- |
| Any commit, rebase, push, reset, stash, or history rewrite, reading history across a path, recovering lost commits, bisecting, using a worktree, or finding the ignore rule for a path | [reference/anti-patterns.md](reference/anti-patterns.md), [reference/practices.md](reference/practices.md) |
| Upgrading git, or scripting a git command | [reference/upgrades.md](reference/upgrades.md) |
| Configuring commitlint, gitleaks, or git's own safety settings | [reference/tooling.md](reference/tooling.md) |
