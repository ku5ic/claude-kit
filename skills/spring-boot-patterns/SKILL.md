---
name: spring-boot-patterns
description: Spring Boot patterns for proxies, transactions, config properties, Security, Actuator, and 3.4 to 4.2 upgrades. Load before any edit in a Spring Boot app, however small, and for Spring questions.
---

# Spring Boot patterns

Default assumption: Spring Boot 4.2 on Spring Framework 7.1, per the Spring Boot 4.2 release notes. 4.2, 4.1, and 4.0 have OSS support, 4.0 until 2026-12-31; 3.5's OSS support ended 2026-06-30.

A Boot row applies when the build's Spring Boot version is at least its version. A Framework or Security row applies when the version Boot brings is: Boot 4.2 brings Framework 7.1, 4.0 and 4.1 bring 7.0, and 3.4 and 3.5 bring 6.2.

Java itself is java-patterns, and Kotlin is kotlin-patterns.

## Reference files

Loading this skill isn't enough. Before your next edit, read the file of every row that matches it. The rules live in those files, and this one only points at them.

| Before                                                                                                                 | Read                                                     |
| ---------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------- |
| Writing Spring Boot code, or raising the Boot version, starters, Jackson config, or test annotations                   | [reference/upgrades.md](reference/upgrades.md)           |
| Writing, changing, or reviewing Spring Boot code, security config, or `application.properties`                         | [reference/anti-patterns.md](reference/anti-patterns.md) |
| Writing a bean, a `@ConfigurationProperties` class, a `@Scheduled` method, or security rules, or using virtual threads | [reference/practices.md](reference/practices.md)         |
| Configuring SpotBugs with Find Security Bugs, SonarQube, the properties migrator, or OpenRewrite                       | [reference/tooling.md](reference/tooling.md)             |
