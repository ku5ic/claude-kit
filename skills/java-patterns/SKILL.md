---
name: java-patterns
description: Java patterns for equality, virtual threads, unsafe input, collections, and JDK 18 to 27 changes. Load before any edit to a .java file or Maven or Gradle build, however small, and for Java questions.
---

# Java patterns

Default assumption: Java 27, per the Java SE 27 migration guide of September 2026.

A row applies when the project's release level, `maven.compiler.release` or the Gradle toolchain's `languageVersion`, is at least the row's version.

Spring is spring-boot-patterns.

## Reference files

Loading this skill isn't enough. Before your next edit, read the file of every row that matches it. The rules live in those files, and this one only points at them.

| Before                                                                      | Read                                                     |
| --------------------------------------------------------------------------- | -------------------------------------------------------- |
| Writing Java code, or moving to a newer JDK                                 | [reference/upgrades.md](reference/upgrades.md)           |
| Writing, changing, or reviewing Java code                                   | [reference/anti-patterns.md](reference/anti-patterns.md) |
| Using a preview feature, a date or time, a virtual thread, or a record      | [reference/practices.md](reference/practices.md)         |
| Configuring `javac` lint, Error Prone, SpotBugs, Find Security Bugs, or PMD | [reference/tooling.md](reference/tooling.md)             |
