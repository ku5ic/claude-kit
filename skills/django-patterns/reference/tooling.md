# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| ruff 0.17.6 | The correctness, suspicious, complexity, performance, and style groups. No `DJ` rules, and from `S` only `S102`, `S110`, `S112` | `DJ001`, `DJ006`, `DJ007`, `S105`, `S308`, `S608`, `S610`, `S611` | `ruff check` |
| ruff format | Black-compatible formatting | None | `ruff format` |
| `manage.py check` | The system checks, such as `fields.E320`, before most commands, `runserver` and `migrate` among them | `--deploy` for the `security.W0xx` checks, which don't audit code | `manage.py check --deploy` with the production settings |
| `makemigrations --check` | Exits non-zero when a model change has no migration; implies `--dry-run` | None | CI |
