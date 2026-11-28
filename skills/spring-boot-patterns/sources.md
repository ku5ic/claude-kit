# spring-boot-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Spring Boot reference: https://docs.spring.io/spring-boot/
- System requirements: https://docs.spring.io/spring-boot/system-requirements.html
- Supported versions: https://github.com/spring-projects/spring-boot/wiki/Supported-Versions
- Support dates: https://api.spring.io/projects/spring-boot/generations

### Version notes

Checked: 2026-11-28 against https://spring.io/blog/2026/11/19/spring-boot-4-2-0-available-now

- 4.2.0 (2026-11-19): Framework 7.1, Java 17 to 27, Kotlin 2.2. Deprecates `RestTemplate` and `TestRestTemplate` support. OSS support to 2027-12-31.
- 4.1.0 (2026-06-10): Framework 7.0.11 or later. Derby support deprecated, layertools jar mode removed.
- 4.0.0 (2025-11-20): Framework 7.0, Jakarta EE 11, Servlet 6.1, Jackson 3, split starters. OSS support to 2026-12-31.
- 3.5.0 (2025-05-22): the last 3.x line, Framework 6.2. OSS support ended 2026-06-30, commercial to 2032-06-30.
- A new major or minor ships each May and November.

## reference/beans.md

### Claims

- Injection, constructor injection: https://docs.spring.io/spring-framework/reference/core/beans/dependencies/factory-collaborators.html
- Injection, main class placement: https://docs.spring.io/spring-boot/reference/using/structuring-your-code.html
- Configuration properties: https://docs.spring.io/spring-boot/reference/features/external-config.html and, for 3.0, https://github.com/spring-projects/spring-boot/wiki/Spring-Boot-3.0-Migration-Guide
- Proxies, `@Transactional`: https://docs.spring.io/spring-framework/reference/data-access/transaction/declarative/annotations.html
- Proxies and Async and scheduled methods, `@Async` and `@Scheduled`: https://docs.spring.io/spring-framework/reference/integration/scheduling.html
- Async and scheduled methods, virtual threads: https://github.com/spring-projects/spring-boot/wiki/Spring-Boot-3.2-Release-Notes

## reference/clients.md

### Claims

- `RestClient` and `JdbcClient` in Framework 6.1: https://github.com/spring-projects/spring-framework/wiki/Spring-Framework-6.1-Release-Notes
- `RestTemplate` deprecated: https://docs.spring.io/spring-framework/reference/integration/rest-clients.html and, for Boot 4.2, https://spring.io/blog/2026/11/19/spring-boot-4-2-0-available-now
- JSpecify: https://docs.spring.io/spring-framework/reference/core/null-safety.html
- `SecurityFilterChain`: https://spring.io/blog/2022/02/21/spring-security-without-the-websecurityconfigureradapter and https://spring.io/blog/2022/11/21/spring-security-5-8-and-6-0-are-now-ga/
- `JdbcClient` auto-configuration: https://github.com/spring-projects/spring-boot/wiki/Spring-Boot-3.2-Release-Notes
- `@HttpExchange` and API versioning in Framework 7: https://github.com/spring-projects/spring-framework/wiki/Spring-Framework-7.0-Release-Notes
- API versioning properties and HTTP service clients in Boot 4.0: https://github.com/spring-projects/spring-boot/wiki/Spring-Boot-4.0-Release-Notes

## reference/upgrades.md

### Claims

- 3.x to 4.0: https://github.com/spring-projects/spring-boot/wiki/Spring-Boot-4.0-Migration-Guide
- Framework 7 removals: https://github.com/spring-projects/spring-framework/wiki/Spring-Framework-7.0-Release-Notes
- 3.5: https://github.com/spring-projects/spring-boot/wiki/Spring-Boot-3.5-Release-Notes
- 3.4: https://github.com/spring-projects/spring-boot/wiki/Spring-Boot-3.4-Release-Notes
- 3.0: https://github.com/spring-projects/spring-boot/wiki/Spring-Boot-3.0-Migration-Guide

## reference/anti-patterns.md

### Claims

- Actuator exposure, CSRF: https://docs.spring.io/spring-boot/reference/actuator/endpoints.html
- H2 console: https://docs.spring.io/spring-boot/reference/data/sql.html
- DevTools: https://docs.spring.io/spring-boot/reference/using/devtools.html
- Self-invocation, `@Transactional`: https://docs.spring.io/spring-framework/reference/data-access/transaction/declarative/annotations.html
- Self-invocation and `void` `@Async`: https://docs.spring.io/spring-framework/reference/integration/scheduling.html
- `spring.jpa.open-in-view`: https://docs.spring.io/spring-boot/appendix/application-properties/index.html and https://raw.githubusercontent.com/spring-projects/spring-boot/v4.2.0/module/spring-boot-jpa/src/main/java/org/springframework/boot/jpa/autoconfigure/JpaBaseConfiguration.java
- Default package: https://docs.spring.io/spring-boot/reference/using/structuring-your-code.html
- Secrets: https://docs.spring.io/spring-boot/reference/features/external-config.html
- `RestTemplate`: https://docs.spring.io/spring-framework/reference/integration/rest-clients.html
- `@MockBean`: https://github.com/spring-projects/spring-boot/wiki/Spring-Boot-3.4-Release-Notes and https://github.com/spring-projects/spring-boot/wiki/Spring-Boot-4.0-Migration-Guide
