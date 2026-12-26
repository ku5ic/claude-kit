# Scanners

- trufflehog checks a found credential against its issuer's API unless `--no-verification` is given. Without the flag, a found key is tried live.
- Under `--no-verification` no hit is verified, so the report says the hits are unverified and never reads them as inactive.
- trufflehog's `--since-commit` scans staged changes but not unstaged ones. The `gitleaks dir` pass on each changed file covers what it misses.
- Semgrep's `--baseline-commit` aborts when the tree has unstaged changes. On such a tree, run without it and keep only the hits in changed files.
- A Semgrep or OSV-Scanner hit is a candidate, since SAST results include false positives. It becomes a finding once the code it names, or the lockfile's resolved version, is read and confirms it.
