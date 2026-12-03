# git mechanics that skew a history

- A history across a rename follows git-patterns' `reference/anti-patterns.md`.
- `--no-merges` drops merge commits. Without it, merges count as commits.
- `--numstat` prints `-` for both counts of a binary file. Skip those before ranking.
- `-S<string>` finds commits that change how many times a string occurs, so a line edited in place is missed. `-G<regex>` matches any added or removed line.
- `--since` stops walking at the first commit older than the date. `--since-as-filter` checks every commit instead.
