# Anti-patterns

Severity levels: the report-format skill.

- Asserting on internal method names, state variable values, or how often a private function was called: `failure`. Assert on what the code produces: return values, rendered output, emitted events, side effects.
- An async assertion without `await`: `failure`. Await every `expect` on a Promise, every `findBy` query, and every `waitFor` call.
- A test with no assertion, or whose assertion is always true or always false: `failure`. It can't fail, so it catches nothing. Assert on the behavior under test.
- An expected value that comes from the code under test, or from its helpers: `failure`. The test passes whatever that code returns. Write the expected value by hand.
- A test only a deliberate decision can break, such as one asserting a constant's value: `warning`. It fails on a planned change and misses bugs. Test what follows from the decision: with a limit of 5 retries, a failing call is tried 6 times and no more.
- A test that looks for text in a script instead of running it: `warning`. The text can be there while the script fails. Run the script, then assert on its output, its exit code, or what it changed. A check that two files agree, such as a version kept in both, is a valid test.
- A test copied from another with only its inputs changed, or one asserting the same condition more than once: `warning`. Merge the copies into one table-driven or parametrized test, one row per input.
- A mutable variable declared once and reset in `beforeEach`: `warning`. Initialize it fresh inside each test, or use a factory function.
- `vi.mock` / `jest.mock` on every import the subject uses: `warning`. For complex coordination logic, write integration tests or tests closer to the boundary.
- A large snapshot for behavior logic: `warning`. Keep snapshots for stable serialized output and test behavior with specific assertions.
- Only happy-path tests for a function that takes user input, external data, or optional parameters, except what `reference/coverage-and-skip.md` exempts: `warning`. Add at least one test each for `null`/`undefined`, an empty collection, the maximum allowed value, and the error path.
- A test that calls a real network endpoint: `failure` in CI. Mock HTTP at the network layer (MSW, `nock`, `httpretty`), not by mocking individual client methods.
