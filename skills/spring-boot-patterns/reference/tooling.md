# Tooling

SpotBugs and Find Security Bugs themselves, their versions and how they run, are java-patterns.

| Tool                                    | Default rule set                                                                                  | Rules to turn on                                                       | Runs in                                                         |
| --------------------------------------- | ------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------- | --------------------------------------------------------------- |
| Find Security Bugs, in a Spring project | Every detector once the plugin is added                                                           | `SPRING_CSRF_PROTECTION_DISABLED`, `PERMISSIVE_CORS`, `SPEL_INJECTION` | Added to SpotBugs as java-patterns' tooling says                |
| SonarQube Java analyzer 9.0             | The Sonar way profile, with `S6809`, `S6813`, `S4502`, and `S5122`                                | None                                                                   | SonarQube Server, Community Build, or Cloud                     |
| `spring-boot-properties-migrator`       | At startup, reports and temporarily migrates renamed properties; warns and never fails by default | None                                                                   | A runtime dependency during an upgrade, removed after           |
| OpenRewrite `rewrite-spring` 6.72.0     | No recipe runs until named                                                                        | `org.openrewrite.java.spring.boot4.UpgradeSpringBoot_4_0`              | `rewrite-maven-plugin` 6.81.0 or `rewrite-gradle-plugin` 7.44.1 |
