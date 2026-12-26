# Anti-patterns

Severity rubric: `skills/report-format`, and for security findings the practices.md entry on severity.

Contents: injection and sinks (SQL, HTML, strings run as code, URLs, redirects, SSRF, shell commands, file paths, deserializers, XML parsers, regexes), sessions and CSRF (web storage, CSRF defenses, `GET`, double-submit, `Origin`), CSP and CORS, secrets and cookies, session IDs, JWTs (`alg`, keys, secrets, claims, `exp`, revocation), access and input (object permissions, mass assignment, response fields, errors, uploads, body size, auth limits, password hashing), cryptography (random values, cipher modes), headers (`Host`, CR and LF), and LLM and agent code (prompts, model output, tools, context, client state, limits).

## A value concatenated into a SQL string

`failure`. Concatenating untrusted values into a query, even admin-only input or a value read back from the database, is SQL injection, and so is building it before preparing it. Bind values as parameters through the database API or the ORM's query API. A parameter can't stand for a table, a column, or `ASC`/`DESC`, so map those from a fixed, application-owned list.

Enforced by: CodeQL `js/sql-injection`, `py/sql-injection`, `java/sql-injection`, `go/sql-injection`, on by default.

## Untrusted HTML in an HTML sink

`failure`. Writing user-controlled HTML through a raw-HTML sink, such as the DOM's HTML properties or a framework's raw-HTML escape hatch, a Markdown renderer's output included, is XSS. Render it as text through the framework's default escaping, or sanitize it first with a maintained HTML sanitizer, kept patched.

Enforced by: CodeQL `js/xss` and `js/xss-through-dom`, on by default.

## A string run as code

`failure`. A call that compiles or evaluates a string runs whatever the string holds. Pass a function or call fixed code, and keep untrusted values as data inside it.

## A user-supplied URL in `href`, `src`, or `action`

`failure`. A `javascript:` or unchecked `data:` URL runs script. Allow `http` and `https` only, checked on the parsed URL.

Enforced by: CodeQL `js/incomplete-url-scheme-check`, on by default, for a check that misses a scheme.

## A redirect to a user-supplied URL

`warning`. An unvalidated redirect is an open redirect. Map a short name or ID to the URL on the server, or compare the parsed scheme, host, and port against an allowlist, and never match by prefix or suffix.

Enforced by: CodeQL `js/client-side-unvalidated-url-redirection`, `js/server-side-unvalidated-url-redirection`, `py/url-redirection`, `java/unvalidated-url-redirection`, on by default.

## A request to a user-supplied URL from the server

`failure`. It's server-side request forgery, which can reach internal services and cloud metadata at `169.254.169.254`. Don't accept a complete URL from the user: match the host against an allowlist, build the request yourself, and turn off following redirects.

## A shell command built from a string that holds untrusted input

`failure`. A command string handed to a shell lets the input add commands of its own. Call a library API in place of the command where one exists. Otherwise run the program with each argument as a separate element, never through a shell, put `--` before operands when the command supports it, and allowlist the command and its arguments, since separating them doesn't validate them.

Enforced by: CodeQL `js/command-line-injection`, `py/command-line-injection`, `java/command-line-injection`, `go/command-injection`, on by default.

## A file path built from request input

`failure`. Stripping `../` doesn't stop traversal, and many join functions drop the base directory when the second argument is absolute. Look the name up in an allowlist where you can. Otherwise join it to a fixed base, resolve it to an absolute, normalized path, check it's inside the base by path components, and use that checked path. Check every archive entry name the same way before extracting it.

Enforced by: CodeQL `js/path-injection`, `py/path-injection`, `java/path-injection`, `go/path-injection`, on by default.

## Untrusted data passed to a native deserializer

`failure`. A language's native object format, or a YAML or XML loader that builds any type the data names, can run code while it builds objects, and some can't be secured at all. Parse untrusted data as a data-only format such as JSON, use the library's safe loader, and never let the data choose the type it becomes.

Enforced by: CodeQL `js/unsafe-deserialization`, `py/unsafe-deserialization`, `java/unsafe-deserialization`, on by default.

## An XML parser with DTDs or external entities on for untrusted input

`failure`. An external entity can expose local files, cause SSRF, or exhaust resources. Disable DTDs, or at least external entities, and keep XInclude off. Treat a security setting the parser doesn't support as a failure, and never go on parsing with partial hardening.

Enforced by: CodeQL `js/xxe`, `py/xxe`, `java/xxe`, on by default.

## A regex with nested or ambiguous quantifiers, or one built from input

`warning`. A pattern such as `(a+)+$` backtracks for exponential time on crafted input, and a pattern built from user input lets the caller supply one. Remove the ambiguity, or bound the length of the strings it matches, and never build a pattern from user input.

