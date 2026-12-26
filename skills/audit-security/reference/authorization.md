# Authorization

## The endpoint table

`endpoints.tsv` starts with the header `method`, `path`, `handler`, `caller`, `owner`, `reason`, tab-separated.

- An endpoint is anything outside code can call: an HTTP route, a GraphQL query or mutation, an RPC method, a WebSocket or webhook handler, a server action. A route whose methods have different checks gets one row per method. `method` is `any` when the code accepts every method.
- `handler` is the `file:line` of the function that runs.
- `caller` is the `file:line` of the check on who can call it: a login, a role, a signature. `owner` is the `file:line` of the check on whose data it touches, such as a query filtered by the user. Write `none` when there is no such line. If the check could sit outside the repo, such as in a gateway or a settings file that isn't there, the finding stands, and the request that would settle it goes under "Needs a runtime check".
- A page with no handler function uses the line that registers it.
- `reason` is empty unless a column is `none` and that's fine: a health check, a login page, public data.
- Take the rows from where routes are registered, so a handler nobody reviewed still gets one. Compare the count of rows with the count of registrations, and name a registration built at run time, which a read can't expand, in the report.
- For `branch`, list the endpoints whose route, handler, or check the change touches.

## The check

- Every request is checked on the server, not most of them. One unchecked path is the finding.
- The finding quotes the line that enforces the check. For middleware or a decorator, quote it and the line applying it to this route.
