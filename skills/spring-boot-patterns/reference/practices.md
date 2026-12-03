# Practices

From the Spring Boot, Spring Framework, and Spring Security reference docs.

## Constructor injection over `@Autowired` fields

`info`. The Spring team advocates constructor injection, so components can be immutable and required dependencies aren't `null`; setter injection is for optional ones.

Enforced by: SonarQube `S6813`, in the default Sonar way profile.

## `@ConfigurationProperties` bound through a constructor

`info`. A class with one parameterized constructor, or a record with one, binds through it; `@ConstructorBinding` only picks among several, and `@Autowired` or a private constructor opts out. It needs `-parameters` and `@EnableConfigurationProperties` or scanning, and doesn't work on a `@Component` or `@Bean`.

## `@Transactional` on a non-public method

`info`. Public methods are the norm. Since Framework 6.0, protected and package-visible ones work with class-based proxies; an interface-based proxy needs the method public on the interface.

## `@Scheduled` methods

`info`. One returns `void` and takes no arguments, and each instance of its class gets its own schedule, so create only one unless you mean it.

## `spring.threads.virtual.enabled=true`

`info`. On Java 21+, it runs the server and `applicationTaskExecutor` on virtual threads; Java 24+ is strongly recommended, and pinned virtual threads can lower throughput. Thread-pool properties stop having an effect, and the scheduler thread becomes a daemon, so set `spring.main.keep-alive=true`.

## `permitAll` over `web.ignoring()`

`info`. For static resources, permitting them with `permitAll` is the more secure approach than having the filter chain ignore them.

## `@PreAuthorize` over `@Secured`

`info`. `@Secured` is legacy, and `@PreAuthorize` supersedes it.
