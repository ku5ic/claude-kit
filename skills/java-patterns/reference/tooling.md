# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| `javac` 27 `-Xlint` | `dep-ann`, `identity`, `incubating`, `module`, `opens`, `preview`, `removal`, `requires-transitive-automatic`, `strictfp` | `deprecation`, `serial` | `-Xlint:deprecation,serial` in the compiler arguments |
| Error Prone 2.53.0 | Every check its index marks "On by default", at ERROR or WARNING. Needs JDK 21 or later to run | None | `-Xplugin:ErrorProne` with `error_prone_core` on the annotation processor path |
| SpotBugs 4.10.5 with Find Security Bugs 1.14.0 | SpotBugs reports at medium threshold and above. Find Security Bugs runs only when added as a plugin | Find Security Bugs, for `OBJECT_DESERIALIZATION`, `COMMAND_INJECTION`, `PREDICTABLE_RANDOM`, `ECB_MODE`, `CIPHER_INTEGRITY` | `spotbugs-maven-plugin` or Gradle `com.github.spotbugs`, with `findsecbugs-plugin` |
| PMD 7.30.0 | None from the CLI, which needs `--rulesets`. The Maven plugin runs its own small default ruleset, and Gradle's `pmd` plugin `category/java/errorprone.xml` | `OverrideBothEqualsAndHashcode`, `AvoidDecimalLiteralsInBigDecimalConstructor`, `CompareObjectsWithEquals`, `UnsynchronizedStaticFormatter`, all in `rulesets/java/quickstart.xml` | `pmd check -R rulesets/java/quickstart.xml`, `maven-pmd-plugin`, Gradle `pmd` |
