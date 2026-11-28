# Anti-patterns

Severity rubric: `skills/report-format`.

## `management.endpoints.web.exposure.include` widened with no security

`failure`. Only `health` is exposed by default, since endpoints can hold sensitive information. Before exposing more, the docs say to check what each holds and put them behind a firewall or Spring Security. A custom `SecurityFilterChain` turns off the auto-configured one that secured every actuator but `health`.

## The H2 console on in production

`failure`. The docs say `spring.h2.console.enabled` must not be `true` in production. The console has no CSRF protection, and disabling CSRF or allowing frames for it can create severe security risks.

## DevTools forced on, or remote DevTools enabled, in production

`failure`. The docs call running DevTools in production a security risk, and say never to enable remote support on a production deployment.

## CSRF disabled for a browser-facing app

`warning`. The docs recommend disabling CSRF protection completely only for a service used by non-browser clients.

## A self-invoked `@Transactional` or `@Async` method

`warning`. The call skips the proxy, so the annotation does nothing. AspectJ mode intercepts it.

## A `void` `@Async` method with no `AsyncUncaughtExceptionHandler`

`warning`. Its exceptions go uncaught.

## `spring.jpa.open-in-view` left unset

`warning`. It defaults to `true`, so database queries can run during view rendering, and Boot logs a warning at startup until the property is set.

## The main class in the default package

`warning`. Component scanning then reads every class in every jar.

## A secret in `application.properties`

`warning`. Boot has no built-in property encryption. The docs name Spring Cloud Vault for credentials, and note that environment variables have drawbacks for secret values.

## New code on `RestTemplate`

`info`. It's deprecated in favor of `RestClient` and will be removed.

## `@MockBean` or `@SpyBean`

`info` on 3.4 and 3.5, where they're deprecated. A compile error on 4.0, where they're removed. Use `@MockitoBean` and `@MockitoSpyBean`.
