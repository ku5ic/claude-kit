# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| ruff 0.17.6 | Ruff's curated default set, with `B008`, `ASYNC210`, `ASYNC230`, and `ASYNC251` on and no `FAST` rule. `B008` flags `= Depends(...)` defaults, which `Annotated` avoids | `FAST001`, `FAST002`, `S105`, `S106`, `S107` | `ruff check` |
| Pydantic mypy plugin | Off until listed; then a typed `__init__` for models, frozen-model mutation, and `Field` defaults against their types | None | `plugins = ["pydantic.mypy"]` under `[tool.mypy]`, its settings under `[tool.pydantic-mypy]` |
