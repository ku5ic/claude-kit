# Practices

## `gh api` after a rate-limit response from GitHub

`info`. On a 403 or 429 with `retry-after`, or `x-ratelimit-remaining: 0`, or a secondary-limit message, stop requests: wait `retry-after` seconds when the header is present, else until `x-ratelimit-reset` when `x-ratelimit-remaining` is 0, else at least a minute. Retrying sooner risks a ban. A 403 with none of these is a permission failure.

## `glab api` after a 429 from GitLab

`info`. Back off exponentially, honoring `Retry-After` and the `RateLimit-*` headers.

## `gh api --paginate --slurp`

`info`. `--slurp` with `--paginate` returns one array of all pages, in place of a stream of page results.
