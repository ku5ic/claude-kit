# Upgrades

Check the build's Boot version before applying a row.

## 3.x to 4.0

- A starter is `spring-boot-starter-` and its technology, and a test starter adds `-test`. The old names still work, deprecated: `-web` is `-webmvc`, `-web-services` is `-webservices`, `-oauth2-*` is `-security-oauth2-*`, and `-aop` is `-aspectj`.
- Flyway and Liquibase need their own `-flyway` and `-liquibase` starters. `@WithMockUser` needs `spring-boot-starter-security-test`.
- `spring-boot-starter-classic` and `spring-boot-starter-test-classic` give a classpath like 3.x's, to ease a migration.
- Jackson 3 is the default, under the `tools.jackson` group, `jackson-annotations` aside. An `ObjectMapper` bean no longer replaces the auto-configured one; define a `JsonMapper` or `XmlMapper` bean. `@JsonComponent` is `@JacksonComponent`, `@JsonMixin` is `@JacksonMixin`, `Jackson2ObjectMapperBuilderCustomizer` is `JsonMapperBuilderCustomizer`, and `spring.jackson.read.*` and `spring.jackson.write.*` move under `spring.jackson.json.*`.
- `@MockBean` and `@SpyBean` are removed. Use `@MockitoBean` and `@MockitoSpyBean`, which don't work on `@Configuration` classes.
- `@SpringBootTest` no longer sets up MockMvc, `WebClient`, or `TestRestTemplate`. Add `@AutoConfigureMockMvc` or `@AutoConfigureTestRestTemplate`.
- Undertow is dropped. So are the fully executable jar launch scripts and the classic uber-jar loader.
- Renamed: `spring.dao.exceptiontranslation.enabled` to `spring.persistence.exceptiontranslation.enabled`, `spring.session.redis.*` to `spring.session.data.redis.*`, and the `spring.data.mongodb.*` connection properties to `spring.mongodb.*`.
- Liveness and readiness probes are on by default, and DevTools LiveReload is off.
- Framework 7 drops `javax.annotation` and `javax.inject` support, `ListenableFuture`, and suffix pattern matching.

## Within 3.x

- 3.5: the `heapdump` endpoint defaults to `access=NONE`, and the `taskExecutor` bean alias is gone.
- 3.4: `management.endpoints.enabled-by-default` and the per-endpoint `management.endpoint.*.enabled` are deprecated for the `access` properties.
- 3.0: `javax` became `jakarta`, on Java 17 and Framework 6.0. Auto-configuration registers in `AutoConfiguration.imports`, not `spring.factories`.
