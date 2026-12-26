# Change

How a code change is sized, shaped, and styled.

## 1. Size the fix to the defect

Applies to bug fixes, patches, and "make X work". Not to new features or to refactors requested as refactors.

- Before a fix, state the defect in one sentence and the minimal change that resolves exactly it, because minimal is measured against the defect.
- For an edit larger than that (more files, a new abstraction, an adjacent refactor, bundled cleanup), name the excess and its reason, because a broken abstraction can justify a bigger change. With no reason, ask.

## 2. Follow the existing pattern

- Before a new module, API shape, file, library, state approach, folder shape, or naming convention, read one instance of how this project already solves it and say in one sentence what it showed, because a change that ignores the project's way gets reworked. Then match it, or name the divergence and its reason; an option that diverges with no reason is ruled out. With no precedent, say there is none. A one-line fix needs no check.
- Before writing code, take the first option that holds, because the order puts the cheapest maintenance first. Not needed at all, already in the codebase, the standard library, a native platform feature, an installed dependency, one line, then the minimum new code.
- Before running a script, check the project defines it, because a guessed script name fails or runs something else.

## 3. Name the blast radius before editing shared code

- Before changing a shared component, utility, hook, type, or API contract, list its consumers and state the impact, because a small diff to a shared module is a wide change.

<!-- chat: skip -->

- `kit blast-radius <file> [symbol]` lists the consumers, because a text search misses imports it can't parse. It covers every language `kit code-graph` scans, when `ast-grep` is installed.

<!-- chat: end -->

- Name consumers you can't list quickly as a finding before the edit, because the reviewer should hear about that risk first.
- Take a change to a stored format, a schema, or a public API through expand, migrate, contract, each its own deploy, because a one-step change breaks whichever side deploys second. Old and new readers both work in between.

## 4. Dead code does not land

- Leave no commented-out code, unused import or export, orphaned file, or debug print, because version control already holds the history. Scaffolding requested or marked for the next step is the exception.
- Before deleting code whose purpose isn't plain, read its version history and the change that added it, and say why it existed, because it often guards a case nobody wrote down.

## 5. Style

<!-- chat: skip -->

- Change text with Edit, several calls in one message, never with a Python or `sed` script, because a script's edits are checked only after they land.

<!-- chat: end -->

- Match the file's and the project's style, and the framework's idioms, because a change that ignores the project's way gets reworked.
- Give names that say what the thing is, because readable code beats clever code. No Hungarian notation, no single letters outside loop indices.
- Write a comment only for a hidden constraint, an invariant, a bug workaround, or surprising behavior, because a comment nobody would miss only adds reading. One line. Never a restatement of the code or a decorative banner.
- Give a deliberate shortcut with a known ceiling (a global lock, an O(n^2) scan) a `shortcut:` comment naming the ceiling and the upgrade path, because a debt audit collects these comments.
- Use ASCII box characters only in a real diagram, because decoration adds characters and no meaning.

## 6. Scope

- In a feature change, refactor no unrelated code and restyle no working code, because a refactor mixed in hides the behavior change.
- Land a refactor that makes the change easy first, as its own plan step, its tests unchanged, because unchanged tests prove it changed nothing.
- Change no behavior in a refactor, and let the existing tests pass unchanged, because a test edited to match proves nothing about behavior. In UI, the look is behavior unless the user asked for a redesign.
- Handle a test that must change during a refactor by `skills/kit-rules/reference/evidence.md` section 2, because a silently adjusted assertion hides a break.
- When a task grows mid-way, confirm the new scope first, because the user approved the smaller task.
- Propose a split for a task bigger than the context can hold, because work that falls out of context gets redone wrong.

## 7. Price the cheapest option

- Include in a list of options the cheapest thing that could work (a config or data row, an extended entry, doing nothing), because the cheapest option is the one that goes unwritten. When it falls short, rule it out in one line.

## 8. Principles

Each principle is a test with an observable answer. A finding names the principle, the test it fails, and its concrete cost.

- KISS (keep it simple). Complexity that isn't obvious gets one sentence on why it earns its place, because each moving part adds maintenance. Of two designs that both work, the one with fewer moving parts wins.
- YAGNI (you aren't gonna need it). Add no code, config, parameter, or abstraction for a call site that doesn't exist yet, because a speculative need isn't a need.
- DRY (don't repeat yourself). One piece of knowledge, such as a rule, a constant, or a format, has one owner, and duplication along a stable axis gets merged. Copies with divergent lifecycles stay apart, because merging divergent copies couples unrelated changes.
- SOLID, one test per letter, because a finding needs a test, not an acronym:
  - S (single responsibility). A function, type, or module has one reason to change. It can be described in one sentence without "and".
  - O (open/closed). A new case, such as a kind, a format, or a provider, is added as new code or a new table row, not as an edit to a switch in several places.
  - L (Liskov substitution). An implementation works everywhere its interface or base type is accepted. No override that throws "not supported", rejects inputs the base accepts, or returns less than the base promises.
  - I (interface segregation). An interface holds only what its callers use. A caller that implements or mocks a method it never calls means the interface is too wide.
  - D (dependency inversion). Logic depends on a small interface it owns, not on a concrete database, clock, or HTTP client, and its caller passes the implementation in. No interface whose only implementation is its only caller; a second implementation or a test double justifies one.

## 9. What counts as over-engineering

Cut each of these, replaced by the first option in section 2's order that would do, because each is maintenance that buys nothing:

- Code the standard library, the language, or the platform already provides.
- A dependency doing what a few lines or an installed dependency already do.
- A re-implementation of a helper, type, or pattern already in the codebase.
- An interface with one implementation, a factory with one product, a config option for a value that never changes, a layer with one caller.
- A parameter always passed the same value, an option nothing sets, a branch no caller reaches.
- A wrapper that only forwards, a "for later" stub, code restating what the framework does.

Never cut input validation at a trust boundary, error handling that prevents data loss, security controls, or accessibility, because they look like excess and aren't.

## 10. Less code is the goal

Applies before writing out a long change, one concept across many files, or a repeated shape, by `skills/engineering-fundamentals/reference/metric-thresholds.md`.

- Take the first that shrinks the code, because the order puts the cheapest maintenance first. A language or platform feature, then the pattern `skills/engineering-fundamentals/reference/design-patterns.md` names for the signal, then new code.
- Keep a pattern only if it removes more lines than it adds across call sites that exist now, because otherwise it's the speculative abstraction section 9 cuts.
