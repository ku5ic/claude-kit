# Practices

From the Laravel docs.

## `chunkById(100, ...)` when the loop updates the filtered column

`warning`. `chunk` gives inconsistent results when the callback changes a column the query filters on. Use `chunkById` or `lazyById`.
