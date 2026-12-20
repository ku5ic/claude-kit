# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| CodeQL CLI 2.27.7 | Security fix: the CLI could write registry and repository credentials to build tracing files or logs. `--github-auth-stdin`, `--registries-auth-stdin`, and `--external-repository-token-stdin` no longer take a value | Update the CLI; pass the token on standard input or in its environment variable |
| OSV-Scanner 2.8.0 | `scan image` errors on more than one image instead of ignoring the rest, and the `cyclonedx-1-4` to `cyclonedx-1-7` formats are deprecated | One `scan image` call per image; `cyclonedx-1` |
| npm 12.0.0 | `allow-git` and `allow-remote` default to `none`, and unknown CLI flags throw | Allow git and remote dependencies explicitly where a project needs them |
| npm 12.0.0 | Dependency lifecycle scripts are blocked unless the root package's `allowScripts` policy allows them | Read a package's install script before `npm install-scripts approve`, then run `npm rebuild` |
| OWASP Top 10 2025 | A03 Software Supply Chain Failures widens 2021's A06 Vulnerable and Outdated Components, SSRF is rolled into A01 Broken Access Control, and A10 Mishandling of Exceptional Conditions is new | Cite the 2025 IDs |
| OWASP ASVS 5.0 | Released 2025-05-30, replacing 4.0.3 | Cite 5.0 requirement IDs |
| OSV-Scanner 2.0.0 | `--docker` became `scan image`, `--skip-git` became `--include-git-root`, `scan --json` became `--format=json`, and guided remediation runs non-interactive by default | The new flags; `--interactive` for the old remediation mode |
| npm 11.0.0 | `--ignore-scripts` covers every lifecycle script, `prepare` included, and `npm audit` no longer falls back to the old audit endpoint when the bulk request fails | Treat a failed audit request as a failed audit |
| trufflehog 3.86.0 | `--only-verified` replaced by `--results` | `--results=verified,unknown` |
| gitleaks 8.19.0 | `detect` and `protect` deprecated and hidden from `--help` | `gitleaks git`, `gitleaks dir`, or `gitleaks stdin` |
