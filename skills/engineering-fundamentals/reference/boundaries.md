# Boundaries

Where outside data enters, calls leave, and errors surface. A breach is a finding named by the line it fails.

- Parse outside input once, at the boundary, into typed values, so code past it never re-checks. Configuration and environment are outside input, parsed once at startup.
- A state the domain forbids can't be built. Flags combined into a status get the state machine row of [design-patterns.md](design-patterns.md).
- Every error path is deliberate. A handler that swallows the error is a `failure`. Cleanup that runs on the error path without handling the error is fine when cleanup is the goal.
- An error is wrapped with what was being attempted, and handled where something can act on it, never logged and rethrown at every layer.
- Every wait on a network, a process, or a lock has a timeout.
- Only an idempotent operation retries, with a cap and backoff.
- Logic stays pure and effects sit at the edges. No function changes global state its caller can't see.
