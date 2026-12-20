# fastapi-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- FastAPI docs: https://fastapi.tiangolo.com/
- FastAPI release notes: https://fastapi.tiangolo.com/release-notes/, source at https://raw.githubusercontent.com/fastapi/fastapi/master/docs/en/docs/release-notes.md
- Pydantic docs: https://pydantic.dev/docs/validation/latest/
- Pydantic changelog: https://raw.githubusercontent.com/pydantic/pydantic/v2.14.4/HISTORY.md
- Starlette release notes: https://github.com/Kludex/starlette/releases

### Version notes

Checked: 2026-12-20 against https://fastapi.tiangolo.com/release-notes/, https://pypi.org/pypi/fastapi/0.168.3/json and https://raw.githubusercontent.com/pydantic/pydantic/v2.14.4/HISTORY.md

- 0.168.3 (2026-12-17), Starlette 1.11.2 (2026-12-19): no FastAPI deprecation or removal since 0.165; Starlette hardens route matching.
- 0.165.0 (2026-11-18), Pydantic 2.14.4 (2026-11-19): FastAPI requires Python 3.11, Starlette 1.6, Pydantic 2.9, and AnyIO 4.1. 0.155.0 to 0.162.0 reworked request defaults, `null`, and empty form values; 0.162.6 dropped Python 3.10.
- 0.162.4 (2026-11-10) with Pydantic 2.14.3 (2026-11-04): `ORJSONResponse` and `UJSONResponse` deprecated (0.131), `strict_content_type` on by default (0.132), the `root_path` parameter deprecated (0.146).

### Claims

- Default FastAPI 0.168, Pydantic 2.14, Starlette 1.6 requirement: https://fastapi.tiangolo.com/release-notes/, https://pypi.org/pypi/fastapi/0.168.3/json, https://raw.githubusercontent.com/pydantic/pydantic/v2.14.4/HISTORY.md

## reference/upgrades.md

### Claims

- FastAPI rows: https://raw.githubusercontent.com/fastapi/fastapi/master/docs/en/docs/release-notes.md, the sections for 0.162.6, 0.162.0, 0.155.0, 0.151.0, 0.150.0, 0.149.0, 0.148.0, 0.146.0, 0.145.0, 0.137.0, 0.136.3, 0.132.0, 0.131.0, 0.129.0, 0.128.0, 0.126.0, 0.122.0, 0.118.0, 0.112.0, 0.110.0
- Pydantic rows: https://raw.githubusercontent.com/pydantic/pydantic/v2.14.4/HISTORY.md, the sections for v2.14.2, v2.12.3, v2.11.0b1; `populate_by_name`: https://raw.githubusercontent.com/pydantic/pydantic/v2.14.4/pydantic/config.py
- Starlette rows: https://github.com/Kludex/starlette/releases, the sections for 1.11.2, 1.11.1, 1.9.0, and 1.0.0rc1

## reference/anti-patterns.md

### Claims

- Blocking calls and `def`: https://fastapi.tiangolo.com/async/; rules: https://docs.astral.sh/ruff/default-rules/
- Raise `HTTPException`, leaking error text: https://fastapi.tiangolo.com/tutorial/handling-errors/
- No response model: https://fastapi.tiangolo.com/tutorial/response-model/
- v1 config and validators, `Optional` fields: https://pydantic.dev/docs/validation/latest/get-started/migration/
- `str | None` query parameter: https://fastapi.tiangolo.com/tutorial/query-params-str-validations/
- `assert` in validators: https://pydantic.dev/docs/validation/latest/concepts/validators/
- `model_construct()`: https://pydantic.dev/docs/validation/latest/concepts/models/
- Swallowed exception after `yield`: https://fastapi.tiangolo.com/tutorial/dependencies/dependencies-with-yield/
- Overrides never reset: https://fastapi.tiangolo.com/advanced/testing-dependencies/
- `on_event` with `lifespan`, mounts: https://fastapi.tiangolo.com/advanced/events/
- CORS wildcards with credentials: https://fastapi.tiangolo.com/tutorial/cors/
- Mutating route with no auth: https://fastapi.tiangolo.com/tutorial/security/, https://fastapi.tiangolo.com/tutorial/bigger-applications/
- `APIKeyQuery`: https://cheatsheetseries.owasp.org/cheatsheets/REST_Security_Cheat_Sheet.html
- `==` on credentials: https://fastapi.tiangolo.com/advanced/security/http-basic-auth/
- `SECRET_KEY` in source: https://fastapi.tiangolo.com/tutorial/security/oauth2-jwt/; `S105`: https://docs.astral.sh/ruff/rules/hardcoded-password-string/

## reference/practices.md

### Claims

- `def` and `async def`: https://fastapi.tiangolo.com/async/
- Task queue and `BackgroundTasks`: https://fastapi.tiangolo.com/tutorial/background-tasks/
- `Annotated`: https://fastapi.tiangolo.com/tutorial/query-params-str-validations/, https://fastapi.tiangolo.com/tutorial/dependencies/; `FAST002`: https://docs.astral.sh/ruff/rules/fast-api-non-annotated-dependency/
- `yield` dependencies and `scope`: https://fastapi.tiangolo.com/tutorial/dependencies/dependencies-with-yield/
- Class dependencies: https://fastapi.tiangolo.com/tutorial/dependencies/classes-as-dependencies/
- `use_cache`: https://fastapi.tiangolo.com/tutorial/dependencies/sub-dependencies/
- Settings: https://fastapi.tiangolo.com/advanced/settings/
- Return type, `response_model`, separate models, include and exclude: https://fastapi.tiangolo.com/tutorial/response-model/, https://fastapi.tiangolo.com/tutorial/extra-models/
- PATCH: https://fastapi.tiangolo.com/tutorial/body-updates/
- `fastapi.status` constants: kit choice, 909e23e9
- `WWW-Authenticate`, exception handlers, `RequestValidationError`: https://fastapi.tiangolo.com/tutorial/handling-errors/, https://fastapi.tiangolo.com/tutorial/security/oauth2-jwt/
- `ConfigDict`, `Field`, validators: https://pydantic.dev/docs/validation/latest/api/pydantic/config/, https://pydantic.dev/docs/validation/latest/concepts/fields/, https://pydantic.dev/docs/validation/latest/concepts/validators/
- OAuth2 and JWT, `pwdlib`, dummy hash: https://fastapi.tiangolo.com/tutorial/security/first-steps/, https://fastapi.tiangolo.com/tutorial/security/oauth2-jwt/
- `auto_error=False`: https://fastapi.tiangolo.com/reference/security/
- Conditional OpenAPI: https://fastapi.tiangolo.com/how-to/conditional-openapi/
- License, tags, route docs: https://fastapi.tiangolo.com/tutorial/metadata/, https://fastapi.tiangolo.com/tutorial/path-operation-configuration/
- `lifespan`: https://fastapi.tiangolo.com/advanced/events/

## reference/tooling.md

### Claims

- ruff 0.17.8 and its default set: https://github.com/astral-sh/ruff/releases/tag/0.17.8, https://docs.astral.sh/ruff/default-rules/
- Pydantic mypy plugin: https://pydantic.dev/docs/validation/latest/integrations/dev-tools/mypy/
