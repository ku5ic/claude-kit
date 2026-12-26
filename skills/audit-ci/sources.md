# audit-ci sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## reference/workflow-hardening.md

### References

- Secure use reference: https://docs.github.com/en/actions/reference/security/secure-use
- Workflow syntax, permissions: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax
- Events that trigger workflows: https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows
- actionlint checks: https://github.com/rhysd/actionlint/blob/main/docs/checks.md
- zizmor audits, offline mode, and exit codes: https://docs.zizmor.sh/audits/, https://docs.zizmor.sh/usage/
- Script injection in composite actions: https://docs.github.com/en/actions/concepts/security/script-injections

### Version notes

Checked: 2026-12-02 against the GitHub Actions docs and the actionlint checks page, and 2026-12-22 against zizmor 1.33.1 and the script injection page.

## reference/gitlab-ci.md

### References

- Where variables are expanded: https://docs.gitlab.com/ci/variables/where_variables_can_be_used/
- Predefined variables: https://docs.gitlab.com/ci/variables/predefined_variables/
- `eval` runs its arguments as a command: https://www.gnu.org/software/bash/manual/bash.html
- Inputs: https://docs.gitlab.com/ci/inputs/, https://docs.gitlab.com/ci/inputs/interpolation-functions/
- Merge request pipelines, forks: https://docs.gitlab.com/ci/pipelines/merge_request_pipelines/
- Protected and masked variables: https://docs.gitlab.com/ci/variables/
- Job token: https://docs.gitlab.com/ci/jobs/ci_job_token/
- OIDC: https://docs.gitlab.com/ci/cloud_services/, https://docs.gitlab.com/ci/secrets/id_token_authentication/
- Includes, components, and images: https://docs.gitlab.com/ci/pipeline_security/, https://docs.gitlab.com/ci/components/, https://docs.gitlab.com/ci/yaml/
- Privileged runners: https://docs.gitlab.com/runner/security/
- Dotenv reports: https://docs.gitlab.com/ci/variables/dotenv_variables/
- Cache separation: https://docs.gitlab.com/ci/caching/

### Version notes

Checked: 2026-12-22. GitLab's docs don't say which predefined variables an outsider controls, or when a variable in `script:` becomes code. Those two rules come from what each variable holds and from the Bash manual. A release tag on a component is accepted by kit choice, as it is for an action; GitLab prefers a commit SHA.