Enforced by: CodeQL `js/redos`, `js/polynomial-redos`, `py/redos`, on by default.

## A session token or JWT in `localStorage` or `sessionStorage`

`failure`. Script can read web storage, so one XSS steals the token. Put session tokens in `HttpOnly; Secure; SameSite=Strict` cookies, or `Lax` where cross-site links must keep the session, or keep tokens behind a backend-for-frontend.

## A state-changing request on cookie auth with no CSRF defense

`failure`. With a session cookie, any site can make the browser send the request. Use the framework's built-in protection; otherwise a synchronizer token, a signed double-submit cookie, or a required custom header. A modern-browser-only app may rely on Fetch Metadata (`Sec-Fetch-Site`), with an `Origin` check as the mandatory fallback. `SameSite` is defense in depth, never the defense. A JSON-only API that rejects the three simple content types (`application/x-www-form-urlencoded`, `multipart/form-data`, `text/plain`) is partly mitigated, but not fully protected on older browsers.

Enforced by: CodeQL `js/missing-token-validation`, `py/csrf-protection-disabled`, `java/spring-disabled-csrf-protection`, in the `default` suite, for missing or disabled protection.

## A state-changing `GET`

`warning`. RFC 9110 defines GET, HEAD, OPTIONS, and TRACE as safe methods, and `SameSite=Lax` doesn't stop a cross-site GET. Use POST, PUT, PATCH, or DELETE.

## A double-submit token compared with its cookie only

`warning`. The naive double-submit pattern is bypassed by anyone who can write a cookie on the domain. Use a signed double-submit token, an HMAC bound to the session, read from a header or form field.

## An `Origin` check that allows `null` or a missing header

`warning`. A missing `Origin` or `Origin: null` is no evidence of a same-origin request, and an attacker can create a `null` context. Reject the request when neither `Origin` nor `Referer` names the target origin.

## `'unsafe-inline'` with no nonce or hash, or `'unsafe-eval'`

`warning`. `'unsafe-inline'` defeats most of a CSP, and `'unsafe-eval'` still works beside a nonce or hash. Replace `'unsafe-inline'` with a nonce or hash policy, and refactor code that builds and runs strings into static functions.

## An HTML response with no `Content-Security-Policy`

`warning`. Send the header on every HTML response, not only the index page.

## A fixed or reused CSP nonce

`warning`. A nonce must be different for every response and unpredictable, set by the template engine, not added to every `<script>` by middleware, which would bless injected scripts too.

## `Access-Control-Allow-Origin: *` on an endpoint that reads or mutates user data

`warning`. Lock it to an exact-match allowlist of trusted origins, never `null`, with `Vary: Origin` when the value depends on the request. A credentialed request never takes `*`. A wildcard is fine only on a truly public, unauthenticated, read-only API.

Enforced by: CodeQL `js/cors-misconfiguration-for-credentials` and `js/cors-permissive-configuration`, on by default.

## A hardcoded secret, or a committed `.env`

`failure`. A token, key, or password in source or in a committed `.env` is leaked to everyone with the repo. Load it from a secrets manager or the environment, keep `.env*` in `.gitignore`, and scan with gitleaks. A secret already in history gets rotated (practices.md).

Enforced by: gitleaks `generic-api-key`, `private-key`, `jwt`, and the provider rules, on by default.

## An auth or session cookie without `HttpOnly`, `Secure`, or an explicit `SameSite`

`warning`. Without `HttpOnly` script can read it, without `Secure` it crosses plain HTTP, and the browser default for `SameSite` varies. Set all three, `SameSite=Strict` where possible, else `Lax`; `SameSite=None` requires `Secure`.

Enforced by: CodeQL `js/clear-text-cookie`, `js/client-exposed-cookie`, `py/insecure-cookie`, `py/client-exposed-cookie`, `java/insecure-cookie`, on by default.

## A session ID kept across login or a privilege change

`failure`. It allows session fixation. Regenerate the session ID at login and on every privilege change, and destroy the old one.

## A session ID in the URL

`warning`. It leaks through links, logs, history, and bookmarks. Exchange session IDs only in cookies.

## A JWT parser that accepts `alg: none`, or lets the token pick the algorithm

`failure`. A forged token passes. Hardcode the accepted algorithms, and don't mix public-key and MAC algorithms for one key.

Enforced by: CodeQL `js/jwt-missing-verification` and `java/missing-jwt-signature-check`, on by default.

## A JWT verification key taken from the token header

`failure`. `jku`, `x5u`, `jwk`, and an unchecked `kid` let the sender choose the key. Use keys established out of band, such as a pinned key or the issuer's `jwks_uri`, and validate `kid` before a lookup.

## A weak HMAC secret for JWTs

