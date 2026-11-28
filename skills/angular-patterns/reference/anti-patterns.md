# Anti-patterns

Severity rubric: `skills/report-format`.

## A `bypassSecurityTrust*` call on a value that may be untrusted

`failure`. The docs say trusting a value that might be malicious introduces a vulnerability.

## An attacker-controlled value bound to `innerHTML`

`failure`. The docs say it normally causes XSS.

## DOM access through `ElementRef.nativeElement` or `document`

`warning`. Angular's sanitization doesn't cover it, and the docs call `nativeElement` the last resort. Use the template, or `DomSanitizer.sanitize` when direct access can't be avoided.

## An `effect` that copies one signal into another

`warning`. The docs say it risks `ExpressionChangedAfterItHasBeenChecked` errors and circular updates. Use `computed()` or `linkedSignal()`.

## `@for` tracking the item itself, or `$index` over a changing list

`warning`. Track a unique id.

## A subscription never torn down

`warning`. Use `takeUntilDestroyed`, which the docs say prevents the common RxJS memory leaks.

## An `OnPush` input mutated in place

`warning`. A mutation without a new reference triggers no check. Replace the object, or call `markForCheck()`.

## `window`, `document`, `navigator`, or `location` in code that renders on the server

`failure`. The docs say a server-rendered app can't use them. Use `afterNextRender` or `afterEveryRender` for browser-only code, and the `DOCUMENT` token for the document.

## `isPlatformBrowser` in a template, or DOM edits before hydration

`warning`. Both cause hydration mismatches. `ngSkipHydration` is a last resort.

## XSRF protection turned off

`warning`. `HttpClient` sends `X-XSRF-TOKEN` from the `XSRF-TOKEN` cookie on mutating same-origin requests, and the backend must check it. `withNoXsrfProtection()` turns that off.

## `AngularNodeAppEngine` without `allowedHosts`, or `trustProxyHeaders` with no trusted proxy

`warning`. The security guide requires `allowedHosts`, and allows `trustProxyHeaders` only behind a trusted proxy.
