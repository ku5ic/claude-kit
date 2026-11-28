# Beans and configuration

## Injection

- The Spring team advocates constructor injection, with setter injection for optional dependencies.
- The class annotated `@SpringBootApplication` goes in a root package above the other classes. The docs discourage the default package, since component scanning would then read every class in every jar.

## Configuration properties

- A `@ConfigurationProperties` class with a single parameterized constructor binds through it, and so does a record with one constructor. `@ConstructorBinding` is needed only to pick one of several constructors. Since 3.0 it isn't needed on the type.
- To opt out of constructor binding, annotate the constructor `@Autowired` or make it private.

## Proxies

`@Transactional`, `@Async`, and `@Scheduled` work through a proxy by default, so only calls coming through the proxy are intercepted.

- A call from one method to another in the same class skips the proxy. A self-invoked `@Transactional` method runs with no transaction, and a self-invoked `@Async` or `@Scheduled` one isn't intercepted either.
- Don't rely on `@Transactional` in a `@PostConstruct` method, and don't combine `@Async` with a lifecycle callback.
- `@Transactional` goes on public methods. Since Framework 6.0, protected and package-visible methods work too with class-based proxies. An interface-based proxy needs the method public on the interface.
- AspectJ mode intercepts self-invocation, when it's needed.

## Async and scheduled methods

- An `@Async` method returns `void`, `Future`, or `CompletableFuture`. An exception from a `void` one goes uncaught unless an `AsyncUncaughtExceptionHandler` is set.
- A `@Scheduled` method returns `void` and takes no arguments. Each instance of its class gets its own schedule.
- Since 3.2, on Java 21, `spring.threads.virtual.enabled=true` runs Tomcat, Jetty, and the `applicationTaskExecutor` on virtual threads.
