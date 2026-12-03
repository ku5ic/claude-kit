# Anti-patterns

Severity levels: the report-format skill.

## `position` in a GitHub review comment call

`warning`. The create-review-comment endpoint says `position` is closing down. Send `line`, `side`, and `commit_id`, as github.md's line row does.

## `run: gh pr comment --body "${{ github.event.pull_request.title }}"`

`failure`. Untrusted event text expanded into a `run:` script is script injection. Pass it through an environment variable and quote that.

Enforced by: `actionlint` script injection check, on by default; `zizmor` `template-injection`, on by default.

## `changes_count` from a GitLab merge request read as a number

`warning`. It's a string, and capped at `"1000+"`. Parse it, and treat the cap as at least 1000.

## `has_conflicts` read before `detailed_merge_status` in `glab mr view -F json`

`warning`. The glab docs say to check `detailed_merge_status` first.
