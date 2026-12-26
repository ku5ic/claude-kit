# GitLab CI

## Untrusted values

- The job's shell expands `$VAR` in `script:`, so `echo "$CI_MERGE_REQUEST_TITLE"` prints the title and runs nothing in it. An unquoted one splits into words, which can add an option to a command.
- A value the shell parses a second time is code: inside `eval`, `sh -c "..."`, `bash -c "..."`, `ssh host "..."`, or a script the job writes and then runs. That's a `failure` when an outsider sets the value.
- An outsider sets the merge request's title, description, and source branch name, and the commit's title, message, author, ref name, and tag message: `CI_MERGE_REQUEST_TITLE`, `CI_MERGE_REQUEST_DESCRIPTION`, `CI_MERGE_REQUEST_SOURCE_BRANCH_NAME`, `CI_COMMIT_TITLE`, `CI_COMMIT_MESSAGE`, `CI_COMMIT_AUTHOR`, `CI_COMMIT_REF_NAME`, `CI_COMMIT_TAG_MESSAGE`.
- The `CI_MERGE_REQUEST_*` variables are set only in a merge request pipeline, which a job joins through `rules:`, `only:`, or `workflow:rules`. A job that parses one as code and joins none is a `warning`, because the next `rules:` line makes it a `failure`.
- `$[[ inputs.x ]]` is pasted into the config before the job exists, so in `script:` it's code, as `${{ }}` is on GitHub. Limit the input with `type: number`, `type: boolean`, `options`, or `regex`. GitLab says not to rely on `posix_escape` for untrusted values.

## Merge requests from forks

- By default, a fork's pipeline runs in the fork, with the fork's runners and variables.
- A member of the parent project can start one in the parent, with the parent's runners and variables. GitLab warns that the fork's code can then steal them. A job that gives a merge request pipeline a deploy secret is a finding unless the variable is protected.

## Variables and tokens

- A protected variable reaches only pipelines on protected branches and tags. Masking hides a value from the log, and GitLab says it doesn't stop someone who can change the job. Whether a variable is protected isn't in the file, so it goes under "Needs a runtime check".
- A key or token written in the file is a `failure`.
- `id_tokens:` with an `aud` replaces a stored cloud key. A long-lived cloud key in a variable is a `warning`.
- `CI_JOB_TOKEN` reaches only the projects whose allowlist names this one. The allowlist isn't in the file.

## What the pipeline includes

- `include: remote` runs whatever the URL returns that day. Without `integrity:` (GitLab 17.9), it's a `warning`. GitLab's advice is to copy the file into the repo.
- `include: project` with no `ref` follows that project's `HEAD`, a `warning` when another team owns it.
- A component at `@latest` or a branch is a `warning`. A release tag is fine.
- `image:` or `services:` built from a variable an outsider sets is a `failure`.

## Runners, artifacts, and cache

- Docker-in-Docker needs a privileged runner, where a job can get root on the host. It's a finding when merge requests run on that runner.
- Artifacts of a public pipeline can be downloaded by anyone unless `artifacts:access` says otherwise. One that holds a secret is a `failure`.
- A `dotenv` report sets variables in later jobs, over the ones the file sets. One written from untrusted text can change what a deploy job does.
- Protected and other branches keep separate caches by default. A project that turned that off lets a merge request's job fill the cache a deploy job reads. The setting isn't in the file.
