# Release notes practice

## Audience

- A commit log is raw material, never the notes. Merge commits, unclear titles, and doc-only changes are noise. One entry may sum up several commits.

## Types

- Added: new features.
- Changed: changes in existing functionality.
- Deprecated: features to be removed soon.
- Removed: features now removed.
- Fixed: bug fixes.
- Security: vulnerabilities fixed.

## Never missed

- Deprecations, removals, and breaking changes, so a reader can upgrade to the release that deprecates a thing, drop its use, then upgrade past its removal.

## Release header

- Newest release first, one heading per release, dated in ISO 8601 (2026-11-16).
- An Unreleased section on top holds pending changes; they move under the version at release time.
- A release pulled for a serious bug stays listed, marked `[YANKED]`.
- Say whether versions follow Semantic Versioning.

## Template

```markdown
# Release <branch or range>

Base: <detected base branch or explicit range>
Range: <base>..HEAD (N commits)

## Added

<Omit if empty.>

## Changed

<Omit if empty.>

## Fixed

<Omit if empty.>

## Deprecated

<Omit if empty.>

## Removed

<Omit if empty.>

## Security

<CVE references if any. Omit if empty.>

## Internal

<Infrastructure, tooling, refactors that do not affect users. Keep short or omit.>
```
