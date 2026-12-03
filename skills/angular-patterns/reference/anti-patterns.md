# Anti-patterns

Severity levels: the report-format skill.

Contents: security (sanitization, the DOM, templates, CSP, XSRF, SSRF, the server engine), HTTP, signals and effects, RxJS, change detection, server rendering, and routing.

## `sanitizer.bypassSecurityTrustHtml(value)` on a value that may be untrusted

`failure`. Trusting a value that might be malicious introduces a vulnerability, and every `bypassSecurityTrust*` method exposes the app to XSS with untrusted data. Let Angular sanitize, or `DomSanitizer.sanitize` with the right `SecurityContext`.

## `[innerHTML]="userInput"`

`failure`. Binding a value an attacker might control into `innerHTML` normally causes an XSS vulnerability. Bind text, or sanitize the value first.

## `this.el.nativeElement.innerHTML = ...` or `document.querySelector(...)`

`warning`. Angular's sanitization doesn't cover direct DOM access, and `ElementRef.nativeElement` is the last resort. Use templates and data binding, and `DomSanitizer` where direct access can't be avoided.

Enforced by: `@angular-eslint/no-global-document`, off by default, for the global `document` only.

## `<%= userInput %>` inside an Angular template

`failure`. Templates are trusted and run as code, so building one from user input is template injection. Keep templates static, and ship the AOT compiler's output in production.

## `const nonce = 'abc123'` as the CSP nonce for every response

`failure`. Nonces must be unique per request and unguessable. Generate one per response, and don't use `autoCsp` with server-side rendering, which doesn't support it.

## `withNoXsrfProtection()`, or two apps sharing the `XSRF-TOKEN` cookie name

`warning`. `HttpClient` copies the `XSRF-TOKEN` cookie into an `X-XSRF-TOKEN` header on requests other than `GET` and `HEAD`, and the backend must check it. Turning that off, or sharing a cookie name between apps, makes the protection ineffective. Give each app a unique cookie name.

## `new AngularNodeAppEngine()` with no `allowedHosts`, or `trustProxyHeaders` with no trusted proxy

`warning`. The docs recommend an explicit host allowlist and call a permissive one a security risk. Enable `trustProxyHeaders` only behind a trusted proxy, since otherwise attackers spoof the headers for SSRF.

## `http.get(userSuppliedUrl)` during server rendering

`failure`. On the server, Undici doesn't enforce browser CORS checks and allows headers browsers forbid. Validate user-influenced URLs against an allowlist, and forward credential headers only to trusted origins.

## `provideHttpClient(withXhr())` in a server-rendered app

`failure`. The server's `xhr2` library can forward `Authorization` headers on cross-origin redirects, and XHR on the server is to be removed in Angular 23. Use the default fetch backend on the server.

## `const user$ = http.get(...)` subscribed in two places

`warning`. Each subscription sends its own request. Subscribe once and share the result.

## `this.http.post(url, body)` never subscribed

`failure`. A mutation request isn't sent until something subscribes. Subscribe to it.

## `await firstValueFrom(this.http.get(url))` with cleanup in `finally`

`warning`. When Angular aborts an in-flight request, the promise never settles and the `finally` block never runs. Don't rely on that `finally` for cleanup.

## `http.get<User>(url)` trusted as a `User`

`warning`. The type parameter is an assertion, and `HttpClient` doesn't check the response matches it. Validate the response where its shape matters.

## `req.body.items.push(x)` in an interceptor

`warning`. Request and response bodies aren't protected from deep mutation. Change a request through `req.clone({ ... })`.

## `withHttpTransferCacheOptions({ includeHeaders: ['Authorization'] })`

`warning`. Cached responses are serialized into the page's HTML. Keep auth tokens out of `includeHeaders`, set `includeRequestsWithAuthHeaders` only when auth headers don't change the response, keep `maxResponseBodySize` small, and don't give a resource that loads user-specific data an `id`.

