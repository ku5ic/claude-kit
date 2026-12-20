# spring-boot-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Spring Boot reference: https://docs.spring.io/spring-boot/
- System requirements: https://docs.spring.io/spring-boot/system-requirements.html
- Supported versions: https://github.com/spring-projects/spring-boot/wiki/Supported-Versions
- Support dates: https://api.spring.io/projects/spring-boot/generations

### Version notes

Checked: 2026-12-20 against https://github.com/spring-projects/spring-boot/wiki/Spring-Boot-4.2-Release-Notes

- 4.2.0 (2026-11-19, latest 4.2.1 on 2026-12-18): Framework 7.1, Security 7.2. `RestTemplate` and `TestRestTemplate` support deprecated; forwarded-header and GraphQL defaults changed. OSS support to 2027-12-31.
- 4.1.0 (2026-06-10, latest 4.1.4 on 2026-12-18): Framework 7.0. LiveReload and Derby deprecated. OSS support to 2027-07-31.
- 4.0.0 (2025-11-20, latest 4.0.11 on 2026-12-18): Framework 7.0, Security 7.0, Jackson 3, split starters. OSS support to 2026-12-31.
- 3.5's OSS support ended 2026-06-30. 4.3 isn't out.

### Claims

- Default 4.2 on Framework 7.1, and the Framework each line brings: https://github.com/spring-projects/spring-boot/wiki/Spring-Boot-4.2-Release-Notes, https://docs.spring.io/spring-boot/system-requirements.html, https://docs.spring.io/spring-boot/4.1/system-requirements.html, https://docs.spring.io/spring-boot/3.5/system-requirements.html
- Support dates: https://api.spring.io/projects/spring-boot/generations

## reference/upgrades.md

### Claims

- Boot 4.2.1, 4.1.4, 4.0.11: https://github.com/spring-projects/spring-boot/releases/tag/v4.2.1, https://github.com/spring-projects/spring-boot/releases/tag/v4.1.4, https://github.com/spring-projects/spring-boot/releases/tag/v4.0.11, https://spring.io/security/cve-2026-123896, https://spring.io/security/cve-2026-59402, https://spring.io/security/cve-2026-59421
- Framework 7.1.1: https://github.com/spring-projects/spring-framework/releases/tag/v7.1.1, https://github.com/spring-projects/spring-framework/wiki/Spring-Framework-7.1-Release-Notes
- Boot 4.2 rows: https://github.com/spring-projects/spring-boot/wiki/Spring-Boot-4.2-Release-Notes
- Framework 7.1 row: https://github.com/spring-projects/spring-framework/wiki/Spring-Framework-7.1-Release-Notes and https://docs.spring.io/spring-framework/reference/web/webmvc/mvc-data-binding.html
- Boot 4.1 rows: https://github.com/spring-projects/spring-boot/wiki/Spring-Boot-4.1-Release-Notes
- Boot 4.0 rows: https://github.com/spring-projects/spring-boot/wiki/Spring-Boot-4.0-Migration-Guide
- Framework 7.0 row: https://github.com/spring-projects/spring-framework/wiki/Spring-Framework-7.0-Release-Notes and https://docs.spring.io/spring-framework/reference/core/null-safety.html
- Security 7.0 row: https://docs.spring.io/spring-security/reference/6.5/migration-7/configuration.html and https://docs.spring.io/spring-security/reference/6.5/migration-7/web.html
- Boot 3.5 row: https://github.com/spring-projects/spring-boot/wiki/Spring-Boot-3.5-Release-Notes
- Boot 3.4 row: https://github.com/spring-projects/spring-boot/wiki/Spring-Boot-3.4-Release-Notes
- Boot 3.0 row: https://github.com/spring-projects/spring-boot/wiki/Spring-Boot-3.0-Migration-Guide

## reference/anti-patterns.md

### Claims

