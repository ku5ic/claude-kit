# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| `claude plugin validate` | Reads the manifest and hooks module as the engine loads them, without running the code. Lists `hooks:`, `calls:`, env and state reads and writes, and each gating hook with or without `.catch`. Fails a computed event name, `$` used as a value, a shadowed `on`, a dynamic `import()`, a disallowed import, a state reference it can't read, an undeclared state value, a `telemetry.log` hook without its filter, and a `claude-` name. From 2.1.323, type-check findings are warnings | `--strict`, which fails on warnings, type-check findings included | `claude plugin validate <plugin folder>`; exit 1 on an error, 2 on an unexpected failure |
| `claude plugin test` | Runs every `*.test.ts` and `*.test.tsx` under the folder against the engine, each test loading the mod fresh, 5 s per test unless it sets `timeoutMs` | None | `claude plugin test <plugin folder>`; exit 1 on a failed test |
| `tsc` | Type-checks the mod against the `.claude-plugin/types/` the engine writes when it loads the mod, through the `tsconfig.json` it adds at the mod's root | None | `tsc -p <mod folder>` |
