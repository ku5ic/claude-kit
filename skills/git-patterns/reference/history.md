# Reading history

- `git log --follow` follows renames for a single file only, so a folder's history, or a count across a path, stops at a rename. Say so when the folder was renamed in the window.
- Rename detection defaults to 50% similarity. `-M<n>%` sets it (`-M100%` finds exact renames only), and `--no-renames` turns it off.
