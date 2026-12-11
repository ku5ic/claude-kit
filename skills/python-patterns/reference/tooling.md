# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| ruff 0.17.6 | Ruff's curated default set of 413 rules, among them `E722`, `S110`, `BLE001`, `B006`, `UP006`, `PYI019`, `RUF007`, `RUF012`, and `ASYNC210`, `ASYNC230`, `ASYNC251` | `B904`, `TRY400`, `PGH003`, `F403`, `E711`, `ANN401`, `RUF006`, `TID252`, `PTH118`, `G001`, `G002`, `G003`, `G004`, `LOG004`, `T201` | `ruff check`, configured under `[tool.ruff]` |
| ruff format | Black-compatible formatting | None | `ruff format` |
| mypy 2.4.1 | Unannotated functions unchecked; `--strict` adds `--disallow-untyped-defs`, `--disallow-any-generics`, `--warn-return-any`, `--warn-unused-ignores`, `--strict-equality`, `--no-implicit-reexport`, and more | `--strict`, and `--enable-error-code ignore-without-code` | `mypy`, configured under `[tool.mypy]` |
| pyright 1.1.414 | `typeCheckingMode` `"standard"` | `"strict"`, which turns the `reportUnknown*` and `reportMissingParameterType` rules to errors | `pyright`, from `pyrightconfig.json` or `[tool.pyright]` |
| pydeps 3.0.9 | A module dependency graph | None | `pydeps --show-cycles <package>` |
