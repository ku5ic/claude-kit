# Anti-patterns

Severity levels: the report-format skill.

## `position` in a GitHub review comment call

`warning`. The create-review-comment endpoint says `position` is closing down. Send `line`, `side`, and `commit_id`, as github.md's line row does.

## `changes_count` from a GitLab merge request read as a number

`warning`. It's a string, and capped at `"1000+"`. Parse it, and treat the cap as at least 1000.

## `has_conflicts` read before `detailed_merge_status` in `glab mr view -F json`

`warning`. The glab docs say to check `detailed_merge_status` first.
