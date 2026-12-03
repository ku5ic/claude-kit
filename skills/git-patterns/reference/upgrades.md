# Upgrades

| Since | Change                                                                                                           | Do instead                                                                                     |
| ----- | ---------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| 3.0   | Scheduled: a new repository's default branch is `main`, not `master`                                             | Set `init.defaultBranch`, and don't hardcode `master` in scripts                               |
| 3.0   | Scheduled: a new repository's default hash is SHA-256, not SHA-1                                                 | `git rev-parse --show-object-format` before assuming the hash; `git init --object-format=sha1` |
| 3.0   | Scheduled: a new repository stores refs in `reftable`, not `files`                                               | Read refs with `git for-each-ref` or `git rev-parse`, never from files under `.git/refs`       |
| 3.0   | Scheduled: `safe.bareRepository` defaults to `explicit`, not `all`                                               | Name a bare repository with `--git-dir` or `GIT_DIR`                                           |
| 3.0   | Scheduled: `git whatchanged` and `git pack-redundant` are removed; both already die without `--i-still-use-this` | `git log --raw` for `whatchanged`; drop `pack-redundant` from scripts                          |
| 3.0   | Scheduled: grafts are removed                                                                                    | `git replace`                                                                                  |
| 3.0   | Scheduled: `git name-rev --stdin` is removed                                                                     | `git name-rev --annotate-stdin`                                                                |
| 3.0   | Scheduled: `core.commentString=auto` is removed; 2.52 deprecated `core.commentChar=auto`                         | An explicit comment character                                                                  |
| 2.56  | `-h` and `--help` exit 0, not 129                                                                                | Don't test for 129 after a help request                                                        |
| 2.56  | `git checkout` and `git worktree add` error when the remote-tracking branch they guess from a name isn't unique  | Name the remote, or set `checkout.defaultRemote`                                               |
| 2.46  | `git config` mode options such as `--get` are deprecated in favor of subcommands                                 | `git config get <name>`, `git config set`, `git config list`                                   |
| 2.46  | `--heads` on `git ls-remote` and `git show-ref` is deprecated                                                    | `--branches`                                                                                   |
| 2.44  | `git checkout -B <branch>` refuses a branch checked out in another worktree; it allowed it by mistake before     | `--ignore-other-worktrees` when it's meant                                                     |
