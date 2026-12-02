# Anti-patterns

Severity rubric: `skills/report-format`.

Contents: exposure (Actuator, H2, DevTools, the generated password, secrets), web security (CSRF, CORS, request rules, method security, passwords, binding, SpEL), proxies and transactions, beans and executors, data access, the default package, and tests.

## `management.endpoints.web.exposure.include` widened with no security

`failure`. Only `health` is exposed by default, since endpoints can hold sensitive information. Before exposing more, check what each holds and put them behind a firewall or Spring Security. A custom `SecurityFilterChain` makes Boot's auto-configuration back off, including the rule that secured every actuator but `health`.

## `spring.h2.console.enabled=true` in production

`failure`. The H2 console is for development only, has no CSRF protection, and uses frames; disabling CSRF or allowing frames in production may create severe security risks.

## DevTools forced on, or remote DevTools enabled, in production

`failure`. Running DevTools in production is a security risk, and remote support must never be enabled on a production deployment.

## The generated security password in production

`failure`. Boot's generated password is for development use only. Configure security before running in production.

## A secret in `application.properties`

`warning`. Boot has no built-in property encryption, and environment variables have drawbacks for secret values. Store credentials in something like Spring Cloud Vault.

## `http.csrf(csrf -> csrf.disable())` in a browser-facing app

`warning`. Keep CSRF protection for any request a browser can make; disable it completely only for a service used by non-browser clients.

Enforced by: Find Security Bugs `SPRING_CSRF_PROTECTION_DISABLED`, on once the plugin is added; SonarQube `S4502`, in the default Sonar way profile.

## `allowCredentials(true)` with a broad set of origins

`warning`. Credentialed CORS establishes a high level of trust with the configured domains and exposes cookies and CSRF tokens. List a finite set of origins.

Enforced by: Find Security Bugs `PERMISSIVE_CORS` for `allowedOrigins("*")`, on once the plugin is added; SonarQube `S5122` for a `*` origin, in the default Sonar way profile.

## `authorizeHttpRequests` with no final `anyRequest()` rule

`warning`. Rules apply in order, first match only. End with a rule that denies or authenticates everything else, so a forgotten endpoint is closed.

## `@PreAuthorize` relied on for every method

`warning`. With annotation-based method security, an unannotated method isn't secured, and the Boot starter doesn't turn method security on. Declare a catch-all rule in `HttpSecurity` too.

## `NoOpPasswordEncoder`, or plain-text passwords

`failure`. Not secure. Use `DelegatingPasswordEncoder` with an adaptive function such as bcrypt, PBKDF2, scrypt, or argon2.

## Binding a request straight onto a JPA entity

`failure`. Entities generally aren't safe for web binding, since they hold more properties than the expected input. Bind to an immutable object, or set `allowedFields`.

## `new SpelExpressionParser().parseExpression(userInput)`

`failure`. Evaluating an expression from an untrusted source can grant it arbitrary code execution, and `StandardEvaluationContext` must never evaluate one. Don't evaluate untrusted expressions.

Enforced by: Find Security Bugs `SPEL_INJECTION`, on once the plugin is added.

## A self-invoked `@Transactional` or `@Async` method

`warning`. In proxy mode, the default, a call from inside the same class skips the proxy, so the annotation does nothing. AspectJ mode intercepts self-invocation.

Enforced by: SonarQube `S6809`, in the default Sonar way profile.

## `@Transactional` or `@Async` used from a `@PostConstruct` method

`warning`. The proxy isn't ready during initialization, and `@Async` can't be combined with a lifecycle callback.

## A checked exception expected to roll back a `@Transactional` method

`warning`. Any `RuntimeException` or `Error` rolls back, and a checked `Exception` doesn't. The docs advise `rollbackOn = ALL_EXCEPTIONS`, settable globally on 6.2+.

## `@Transactional` on an interface method

`warning`. Annotations on interfaces aren't inherited, so in AspectJ mode the aspect isn't applied, and the annotation may be silently ignored until a rollback test shows it. The Spring team recommends annotating methods of the concrete class.

## A `void` `@Async` method with no `AsyncUncaughtExceptionHandler`

`warning`. Its exception is uncaught and can't reach the caller. Return a `CompletableFuture`, or set the handler.

## A prototype-scoped bean injected into a singleton

`warning`. Injection happens once, when the singleton is created, so it keeps one instance. Use method injection to get a new one each time.

## A `ThreadPoolTaskExecutor` with the default unbounded queue

`warning`. Tasks can pile up until an `OutOfMemoryError` when every pool thread is busy, and an unbounded queue makes the max pool size have no effect. Set a queue capacity.

## `spring.jpa.open-in-view` left unset

`warning`. It defaults to `true`, keeping the `EntityManager` bound for the whole request so web views can lazy-load, and Boot logs a warning at startup until the property is set. Set it, `false` unless the views need it.

## A `like` query built from unsanitized input, or `JpaSort.unsafe` with it

`warning`. Wildcards in the value let an attacker select more rows, and `JpaSort.unsafe` admits function calls in an `ORDER BY`. Sanitize the value, and keep user input out of `JpaSort.unsafe`.

## The main class in the default package

`warning`. Scanning then reads every class in every jar, and Boot warns the context is unlikely to start. Put it in a root package above the other classes.

## `@SpringBootTest(webEnvironment = RANDOM_PORT)` with `@Transactional`

`warning`. The client and server run in separate threads, so the server's transaction doesn't roll back after the test. Clean up the data another way.
