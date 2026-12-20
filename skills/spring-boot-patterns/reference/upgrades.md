# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| Boot 4.2.1, 4.1.4, 4.0.11 | Bring Framework 7.1.1 or 7.0.12 and Security 7.2.1, 7.1.4, or 7.0.10, which fix path traversal in FreeMarker view names (CVE-2026-123896) and, in the Authorization Server, reuse of authorization codes and refresh tokens through a race (CVE-2026-59402, CVE-2026-59421) | One of these or later on its line |
| Boot 4.2.1, 4.1.4 | gRPC reflection is off by default | `spring.grpc.server.reflection.enabled=true` where a client needs it, never on a public server |
| Framework 7.1.1 | A request parameter name nests at most 5 levels, and a deeper one is a 400 | A flatter form object, or a raised limit on the `WebDataBinder` |
| Framework 7.1.1 | A read-only transaction opens a read-only Hibernate Session | Don't change an entity inside `@Transactional(readOnly = true)` |
| Boot 4.2 | Boot's `RestTemplate` support, `RestTemplateBuilder` and `RestTemplateCustomizer` among it, and `TestRestTemplate` are deprecated; Framework 7.1 deprecates `RestTemplate` for removal | `RestClient` and `RestClient.Builder`; `RestTestClient` in tests |
| Boot 4.2 | `server.forward-headers-strategy` is deprecated, and setting it with its replacement fails startup. `X-Forwarded-Prefix` is ignored by default | `server.request.header.forwarded.strategy` |
| Boot 4.2 | Defaults: `server.tomcat.servlet.use-relative-redirects` is `true`, GraphQL over HTTP accepts only POST, and WebFlux multipart allows 1MB per part and 50 parts | Check redirects, GraphQL GET clients, and large uploads after the upgrade |
| Boot 4.2 | `spring.mvc.pathmatch.matching-strategy` is deprecated with no replacement, and `spring-boot-amqp` is `spring-boot-rabbitmq` | Drop the property; rename the module |
| Framework 7.1 | `ProblemDetail#instance` is no longer set automatically. A timeout of 0 means no timeout, and a negative one is rejected. `DataBinder`'s `disallowedFields` is deprecated | Set `instance` where clients read it; `setAllowedFields` |
| Boot 4.1 | DevTools LiveReload is deprecated with no replacement, and Derby support is deprecated | Plan off both |
| Boot 4.1 | General Jackson read and write features are under `spring.jackson.read.*` and `spring.jackson.write.*` again, and an `Optional` constructor parameter binds as `Optional.empty()` | Move the 4.0 `spring.jackson.json.*` settings back where they're general |
| Boot 4.0 | A starter is `spring-boot-starter-` and its technology: `-web` is `-webmvc`, `-web-services` is `-webservices`, `-aop` is `-aspectj`, and the OAuth2 starters gain `security-`. Flyway and Liquibase need their own starters | The new names; `spring-boot-starter-classic` eases the move |
| Boot 4.0 | Jackson 3, under `tools.jackson`, `jackson-annotations` aside. An `ObjectMapper` bean no longer replaces the auto-configured one, and `spring.jackson.read.*` and `write.*` move under `spring.jackson.json.*` | A `JsonMapper` bean; `@JacksonComponent`, `@JacksonMixin`, `JsonMapperBuilderCustomizer` |
| Boot 4.0 | `@MockBean` and `@SpyBean` are removed, deprecated since 3.4 | `@MockitoBean` and `@MockitoSpyBean`, which don't work on `@Configuration` classes |
| Boot 4.0 | `@SpringBootTest` no longer sets up MockMvc, `WebClient`, or `TestRestTemplate`, and `@WithMockUser` needs `spring-boot-starter-security-test` | `@AutoConfigureMockMvc`, `@AutoConfigureTestRestTemplate`, or `RestTestClient` |
| Boot 4.0 | Undertow, the executable launch scripts, and the classic uber-jar loader are dropped | Tomcat or Jetty |
| Boot 4.0 | Renamed: `spring.dao.exceptiontranslation.enabled`, `spring.session.redis.*`, and `spring.data.mongodb.*` connection properties | `spring.persistence.exceptiontranslation.enabled`, `spring.session.data.redis.*`, `spring.mongodb.*` |
| Boot 4.0 | Liveness and readiness probes are on by default, and DevTools LiveReload is off | Check what the probes report before relying on them |
| Framework 7.0 | `javax.annotation` and `javax.inject` support, `ListenableFuture`, and suffix pattern matching are removed. The `org.springframework.lang` null annotations are deprecated | `jakarta` annotations; `CompletableFuture`; JSpecify `@Nullable`, with `@NullMarked` on the package |
| Security 7.0 | The lambda DSL is required, `.apply()` is `.with()`, and `AntPathRequestMatcher` and `MvcRequestMatcher` give way to `PathPatternRequestMatcher` | The new forms |
| Boot 3.5 | The `heapdump` endpoint defaults to `access=NONE`, the `taskExecutor` bean alias is gone, and `spring.codec.*` is `spring.http.codecs.*` | Grant `heapdump` access deliberately; inject `applicationTaskExecutor` |
| Boot 3.4 | `management.endpoints.enabled-by-default` and `management.endpoint.<id>.enabled` are deprecated, graceful shutdown is on, and nested properties are validated only with `@Valid` | `management.endpoints.access.default` and `management.endpoint.<id>.access`; `@Valid` on nested fields |
| Boot 3.0 | Auto-configuration registers in `META-INF/spring/org.springframework.boot.autoconfigure.AutoConfiguration.imports`; registering one in `spring.factories` is no longer supported | Move the entry; a library for 2.x and 3.x can list it in both |
