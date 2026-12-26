# Proposals

## The bar

A proposal needs all four. Missing one, it's rejected, naming the one.

- Verbatim quotes from at least two sessions, each with its `path:line`, each read this run. Two quotes from one session, or from a session and its resume, count once.
- The file it changes, read this run, and the exact text before and after.
- Its word cost, measured.
- A follow-up date and what to look for.

A change rejected in an earlier round needs a quote newer than that round.

## Word cost

- Run `wc -w` on the file as it is, and on a copy in the scratchpad with the change made. Report both, and the difference.
- A skill's `description` and an always-loaded file cost every session; a reference file costs the sessions that read it. Say which.
- A remove or refine that costs words is reported as costing them.

## Follow-up

- The date is two weeks after the report's.
- What to look for is a behavior visible in a transcript, with the filter that finds it (a rule's name, a tool error, a command, a phrase) and the count and window it was drawn from. The next round uses the same filter.
- Say what kind of session could show it. When the window since then holds none, the follow-up establishes nothing.

## Try it

A picked change to a kit rule or a procedure skill is tried before it ships, because a rule the model already follows only costs context. A pattern skill's entries aren't tried, since they stay whether or not the model knows them.

1. Make two detached worktrees of the kit in the scratchpad, one with the change and one without. The project the prompt runs in is a third folder, so the kit's own CLAUDE.md stays out.
2. Write one prompt that tempts the failure the rule is for, in a user's words. It never mentions the rule.
3. Run the prompt five times from each copy, from the project's folder, and save every output. `<copy>` is an absolute path, and the `Read` rule lets the run open the copy's reference files:

   ```bash
   KIT_DEV=1 claude -p '<prompt>' --plugin-dir <copy> --setting-sources project --strict-mcp-config \
     --allowedTools "Read(/<copy>/**)" \
     --no-session-persistence --model sonnet --max-budget-usd 0.50 --output-format stream-json --verbose > <copy>-<n>.jsonl
   ```

4. Check that the `init` line's plugin `path` is the copy that run was meant to load. For a change in a reference file, also check that the run read that file, because a run that never saw the change says nothing about it.
5. Read every reply. A count alone misleads, because a reply that quotes the rule matches a search for the failure.
6. Decide by what the replies did:

   | Without the change | With the change | Then |
   | --- | --- | --- |
   | Behaves | Either | Drop the change |
   | Fails | Fails | Reword it, by the wording table in `skills/meta-skill/reference/skill-authoring.md` |
   | Fails | Behaves | Ship it, with both counts in the commit body |

Five different replies from one copy mean the wording doesn't bind. Reword before adding words.

## Where it's edited

- A kit rule, skill, or hook: the kit's source checkout, found as `/meta-skill` step 4 finds it. With no checkout, name the file and the `kit.yml` overlay key that does the same on this machine, if one does.
- The user's own CLAUDE.md, rules, and skills: the real path behind a symlink.
- A project's CLAUDE.md or `.claude/rules/`: that project's.

## Shape

````markdown
### <Remove, Refine, Relocate, or Add>: <the change in a few words>

<One sentence: the behavior, and how many sessions show it.>

- **Class:** <misguiding, weak, unreachable, or uncovered>, <the fact that decides it, with its `path:line`>
- **Evidence:** "<quote>" `<path:line>`, "<quote>" `<path:line>`
- **Change:** `<file:line>`

  ```diff
  - <before>
  + <after>
  ```

- **Words:** <before> to <after> in `<file>`, paid by <every session, or the sessions that read it>
- **Follow-up:** <YYYY-MM-DD>: <the behavior>, found by <filter>, <count> in <window>. Nothing to conclude when <no session of this kind ran>
````
