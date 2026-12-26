# Security

Report a vulnerability privately through [GitHub's private reporting](https://github.com/ku5ic/claude-kit/security/advisories/new), not a public issue. A guard bypass counts: a command, path, or commit message that should be blocked and isn't.

Only the latest release is supported.

## Known gaps

The guards read a command line, not what it does when it runs. A pass means the kit says nothing; Claude Code's own permission prompt still applies unless the command is allow-listed or the session runs in a bypass mode. The routes below get past the kit, and reports of them aren't new bypasses.

Each gap has a scenario where it does harm, and the reason it's open. "Not built yet" means the check doesn't exist and no decision keeps it out.

### Gaps that could close

#### Skipping commit hooks

- **Gets through:** `git config core.hooksPath <dir>`, a config file named in `GIT_CONFIG_GLOBAL` or `GIT_CONFIG_SYSTEM`, `SKIP=<hook>` for pre-commit, and `HUSKY=0` set from a variable or in front of a `bash -c` that commits.
- **Scenario:** your pre-commit hook would reject a change. Claude runs `SKIP=eslint git commit`, you approve the commit without noticing the `SKIP`, and the change lands.
- **Why it's open:** a project can set `core.hooksPath` for good reason, so catching it needs a prompt, and the author chose not to add one ([ADR 18](docs/adr/0018-release-0-14-3-a-reason-in-every-kit-rule.md)). Test repos are isolated with `GIT_CONFIG_GLOBAL=/dev/null`, so a block would stop ordinary work. The `SKIP` and `HUSKY` forms are not built yet.

#### A flag hidden in a variable or a function

- **Gets through:** `F=--no-verify; git commit $F`, `T="a .git/config"; cp $T`, and `f() { git "$@"; }; f push --force`. A flag that `rm` gets from a variable is read.
- **Scenario:** Claude wraps git in a small function and force pushes through it. The kit neither blocks nor asks, and commits a colleague pushed to that branch are gone from it.
- **Why it's open:** not built yet.

#### A command built from parts

- **Gets through:** `R=r; ${R}m -rf ~`, `RM=$(echo rm); $RM -rf ~`, and text for `redis-cli` that comes from a variable or an escape, as in `X=FLUSHALL; echo $X | redis-cli`.
- **Scenario:** a command puts the name together as it runs, and your home folder or the Redis data is deleted.
- **Why it's open:** not built yet. The name exists only once the shell runs the line.

#### A variable in a commit message heredoc

- **Gets through:** `git commit -F - <<EOF` with `$BODY` in the text. The guard reads the words around the variable, not its value. The same variable in `git commit -m "$BODY"` blocks.
- **Scenario:** `BODY=$(cat notes.md)` brings in text full of AI filler, and it becomes your commit message. The kit still asks for a commit you didn't ask for.
- **Why it's open:** not built yet.

#### A protected file under another spelling

- **Gets through:** any write to a name with a Unicode letter that macOS treats as a plain one, and an edit to a task in `PACKAGE.json` on macOS, which `package.json` would ask about.
- **Scenario:** Claude edits your shell startup file by a name spelled with such a letter, and every new terminal runs what it added.
- **Why it's open:** not built yet.

#### A folder the guard can't read

- **Gets through:** a write or a read in a folder that `cd` takes from a command's output, as in `cd $(echo ~); cp a .zshrc`, from `read` or `printf -v`, from a variable the command never sets, from the `$1` of a function or of `set --`, from a `cd` in a function the command calls, as in `f() { cd ~; }; cd /tmp; f; cp a .zshrc`, from a variable set by a function that another variable names, as in `f() { D=~; }; D=/tmp; F=f; $F; cp a $D/.zshrc`, or by one with a `local` of that name that may not have run, or from a default, as in `D=${X:-~}; cd $D; cp a .zshrc`.
- **Scenario:** Claude asks a tool for a folder and changes into it. The answer is your home folder, so a copy there replaces your shell startup file with no prompt.
- **Why it's open:** not built yet.

#### A secret in a commit the guard had no time to read

- **Gets through:** a commit you approve at the prompt that says the kit is still checking after 60 seconds. The scan before the command didn't finish. The scan after it runs only when an earlier command that turn marked where the branch stood.
- **Scenario:** three things have to happen together. The command is huge, such as thousands of chained `git add`s. It commits a secret. You approve that prompt. The secret stays on your machine until a push, and a separate `git push` asks first.
- **What doesn't matter:** how long the command itself runs. The 60 seconds covers only the guard reading the command, before it starts.
- **Why it's open:** the prompt is there because the hook has 300 seconds, and Claude Code lets a command through when its hook times out. A scan after such a commit is not built yet.

#### A command that another command runs

- **Gets through:** `parallel`, `find -ok`, a plain `rm` under `fd -x` or in a `sh -c` string under `find -exec`, and a `-c` string there that isn't literal. So does a write to a protected file that only the search itself turns up, as in `find . -name config -exec sed -i s/a/b/ {} +` or `fd -H go.sum -x cp a {}`, one a `-regex` names through a `.` for any character, as in `find ~ -regex '.*/.zsh.c' -exec sed -i s/a/b/ {} +`, one named by `set --` in a `sh -c` string, and one that a `find` reaches because a variable the command never sets, in its folder's place, holds a `!`. What `find -exec`, `xargs`, or `fd -x` runs can be blocked but is never asked about, so `xargs git push` passes.
- **Scenario:** Claude pipes a list of branches into `xargs git push origin`, and they reach the remote without the question a typed `git push` gets.
- **Why it's open:** asking here needs new prompts, and the author chose not to add them ([ADR 18](docs/adr/0018-release-0-14-3-a-reason-in-every-kit-rule.md)). `parallel` has its own quoting, and the only past uses found in the author's sessions were tests of the guard.

#### Reading credentials in a roundabout way

- **Gets through:** a wildcard before the last `/`, as in `cat ~/.a*/credentials`, `cd ~/.aws && rg x`, a search of `~` or `~/.config`, and `mv ~/.aws <dir>`.
- **Scenario:** Claude looks for a setting with `rg region ~/.config`. If a credential file there has a matching line, the line lands in the conversation.
- **Why it's open:** blocking a search of every folder above a credential file would stop ordinary searches, such as one of a dotfiles repo that `~/.config` links into. The other forms are not built yet.

#### Staging a credential file through a glob or a list

- **Gets through:** `git add *`, `git add .e*`, and `git add --pathspec-from-file=<list>`.
- **Scenario:** a file of passwords sits in the project, and git doesn't ignore it. `git add .e*` stages it without the question `git add -A` gets. With `gitleaks` installed the commit is still scanned, but `gitleaks` looks for known patterns, so an ordinary password can pass.
- **Why it's open:** not built yet.

#### Committing and pushing a secret in one command

- **Gets through:** a command that pushes what the first scan couldn't predict: `git add *.js`, a file the same command wrote, or an add after a `;` that names a file a script makes. The second scan also misses a commit in a repo named only by an expansion or inside a script, one a background command makes after the turn ends, and the first commit of a new repo whose reflog was edited to call it a clone.
- **Scenario:** a command writes a config file with a live key, commits it, and pushes it. The scan after the command finds the key once it's on the remote, so you have to replace the key.
- **Why it's open:** what gets committed isn't known until the command runs. A `git push` written in the command still asks, or blocks on a protected branch, so you can stop it there.

#### A package nobody declared

- **Gets through:** an import in a language [guard-imports](docs/guards.md#guard-imports) doesn't cover, or in a Rust proc-macro or 2015-edition crate. A Python or Ruby import, when a declared package isn't installed or the registry has any package by that name. An add from a registry the kit doesn't look up, such as NuGet.
- **Scenario:** Claude invents a package name in a C# project. If someone has published malware under that name, `dotnet add package` installs it.
- **Why it's open:** in Python and Ruby an import's name can differ from its package's, so blocking every unknown name would stop correct code. The other languages and registries are not built yet.

#### Running a download behind a long option

- **Gets through:** a long option whose value comes before the script, as in `node --title x <(curl ...)`. Without the option, `node <(curl ...)` blocks.
- **Scenario:** Claude runs a remote script with such an option in front, and code nobody read runs on your machine.
- **Why it's open:** not built yet.

#### A startup file you moved

- **Gets through:** a write to a startup file outside its default place, moved by `ZDOTDIR`, `ENV`, `BASH_ENV`, `XDG_CONFIG_HOME`, or `XDG_DATA_HOME`, and to the compiled `.zwc` copy zsh runs in place of a file.
- **Scenario:** your zsh files are in `~/.config/zsh`. Claude edits `~/.config/zsh/.zshrc`, and every new terminal runs what it added.
- **Why it's open:** not built yet. Until then, add the path to `rc_files` in [your overlay](docs/configuration.md#your-overlay).

#### A protected file the command doesn't name

- **Gets through:** files named only inside a diff or an archive, or copied with their folder, as in `patch -p1 < x.diff`, `git apply x.diff`, `tar -xf a.tar -C ~`, and `cp -R a/. ~`.
- **Scenario:** an archive holds a `.zshrc`. Claude unpacks it in your home folder, and every new terminal runs what it added.
- **Why it's open:** not built yet. The guard would have to open the diff, the archive, or the folder.

#### Deleting a protected file

- **Gets through:** `rm ~/.zshrc`, and any `rm` with no `-r` of a lockfile or a file in `.git/`.
- **Scenario:** Claude deletes your shell startup file, and new terminals start without your settings.
- **Why it's open:** not built yet. The path rules cover writing a file, and `rm` of a lockfile is ordinary work.

### Gaps by design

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
