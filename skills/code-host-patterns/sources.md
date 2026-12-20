# code-host-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- gh releases: https://github.com/cli/cli/releases
- glab releases: https://gitlab.com/gitlab-org/cli/-/releases

### Claims

- gh 2.108.0 (2026-12-16) and glab 1.140.0 (2026-12-15): https://github.com/cli/cli/releases/tag/v2.108.0, https://gitlab.com/gitlab-org/cli/-/releases/v1.140.0
- Row gating: kit choice, the pattern skill standard in `skills/meta-skill/reference/pattern-skill-content.md`

## reference/github.md

### References

- gh manual: https://cli.github.com/manual/
- Pull request review comments: https://docs.github.com/en/rest/pulls/comments
- Issue comments: https://docs.github.com/en/rest/issues/comments
- Rate limits: https://docs.github.com/en/rest/using-the-rest-api/rate-limits-for-the-rest-api
- Pull request templates: https://docs.github.com/en/communities/using-templates-to-encourage-useful-issues-and-pull-requests/creating-a-pull-request-template-for-your-repository
- Dependabot alerts: https://docs.github.com/en/rest/dependabot/alerts
- gh search code: https://cli.github.com/manual/gh_search_code
- gh search prs: https://cli.github.com/manual/gh_search_prs
- gh pr checks: https://cli.github.com/manual/gh_pr_checks
- Code search API limits: https://docs.github.com/en/rest/search/search
- gh issue create: https://cli.github.com/manual/gh_issue_create
- Issue templates: https://docs.github.com/en/communities/using-templates-to-encourage-useful-issues-and-pull-requests/configuring-issue-templates-for-your-repository
- GitHub GraphQL limits: https://docs.github.com/en/graphql/overview/rate-limits-and-query-limits-for-the-graphql-api

## reference/gitlab.md

### References

- glab commands: https://gitlab.com/gitlab-org/cli/-/tree/main/docs/source
- Discussions API, diff notes and replies: https://docs.gitlab.com/api/discussions/
- Notes API: https://docs.gitlab.com/api/notes/
- Draft notes: https://docs.gitlab.com/api/draft_notes/
- Merge request refs: https://docs.gitlab.com/user/project/merge_requests/merge_request_troubleshooting/
- Description templates: https://docs.gitlab.com/user/project/description_templates/
- Search API, blobs: https://docs.gitlab.com/api/search/
- Merge request approvals API: https://docs.gitlab.com/api/merge_request_approvals/
- glab issue create: https://docs.gitlab.com/cli/issue/create/
- Merge requests API, `detailed_merge_status`: https://docs.gitlab.com/api/merge_requests/
- Vulnerabilities, REST deprecated for GraphQL: https://docs.gitlab.com/api/vulnerabilities/
- GraphQL `Project.vulnerabilities`: https://docs.gitlab.com/api/graphql/reference/

### Version notes

Checked: 2026-12-20 against https://github.com/cli/cli/releases, https://gitlab.com/api/v4/projects/gitlab-org%2Fcli/releases, the glab docs at https://gitlab.com/gitlab-org/cli/-/raw/main/docs/source and the GitLab docs source at https://gitlab.com/gitlab-org/gitlab/-/raw/master/doc

- gh 2.108.0 (2026-12-16), glab 1.140.0 (2026-12-15). A withdrawn Dependabot alert returns 410 Gone. https://github.blog/changelog/2026-10-13-improved-detection-for-withdrawn-dependabot-alerts/
- glab `mr create` pushes by default with `--fill`; `--push=false` skips it.
- glab `mr merge` sets `--auto-merge` by default; `--auto-merge=false` turns it off.
- glab 1.118 (2026-09-15) rejects bracketed field names in a JSON body, so the review rows send `position` as one JSON field. https://docs.gitlab.com/cli/api/
- glab `api graphql --paginate` needs an `$endCursor` variable and `pageInfo { hasNextPage endCursor }`.

## reference/upgrades.md

### Claims

- glab rows: https://gitlab.com/gitlab-org/cli/-/releases/v1.122.0, https://gitlab.com/gitlab-org/cli/-/releases/v1.118.0, https://gitlab.com/gitlab-org/cli/-/releases/v1.108.0, https://docs.gitlab.com/cli/api/
- glab 1.139 config: https://gitlab.com/gitlab-org/cli/-/releases/v1.139.0
- Async merge API: https://docs.github.com/en/rest/pulls/pulls?apiVersion=2026-03-10#merge-a-pull-request-asynchronously, https://github.blog/changelog/2026-10-01-github-async-merge-api-generally-available/
- gh rows: https://github.com/cli/cli/releases/tag/v2.108.0, https://github.com/cli/cli/releases/tag/v2.99.0, https://github.com/cli/cli/releases/tag/v2.94.0, https://github.com/cli/cli/releases/tag/v2.87.0, https://github.com/cli/cli/releases/tag/v2.69.0
- GitHub REST versions: https://docs.github.com/en/rest/about-the-rest-api/api-versions, https://docs.github.com/en/rest/about-the-rest-api/breaking-changes
- Dependabot pagination: https://github.blog/changelog/2025-10-14-dependabot-alerts-api-pagination-parameters-deprecated/
- GitLab deprecations: https://docs.gitlab.com/api/rest/deprecations/, https://docs.gitlab.com/api/merge_requests/
- gh 2.106, `gh auth logout` revokes the account's CLI OAuth token and removes saved HTTPS credentials from git credential helpers: https://github.com/cli/cli/releases/tag/v2.106.0

## reference/anti-patterns.md

### Claims

- `position`: https://docs.github.com/en/rest/pulls/comments
- Script injection: https://raw.githubusercontent.com/rhysd/actionlint/main/docs/checks.md, https://docs.zizmor.sh/audits/
- `changes_count`: https://docs.gitlab.com/api/merge_requests/
- `has_conflicts`: https://docs.gitlab.com/cli/mr/view/

## reference/practices.md

### Claims

- GitHub rate limits: https://docs.github.com/en/rest/using-the-rest-api/rate-limits-for-the-rest-api
- GitLab 429s: https://docs.gitlab.com/user/gitlab_com/rate_limits/
- `--slurp`: https://cli.github.com/manual/gh_api

## reference/tooling.md

### Claims

- actionlint: https://github.com/rhysd/actionlint/releases/tag/v1.7.12, https://raw.githubusercontent.com/rhysd/actionlint/main/docs/checks.md
- zizmor: https://github.com/zizmorcore/zizmor/releases/tag/v1.33.1, https://docs.zizmor.sh/audits/
- ShellCheck: https://github.com/koalaman/shellcheck/releases/tag/v0.12.0, https://www.shellcheck.net/wiki/SC2016, https://www.shellcheck.net/wiki/SC1071
- `glab ci lint`: https://docs.gitlab.com/cli/ci/lint/
