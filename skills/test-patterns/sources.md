# test-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Vitest: https://vitest.dev/
- Jest: https://jestjs.io/
- React Testing Library: https://testing-library.com/docs/react-testing-library/intro/
- Testing Library guiding principles: https://testing-library.com/docs/guiding-principles/
- Playwright: https://playwright.dev/
- pytest: https://docs.pytest.org/en/stable/
- pytest-django: https://pytest-django.readthedocs.io/
- Kent C. Dodds (Testing Trophy): https://kentcdodds.com/blog/the-testing-trophy-and-testing-classifications
- Martin Fowler (Test Pyramid): https://martinfowler.com/articles/practical-test-pyramid.html
- MSW: https://mswjs.io/
- fast-check: https://github.com/dubzzz/fast-check
- hypothesis: https://hypothesis.readthedocs.io/en/latest/

### Version notes

Checked: 2026-12-20 against https://pypi.org/project/pytest/, https://playwright.dev/docs/release-notes, https://docs.pytest.org/en/stable/changelog.html, https://vitest.dev/guide/migration, https://mswjs.io/docs/migrations/2.x-to-3.x and the npm registry

- Vitest 5.1.2 (2026-11-25), MSW 3.0.12 (2026-12-19), Playwright 1.66.1 (2026-12-18), pytest 9.2.0 (2026-10-27), Jest 30.5.2: no guidance change. No pattern here depends on what Playwright 1.65 and 1.66 or pytest 9.2 changed. https://github.com/vitest-dev/vitest/releases, https://github.com/mswjs/msw/releases
- Vitest 5 (5.0.0 on 2026-09-03, latest 5.1.0): `vi.mock` / `vi.unmock` / `vi.hoisted` must be top-level, `clearMocks` defaults to true, automocked modules return `undefined` in browser mode. None of the patterns in `reference/vitest-and-jest.md` depend on the old behavior.
- MSW 3 (latest 3.0.4): `http` and `HttpResponse` now import from `msw/http`. MSW 2 had replaced `rest` and the `req, res, ctx` signature with them.

Older guidance removed 2026-11-26; see git history.

### Left to linters

Checked: 2026-11-11 with ruff 0.17.4 defaults (`uvx ruff check --isolated`, no config, no `--select`; the default `PT` set is `PT010`, `PT014`, `PT020`, `PT025`, `PT026`, `PT031`), ESLint 10.14.0 with `js.configs.recommended` from `@eslint/js` 10.0.1, and TypeScript 7.0.2 (`tsc --strict --noEmit`), on probe `test_*.py`, `.test.js`, and `.test.ts` files. No rule was dropped, because no default check reported any test-patterns rule.

Not caught by defaults, so kept: an unawaited `expect(...).resolves`, `findBy*`, or `waitFor` (neither ESLint nor tsc flags a floating promise), a `.then` chain in a test, `findBy*` inside `waitFor`, a mutable variable reset in `beforeEach`, a `unittest.TestCase` subclass in a pytest codebase (`PT009` and `PT027` are off), `parametrize` without `id`s, a `session`-scoped fixture holding mutable state, `os.environ` set without `monkeypatch`, unseeded `random` and `time.time()` in a test (`S311` is off), a real network call in a test, an unawaited coroutine in an async test.

## reference/anti-patterns.md

### References

- Testing Library guiding principles: https://testing-library.com/docs/guiding-principles/
- Kent C. Dodds (avoid testing implementation details): https://kentcdodds.com/blog/testing-implementation-details
- Vitest async handling: https://vitest.dev/guide/common-errors
- MSW: https://mswjs.io/
- Test smells catalog: https://testsmells.org/pages/testsmells.html
- Go wiki, table-driven tests: https://go.dev/wiki/TableDrivenTests

### Claims

- A test with no assertion ("Unknown Test"), one whose assertion is always true or always false ("Redundant Assertion"), and one asserting the same condition more than once ("Duplicate Assert"): https://testsmells.org/pages/testsmells.html
- Copy-pasted tests become one table-driven test, each row a complete case with inputs and expected results: https://go.dev/wiki/TableDrivenTests
- An expected value the code under test computes ("Mirror assertion"), a test only an intentional decision can fail ("change detector"), and a test that a script contains a line ("Behavior, not text"), checked 2026-12-24 at superpowers v7.1.0: https://github.com/obra/superpowers/blob/522986da/skills/test-driven-development/writing-good-tests.md
- A check that two files agree is a valid test: kit choice, since it fails when only one of them changes.

## reference/playwright.md

### References

- Playwright: https://playwright.dev/
- Playwright locators: https://playwright.dev/docs/locators
- fast-check: https://github.com/dubzzz/fast-check
- hypothesis: https://hypothesis.readthedocs.io/en/latest/

### Claims

- fast-check for JavaScript / TypeScript, shrinking a failing case to a minimal counterexample: https://github.com/dubzzz/fast-check
- hypothesis for Python: https://hypothesis.readthedocs.io/en/latest/

## reference/principles.md

### Claims

- Martin Fowler's Test Pyramid and its granularity quote: https://martinfowler.com/articles/practical-test-pyramid.html
- Kent C. Dodds's Testing Trophy and its confidence quote: https://kentcdodds.com/blog/the-testing-trophy-and-testing-classifications

## reference/pytest.md

### References

- pytest: https://docs.pytest.org/en/stable/

## reference/react-testing-library.md

### References

- Testing Library queries: https://testing-library.com/docs/queries/about/
- Testing Library guiding principles: https://testing-library.com/docs/guiding-principles/
- userEvent: https://testing-library.com/docs/user-event/intro

## reference/vitest-and-jest.md

### References

- Vitest: https://vitest.dev/
- Jest: https://jestjs.io/
- Jest matchers: https://jestjs.io/docs/expect
- MSW: https://mswjs.io/

### Claims

- Vitest v5.x, a Jest-compatible API, needs only the Vite transform pipeline: https://vitest.dev/
- Jest as the default for a project without a Vite-based build: https://jestjs.io/
- MSW intercepts with a Service Worker in the browser and a Node interceptor in tests: https://mswjs.io/