## `effect(() => this.copy.set(this.source()))`

`warning`. Propagating state with an effect risks `ExpressionChangedAfterItHasBeenChecked` errors, circular updates, and extra change detection cycles. Use `computed()` for derived values and `linkedSignal()` for values that are derived and also set by hand.

## `effect(async () => { await load(); use(this.filter()) })`

`warning`. The reactive context is active only for synchronous code, so reads after an `await` aren't tracked. Read every signal before the first `await`.

## An effect that starts a request or timer with no `onCleanup`

`warning`. A long-running operation must be cancelled when the effect is destroyed or runs again. Register the cancel with the `onCleanup` callback.

## `effect(..., { manualCleanup: true })` never destroyed

`warning`. The effect outlives its context. Keep the `EffectRef` and call `destroy()` when it's no longer needed.

## `afterRenderEffect(() => ...)` with no phase

`warning`. With no phase, callbacks run in the `mixedReadWrite` phase, which can cause extra DOM reflows. Give each callback its phase, and never read the DOM in `write` or write it in `read`.

## `this.items().push(item)` on a signal's array

`warning`. Read-only signals don't prevent deep mutation of their value. Replace the value instead of mutating it.

## `toSignal(obs$)` called in a getter or a loop

`warning`. Each call creates a subscription. Call it once per observable, give it an `initialValue` where `undefined` before the first emission would break the reader, and expect an observable's error to throw when the signal is read.

## `obs$.subscribe(...)` never torn down

`warning`. A subscription that outlives its component leaks. Pipe it through `takeUntilDestroyed()`, passing a `DestroyRef` outside an injection context.

Enforced by: `@angular-eslint/no-implicit-take-until-destroyed`, off by default, for the missing `DestroyRef` only.

## `if (this.isOpen)` on a signal, without calling it

`warning`. A signal is a function, so the condition is always true. Call it, `this.isOpen()`.

Enforced by: `@angular-eslint/no-uncalled-signals`, off by default.

## `this.user.name = 'x'` on an `OnPush` input

`warning`. Angular compares inputs with `Object.is`, so a mutation in place triggers no check. Pass a new object.

## `window`, `document`, `navigator`, or `location` in code that renders on the server

`failure`. A server-rendered app can't use browser globals. Run browser-only code in `afterNextRender` or `afterEveryRender`, which skip the server, and inject the `DOCUMENT` token for the document.

Enforced by: `@angular-eslint/no-global-document`, off by default, for `document` only.

## `document.body.appendChild(el)` before hydration

`warning`. The server's HTML must not change before the client hydrates it, and direct DOM manipulation is the most common cause of hydration errors. Treat a component that breaks hydration as a bug, and defer third-party scripts until after hydration.

## `{ provide: REQUEST_ID, useValue: crypto.randomUUID() }` on the server

`failure`. Top-level provider values are set once when the server parses the app, so every request shares them. Use `useFactory` for a value per request.

## `canActivate: [authGuard]` as the only access check

`failure`. Client-side guards are never the sole access control. Enforce access on the server too.

## A guard that returns `false` and then calls `router.navigate`

`warning`. Return a redirect, such as a `RedirectCommand`, instead of navigating from the guard. A guard must emit a value, and an empty observable ends navigation with an `EmptyError`.

## `resource({ loader: () => save(...) })`

`warning`. `resource` and `httpResource` are for reads, not mutations. Send mutations through `HttpClient`.

## `@Pipe({ pure: false })`

`warning`. Impure pipes carry a significant performance penalty. Keep pipes pure unless there's no other way.

Enforced by: `@angular-eslint/no-pipe-impure`, off by default.

## `@Output() click = new EventEmitter()`, or an output named `onSave`

`warning`. An output named like a DOM event collides with the native event, and output names don't start with "on". Name it for the action.

Enforced by: `@angular-eslint/no-output-native` and `@angular-eslint/no-output-on-prefix`, on by default in `tsRecommended`.
