# Resolving a bot PR's conflict locally

When the bot's rebase didn't clear the conflict:

1. Check the PR out with the host's checkout (`skills/kit-rules/reference/workflow.md` section 1).
2. `git rebase <base>`, the base from Precondition 4.
3. Lockfile conflict: take the incoming dependency change, then regenerate the lockfile with the injected manager's lockfile-only install. Never hand-merge a lockfile.
4. Manifest conflict: merge both edits keeping the higher compatible version, then regenerate the lockfile.
5. `git add` the resolved files, then `git rebase --continue`.
