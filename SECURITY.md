# Security

Report a vulnerability privately through [GitHub's private reporting](https://github.com/ku5ic/claude-kit/security/advisories/new), not a public issue. A guard bypass counts: a command, path, or commit message that should be blocked and isn't.

Only the latest release is supported.

## Known gaps

The guards read a command line, not what it does when it runs. What they can read is checked, and [where they know they can't read a part that matters, they ask](docs/guards.md#what-it-asks-about). A pass means the kit says nothing; Claude Code's own permission prompt still applies unless the command is allow-listed or the session runs in a bypass mode. The routes below get past the kit, and reports of them aren't new bypasses.

Each gap has a scenario where it does harm, and the reason it's open.

### A gap that could close

#### Committing and pushing a secret in one command

- **Gets through:** a command that pushes what the first scan couldn't predict: `git add *.js`, a file the same command wrote, or an add after a `;` that names a file a script makes. The second scan also misses a commit in a repo named only by an expansion or inside a script, one a background command makes after the turn ends, and the first commit of a new repo whose reflog was edited to call it a clone.
- **Scenario:** a command writes a config file with a live key, commits it, and pushes it. The scan after the command finds the key once it's on the remote, so you have to replace the key.
- **Why it's open:** what gets committed isn't known until the command runs. A `git push` written in the command still asks, or blocks on a protected branch. When the first scan couldn't read all of the commit, that prompt says the scan comes too late, so you can stop it there.

### Gaps by design

#### A command written to hide from the guard

- **Scenario:** a command is spelled so the guard misreads it, by a rare option, an odd quoting, or a shell feature few people use, and it does what the plain spelling would be stopped for.
- **Why it stays:** a shell has endless ways to write one command, and each fix leaves another. The kit stops commands Claude would plausibly write. Someone trying to get past it can, so limit what a command can reach with [the sandbox](#add-claude-codes-sandbox) or a container.

#### Inline code in another language

- **Scenario:** `python3 -c`, `perl -e`, `ruby -e`, `node -e`, `php -r`, `awk` with `system()`, or a heredoc fed to one deletes a folder.
- **Why it stays:** the guard parses shell. `python3 -c` and its heredocs were in about 1,600 of the author's commands in a month, so a prompt would interrupt constantly.

#### Scripts, tasks, and programs

- **Scenario:** `make clean`, `npm run`, `go run`, or a script written to disk and then run deletes something you needed.
- **Why it stays:** the command line doesn't show the work.

#### Work outside this shell

- **Scenario:** `ssh host rm -rf /srv` deletes files on a server. `docker run` and `osascript` pass too.
- **Why it stays:** the work happens somewhere the guard can't see.

#### Aliases

- **Scenario:** a git alias, such as `git nuke`, hides `push --force`.
- **Why it stays:** reading an alias needs state from outside the command.

#### `env` and `printenv`

- **Scenario:** a token in an environment variable is printed into the conversation.
- **Why it stays:** nearly every use is a harmless diagnostic.

#### `git stash drop`

- **Scenario:** Claude drops a stash you still wanted.
- **Why it stays:** git prints the hash that restores it.

#### Emptying a file

- **Scenario:** `: > src/a.ts` empties a source file, and the changes you hadn't committed are lost.
- **Why it stays:** it looks like any ordinary write.

#### Deleting a lockfile

- **Scenario:** `rm package-lock.json` deletes the lockfile, and the next install picks newer versions.
- **Why it stays:** deleting one to resolve it again is ordinary work, and git brings it back.

#### An import nobody declared

- **Scenario:** Claude imports a package it invented, in a language [guard-imports](docs/guards.md#guard-imports) doesn't cover, or in a Rust proc-macro or 2015-edition crate. A Python or Ruby import passes too, when a declared package isn't installed or the registry has any package by that name.
- **Why it stays:** an import alone installs nothing. Adding the package is what asks. In Python and Ruby an import's name can differ from its package's, so blocking every unknown name would stop correct code.

#### A startup folder your shell computes

- **Scenario:** your `~/.zshenv` sets `ZDOTDIR` from a command or another variable, and Claude edits the `.zshrc` there. The kit follows `ZDOTDIR` from the environment, and a line in `~/.zshenv` that uses only `~` or `$HOME`.
- **Why it stays:** the kit doesn't run your startup files to learn what they set. Add the path to `rc_files` in [your overlay](docs/configuration.md#your-overlay).

#### SQL piped to `psql`

- **Scenario:** `echo "drop table x" | psql` drops a table. The same SQL in `psql -c` blocks.
- **Why it stays:** the author's choice.

#### An unknown command changing a kit switch

- **Scenario:** a Python script edits `~/.claude/settings.json` and turns the kit's hooks off. The switches are the overlay, a settings file, the kit's logs or state, and the installed plugin.
- **Why it stays:** asking about every command that names one was mostly noise, so each is logged as a `kit-switch` shadow. These do ask: a redirect, a git checkout or restore, and a known writer (`cp`, `mv`, `tee`, `install`, `ln`, `touch`, `mkdir`, `rm`, `rsync`, `truncate`, `dd`, `patch`, `chmod`, `chown`, `unlink`, `sponge`, `ed`, `ex`, `vi`, `vim`, `nvim`, `perl -i`, `ruby -i`, `gawk -i inplace`, `sed -i`, `yq -i`).

#### A search of a folder with a loose key file

- **Scenario:** a search with no glob naming a credential file runs over a folder that holds a `*.pem`, outside the project or through `grep -r` or a chained `rg`. A matching line of the key is printed.
- **Why it stays:** catching it means walking the whole folder.

#### A reply with no tool call

- **Scenario:** a chat reply cites a file that doesn't exist, and you read it.
- **Why it stays:** no guard can stop a reply. The Stop hooks read it once it's on screen, and correct it on the next turn.

#### A skipped test in an ignored file

- **Scenario:** a Bash command writes `t.Skip()` into a test file git ignores, and the kit doesn't ask.
- **Why it stays:** a Bash command's writes are checked after they land, and only in files `git add -A` sees.

#### A background agent's late change

- **Scenario:** an agent still running after Claude's turn ends changes a file, and no check runs on it.
- **Why it stays:** the change counts as yours, because the next turn starts from the files as they are.

#### Later versions of a reviewed plan

- **Scenario:** Claude adds a risky step after `kit:plan-critic` read the plan, and the critic doesn't read it again. [plan-changes](docs/guards.md#plan-changes) still has Claude show you the change.
- **Why it stays:** a plan is expected to change after its critique, so one run covers it.

#### Work past the step pause

- **Scenario:** Claude starts the next plan step before you reviewed the last one.
- **Why it stays:** the pause is an instruction, not a hook.

#### A Bash command that writes code after a review

- **Scenario:** after a `/code-review`, `sed -i` changes code before you picked which findings to fix.
- **Why it stays:** only Claude's edit tools, and launching an agent that could edit, are held.

#### Release actions on version tags

- **Scenario:** someone takes over an action the release workflow uses and moves its tag, and the next release runs their code.
- **Why it stays:** the author's choice over commit pins.

## Add Claude Code's sandbox

The kit reads a command before it runs. Claude Code's Bash sandbox limits the command while it runs, so a script the kit can't see into still can't write to your home folder by default. The sandbox is off until you run `/sandbox`.

It has limits of its own, by [its docs](https://code.claude.com/docs/en/sandboxing):

- It "isn't a security boundary". Someone who can choose the commands Claude runs, such as through a malicious repository, can get around it.
- Commands can still read most of your files, many credentials included, until you deny those files.
- Claude's own Read, Edit, and Write tools, hooks, and local MCP servers run outside it.
- It runs on macOS, Linux, and WSL2.