- Actuator exposure: https://docs.spring.io/spring-boot/reference/actuator/endpoints.html
- H2 console: https://docs.spring.io/spring-boot/reference/data/sql.html
- DevTools: https://docs.spring.io/spring-boot/reference/using/devtools.html
- Generated password: https://docs.spring.io/spring-boot/reference/web/spring-security.html
- Secrets: https://docs.spring.io/spring-boot/reference/features/external-config.html
- CSRF: https://docs.spring.io/spring-security/reference/features/exploits/csrf.html and https://docs.spring.io/spring-boot/reference/actuator/endpoints.html
- CORS credentials: https://docs.spring.io/spring-framework/reference/web/webmvc-cors.html
- Request rules: https://docs.spring.io/spring-security/reference/servlet/authorization/authorize-http-requests.html
- Method security: https://docs.spring.io/spring-security/reference/servlet/authorization/method-security.html
- Password encoding: https://docs.spring.io/spring-security/reference/features/authentication/password-storage.html
- Binding onto entities: https://docs.spring.io/spring-framework/reference/web/webmvc/mvc-data-binding.html
- SpEL: https://docs.spring.io/spring-framework/reference/core/expressions/evaluation.html
- Self-invocation, `@PostConstruct`, rollback rules, interface annotations: https://docs.spring.io/spring-framework/reference/data-access/transaction/declarative/annotations.html and https://docs.spring.io/spring-framework/reference/integration/scheduling.html
- `void` `@Async` and the executor queue: https://docs.spring.io/spring-framework/reference/integration/scheduling.html
- Prototype in singleton: https://docs.spring.io/spring-framework/reference/core/beans/factory-scopes.html
- `spring.jpa.open-in-view`: https://docs.spring.io/spring-boot/reference/data/sql.html, https://docs.spring.io/spring-boot/appendix/application-properties/index.html, https://raw.githubusercontent.com/spring-projects/spring-boot/v4.2.0/module/spring-boot-jpa/src/main/java/org/springframework/boot/jpa/autoconfigure/JpaBaseConfiguration.java
- `like` and `JpaSort.unsafe`: https://docs.spring.io/spring-data/jpa/reference/jpa/query-methods.html
- Default package: https://docs.spring.io/spring-boot/reference/using/structuring-your-code.html and https://raw.githubusercontent.com/spring-projects/spring-boot/v4.2.0/core/spring-boot/src/main/java/org/springframework/boot/context/ConfigurationWarningsApplicationContextInitializer.java
- `RANDOM_PORT` transactions: https://docs.spring.io/spring-boot/reference/testing/spring-boot-applications.html
- Enforced by, Find Security Bugs: https://find-sec-bugs.github.io/bugs.htm and https://raw.githubusercontent.com/find-sec-bugs/find-sec-bugs/version-1.14.0/findsecbugs-plugin/src/main/resources/metadata/findbugs.xml
- Enforced by, `S6809`, `S4502`, and `S5122`: https://raw.githubusercontent.com/SonarSource/sonar-java/master/sonar-java-plugin/src/main/resources/org/sonar/l10n/java/rules/java/S6809.html, its `S4502.html` and `S5122.html` siblings, and the profile markers under https://github.com/SonarSource/sonar-java/tree/master/sonar-java-plugin/src/main/resources/profiles/Sonar_way

## reference/practices.md

### Claims

- Constructor injection: https://docs.spring.io/spring-framework/reference/core/beans/dependencies/factory-collaborators.html; `S6813`: the Sonar way profile markers above
- Constructor binding: https://docs.spring.io/spring-boot/reference/features/external-config.html
- `@Transactional` visibility: https://docs.spring.io/spring-framework/reference/data-access/transaction/declarative/annotations.html
- `@Scheduled`: https://docs.spring.io/spring-framework/reference/integration/scheduling.html
- Virtual threads: https://docs.spring.io/spring-boot/reference/features/spring-application.html, https://docs.spring.io/spring-boot/reference/features/task-execution-and-scheduling.html, https://github.com/spring-projects/spring-boot/wiki/Spring-Boot-3.2-Release-Notes
- `permitAll`: https://docs.spring.io/spring-security/reference/servlet/authorization/authorize-http-requests.html
- `@PreAuthorize`: https://docs.spring.io/spring-security/reference/servlet/authorization/method-security.html

## reference/tooling.md

### Claims

- Find Security Bugs detectors: https://raw.githubusercontent.com/find-sec-bugs/find-sec-bugs/version-1.14.0/findsecbugs-plugin/src/main/resources/metadata/findbugs.xml
- SonarQube Java 9.0: https://github.com/SonarSource/sonar-java/releases/tag/9.0.0.60184
- Properties migrator: https://docs.spring.io/spring-boot/upgrading.html
- OpenRewrite: https://github.com/openrewrite/rewrite-spring, https://github.com/openrewrite/rewrite-spring/releases/tag/v6.72.0, https://github.com/openrewrite/rewrite-maven-plugin/releases/tag/v6.81.0, https://github.com/openrewrite/rewrite-gradle-plugin/releases/tag/v7.44.1