`failure`. A guessable secret can be cracked offline. Generate it with a cryptographically secure generator, at least as long as the hash output (256 bits for HS256, per RFC 7518), never a password.

## Decoded JWT claims used without verification

`failure`. Verify the signature, then `exp`, `iss`, and `aud`, and reject a token missing `iss` or `aud`. Never trust decoded claims as auth.

## A JWT with no `exp`

`failure`. A stolen token works forever. Set a short expiry.

## A high-stakes JWT session with no revocation

`warning`, at least. Without a server-side check, logout and compromise can't end the session. Keep a deny list keyed on `jti` and `iss`, or a token status list.

## A missing object-level permission check

`failure`. Looking an object up by an ID from the request, without checking the caller may act on it, lets anyone read or change another user's data. Check access for each object, or look it up within the caller's own records.

## Request input bound straight to a model

`failure`. Mass assignment lets the caller set fields the developer never meant to expose, such as a role, and a filter built from arbitrary request keys does the same for queries. Bind to an input object, or allowlist the fields; a blocklist isn't enough.

## A response that returns more fields than the caller may see

`warning`. Serializing a whole record exposes fields the caller shouldn't read. Select or serialize only the fields the caller may see.

## A stack trace or error detail in a response

`warning`. It tells an attacker about the system. Log the details on the server and return a generic error.

## An upload checked by extension or `Content-Type` alone

`warning`. Both are set by the client. Allowlist extensions after decoding the filename, check the content, rename the file, set a size limit at both the web server and the application, and store it outside the webroot or on another host, in a non-executable location.

## A request body parsed with no size limit

`warning`. A large body exhausts memory before any schema check runs. Apply request size limits before buffering or parsing, and set parser limits such as maximum depth.

## A login, reset, or signup that leaks or never limits

`warning`. Rate-limit auth endpoints, password reset, and account enumeration vectors, counting failures per account, and answer with the same response whether or not the account exists.

## A password hashed with a fast hash or a custom scheme

`failure`. A fast hash such as SHA-256 is cracked offline. Use the framework's default hasher where it's modern, else Argon2id with at least 19 MiB of memory, 2 iterations, and 1 degree of parallelism.

## A token, key, or ID made with a non-cryptographic random generator

`failure`. A non-cryptographic generator's output can often be guessed, so a reset token, session ID, or key made with it can be predicted. Use the platform's cryptographically secure generator, and don't rely on a UUID's randomness unless its library documents it as secure.

Enforced by: CodeQL `js/insecure-randomness`, on by default.

## ECB mode, or a cipher mode with no authentication

`warning`. Use an authenticated mode, GCM or CCM, wherever the library offers one, and ECB never outside very specific circumstances. With only CTR or CBC, add separate authentication such as Encrypt-then-MAC.

Enforced by: CodeQL `js/weak-cryptographic-algorithm`, `py/weak-cryptographic-algorithm`, `java/weak-cryptographic-algorithm`, on by default.

## An absolute URL built from the `Host` header

`warning`. The client chooses `Host` and `X-Forwarded-*`, so a password reset link can point at an attacker's site. Build absolute URLs from configuration, and accept only the hostnames the app serves.

## CR or LF in a header value

`warning`. A value with CR, LF, or NUL can split the response. Reject it rather than stripping the characters.

## Untrusted text in a system prompt or a tool description

`failure`. Text there governs the model's behavior, so whoever writes it can bypass the app's restrictions. Keep trusted instructions separate from untrusted data, and enforce every restriction in code, since labels and prompt wording are no boundary.

Enforced by: CodeQL `js/system-prompt-injection`, on by default.

## Model output passed to a shell, a query, HTML, or code evaluation

`failure`. Prompt injection can steer the output, so it's untrusted input at every downstream use. Give it the sink's own defense: an argument array, a bound parameter, context-aware output encoding, and never running it as code. Filtering the output for keywords isn't enough.

## An agent tool with more reach than its task, or no approval before an irreversible action

`failure`. Grant each agent only the tools its task needs, and enforce authorization in the code that runs the tool, outside the agent's context. Require a human approval bound to the exact action before a high-impact or irreversible one; a prompt that asks for review doesn't stop execution.

## A secret or a credential in a prompt or the agent's context

`failure`. A system prompt can leak, so it's never a secret and never a security control. Keep credentials in the systems the model can't reach, and keep sensitive data out of the agent's context.

## Conversation history from the client, or agent settings from the repo, trusted as state

`warning`. Both are untrusted input. Keep the history on the server, treat agent configuration committed to a repository as untrusted, and re-check authorization for every action at execution time against the caller's current permissions.

## An agent loop with no token, cost, or retry limit

`warning`. An unbounded loop runs up API and compute costs. Enforce token, cost, retry, and tool-chain limits per session and per user.
