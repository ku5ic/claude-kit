# Clients and controllers

## In place of older APIs

| Since                   | Use                                                    | In place of                                                                         |
| ----------------------- | ------------------------------------------------------ | ----------------------------------------------------------------------------------- |
| Boot 3.2, Framework 6.1 | `RestClient`                                           | `RestTemplate`, deprecated and to be removed                                        |
| Framework 7.0           | JSpecify `@Nullable`, with `@NullMarked` for a package | `org.springframework.lang` `@Nullable`, `@NonNull`, `@NonNullApi`, `@NonNullFields` |
| Spring Security 6.0     | A `SecurityFilterChain` bean                           | `WebSecurityConfigurerAdapter`, removed. Boot 3.0 uses Security 6.0                 |

- Boot 4.2 deprecates its `RestTemplate` and `TestRestTemplate` support.

## Newer APIs

- `JdbcClient`, since Framework 6.1. Boot 3.2 auto-configures one when a `NamedParameterJdbcTemplate` is present.
- An `@HttpExchange` interface declares an HTTP service, since Framework 6.0. Framework 7 registers them in groups with `@ImportHttpServices`, and Boot 4.0 auto-configures those clients.
- API versioning in MVC and WebFlux, since Framework 7.0. Boot 4.0 sets it with `spring.mvc.apiversion.*` and `spring.webflux.apiversion.*`.
