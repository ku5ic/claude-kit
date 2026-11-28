# Conventional Commits

- Match the project's existing style before assuming Conventional Commits (`skills/kit-rules/reference/workflow.md`).
- Message shape: `<type>[optional scope]: <description>`, then an optional body and optional footers, each after a blank line.
- `feat` bumps MINOR, `fix` bumps PATCH, and every other type (`docs`, `style`, `refactor`, `perf`, `test`, `chore`, `ci`) bumps nothing.
- A breaking change: put `!` after the type or scope, or add a `BREAKING CHANGE:` footer. Either one bumps MAJOR.
