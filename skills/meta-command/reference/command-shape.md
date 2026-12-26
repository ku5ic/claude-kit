# Command shape

The parts of a command's SKILL.md, in order. A part with nothing to say is left out, except the first four.

| Part | What it holds |
| --- | --- |
| Frontmatter | `name`, `description`, `argument-hint`, and `allowed-tools` |
| Title and one sentence | `# /<name>`, then what the user has once the command is done |
| Read table | "Before \| Read", one row per step that needs a file, opened by the line that loading the skill isn't enough |
| Procedure | Numbered steps, each with what to do, what to do when the input is missing, and where it stops |
| Report or Output file | The path `kit scratch-dir <kind> <slug>` prints, and the parts of the file |
| Reply | What the user sees at the end, item by item |
| Rules | What it never does, each with its reason |
| Arguments | The line that holds `$ARGUMENTS`, unless a step already does |

## The family decides

| Family | What every one of them does |
| --- | --- |
| `audit-*` | Read-only. Loads report-format, which owns the run, the finding's shape, and the severity |
| `code-*` | Read-only. Reports on code before it's changed |
| `write-*` | Drafts one document. Points to `skills/kit-rules/reference/output.md` for tone and shape, and never posts it |
| `pr-*` | Drafts for a PR. Only `/pr-publish` posts |
| `meta-*` | Works on the kit, its rules, or past sessions |

A name outside these families needs the user's yes, because the kit's tests recognize a command by its prefix.

## Frontmatter

- The description says what comes out and what it works from, then names the sibling a user could confuse it with. Claude starts a command by its description alone.
- `allowed-tools` lists only commands that read. One that posts, commits, or deletes stays out, so the user is still asked.

## Steps

- A step that needs the user stops there, and says what it's waiting for. Put every question in one step.
- A step that hands work to an agent names the agent and what comes back.
- A check comes after the last step that changes the text it checks.
- A fact the output states comes from a step that read it.

## For claude.ai chat

A command that can work on pasted text alone may join the chat bundle. What needs a hook, a repo, `kit`, or AskUserQuestion then goes between `<!-- chat: skip -->` and `<!-- chat: end -->`. What only chat needs goes in a comment that opens with `<!-- chat: only`.
