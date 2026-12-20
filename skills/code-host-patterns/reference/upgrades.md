# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| gh 2.108 | Fixes two vulnerabilities: `gh codespace cp` read a filename starting with `-` as an `scp` option, and a script extension's manifest could redirect `gh extension upgrade` into another extension | Update to 2.108.0 or later |
| gh 2.108 | `gh auth login` issues expiring credentials by default and refreshes them | Log out and back in to replace an old token; `--no-expiring` where a script needs a fixed one |
| glab 1.139 | Host and per-host keys are read only from the global config, and glab exits 1 when it can't read its config | Set host keys in the global config, never a repo's |
| GitHub REST, 2026-10-01 | The async merge API is the recommended way to merge from a program, over the synchronous endpoint and the GraphQL mutations, and the only one that merges stacked pull requests | `gh api -X PUT repos/<repo>/pulls/<n>/merge-async`, then poll `.../merge-async/<uuid>` until it leaves `pending` |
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
