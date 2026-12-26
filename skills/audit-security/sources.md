# audit-security sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## reference/authorization.md

### References

- OWASP Authorization Cheat Sheet: https://cheatsheetseries.owasp.org/cheatsheets/Authorization_Cheat_Sheet.html

### Version notes

Checked: 2026-12-02 against the OWASP cheat sheet.

## reference/scanners.md

### References

- trufflehog: https://github.com/trufflesecurity/trufflehog
- trufflehog `--since-commit` and staged changes: https://raw.githubusercontent.com/trufflesecurity/trufflehog/v3.100.2/pkg/sources/git/git.go
- Semgrep `--baseline-commit`: https://docs.semgrep.dev/cli-reference
- SAST results need manual verification: https://raw.githubusercontent.com/OWASP/CheatSheetSeries/master/cheatsheets/Software_Supply_Chain_Security_Cheat_Sheet.md

### Version notes

Checked: 2026-12-22 against trufflehog 3.100.2's git source, Semgrep 1.190's CLI reference, and the OWASP Software Supply Chain Security cheat sheet.
