# Reach for these

| Situation                                | Tool                                                                                   |
| ---------------------------------------- | -------------------------------------------------------------------------------------- |
| Commits lost after a bad rebase or reset | `git reflog`, then branch off `HEAD@{n}`                                               |
| Each commit in a series must build       | `exec` lines in the `rebase -i` todo, such as `exec make test`                         |
| Hunting the commit that broke something  | `git bisect run <cmd>`; exit 0 means good, 125 means skip                              |
| Reviewing a branch mid-edit on another   | `git worktree add <dir> <branch>`                                                      |
| Fixups for already-staged hunks          | `git absorb` (`skills/kit-rules/reference/tooling.md`), not a hand-written `rebase -i` |
| A file is ignored and you can't see why  | `git check-ignore -v <path>`, which names the rule and its source line                 |
| Force-pushing your own remote branch     | `git push --force-with-lease --force-if-includes`                                      |
