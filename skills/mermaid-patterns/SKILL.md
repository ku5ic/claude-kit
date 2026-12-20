---
name: mermaid-patterns
description: Mermaid patterns for flowchart, sequence, state, class, ER, and chart syntax, config, themes, multi-chart files. Load before any edit to a .mmd file or a mermaid fence, however small, or for Mermaid.
---

# Mermaid patterns

Default assumption: Mermaid 13.0 and mermaid-cli 12.2, per the Mermaid releases and the mermaid-cli releases. mermaid-cli 12.2 still renders with Mermaid 12, so `mmdc` doesn't show what a viewer on 13 draws.

A row applies when the Mermaid that renders the diagram, in the viewer or under `mmdc`, is at least its version. `mmdc --version` prints the CLI's version, not Mermaid's; read Mermaid's from the `version` in its `node_modules/mermaid/package.json`.

## Reference files

Loading this skill isn't enough. Before your next edit, read every file in each row that matches it. The rules live in those files, and this one only points at them.

| Before | Read |
| --- | --- |
| Writing, changing, or reviewing a Mermaid diagram, or upgrading Mermaid or mermaid-cli | [reference/upgrades.md](reference/upgrades.md), [reference/anti-patterns.md](reference/anti-patterns.md), [reference/practices.md](reference/practices.md) |
| Checking that a diagram renders, or running `mmdc` | [reference/tooling.md](reference/tooling.md) |
