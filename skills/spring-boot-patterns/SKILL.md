---
name: spring-boot-patterns
description: Spring Boot patterns for injection, proxies, config properties, RestClient, Actuator, and 4.x upgrades. Load before any edit in a Spring Boot app, however small, and for Spring questions.
---

# Spring Boot patterns

Default assumption: Spring Boot 4.2, on Spring Framework 7.1, released November 2026.

- 4.0 is the line that moved to Jackson 3 and split the starters. 3.5 is the last 3.x line. A rule tagged with a release applies only when the build's Boot version has it.
- Java itself is java-patterns, and Kotlin is kotlin-patterns.

## Reference files

Loading this skill isn't enough. Before your next edit, read the file of every row that matches it. The rules live in those files, and this one only points at them.

| Before                                                                                       | Read                                                     |
| -------------------------------------------------------------------------------------------- | -------------------------------------------------------- |
| Writing a bean, a `@ConfigurationProperties` class, or a `@Transactional` or `@Async` method | [reference/beans.md](reference/beans.md)                 |
| Calling an HTTP service or a database, or writing a controller                               | [reference/clients.md](reference/clients.md)             |
| Raising the Boot version, or changing starters, Jackson config, or test annotations          | [reference/upgrades.md](reference/upgrades.md)           |
| Writing, changing, or reviewing Spring Boot code or `application.properties`                 | [reference/anti-patterns.md](reference/anti-patterns.md) |
