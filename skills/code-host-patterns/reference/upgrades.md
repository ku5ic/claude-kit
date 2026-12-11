# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| gh 2.106 | `gh auth logout` revokes the account's CLI OAuth token and removes saved HTTPS credentials from git credential helpers | `--no-revoke` to keep the token |
| glab 1.122 | `mr note create --draft` and `mr note publish` move to `mr note draft` | `glab mr note draft create`, `glab mr note draft publish` |
| glab 1.118 | `glab api` rejects a bracketed field name, such as `position[base_sha]`, in a JSON request body | One JSON field, `-F 'position={"base_sha":"..."}'`, or `--input` |
| glab 1.108 | `glab ci status` takes `--wait` | Update glab before relying on it |
| gh 2.99 | `gh pr view --comments` is rejected together with `--json` | `--json comments` |
| gh 2.94 | `gh issue create --parent` makes a sub-issue | Update gh before relying on it |
| gh 2.87 | `gh api` pins the REST API version to `2022-11-28` | Expect `2022-11-28` response shapes from `gh api` |
| GitHub REST 2026-03-10 | The first calendar version with breaking changes: `merge_commit_sha` leaves pull request payloads, the singular `assignee` goes, and Dependabot's `cvss` gives way to `cvss_severities` | Read `cvss_severities` under that version; `2022-11-28` stays the default |
| GitHub REST, 2025-10-14 | The Dependabot alerts list endpoints drop the `page`, `first`, and `last` parameters | `before`, `after`, and `per_page`, or `--paginate` |
| gh 2.69 | `gh pr comment --edit-last` no longer creates a comment in non-interactive mode | Add `--create-if-none` |
| GitLab REST v5, planned | `merge_status` and `merged_by` are deprecated | `detailed_merge_status`, `merge_user` |
| GitLab 19.0 | The merge requests API's `wip` filter is deprecated | `draft` |
