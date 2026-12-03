<img src="assets/claude-kit-mark.svg" alt="" width="40">

# Skills Claude loads on its own

Without these, Claude gives generic advice that ignores your stack and your project's practice. Each skill is a short SKILL.md that points at reference files, and a "Before | Read" table says which file to read before which action, so Claude reads React's correctness reference before writing a hook, and its performance reference only when memoizing.

## When they load

- **Session start** names the skills your repo needs, from the files it holds (`kit.d/skills.yml` `skill_file_map`) and the dependencies its manifests declare (`dependency_skills`).
- **The first read or edit** of a file type names its skill again.
- **`guard_skills: true`** makes a file type's skill required before its first edit ([configuration](configuration.md)).
- **`kit-rules`** is required: every session and subagent loads it before any other tool call.

Each stack skill's guidance comes from primary sources (official docs, changelogs, specs), listed with the date they were checked in its `sources.md`. `/meta-refresh` checks them against current releases. A stack skill on the standard holds what a reviewer of its stack must remember on every edit, whether or not the model already knows it. Changes from the last 3 years of releases go in `upgrades.md`, traps in `anti-patterns.md`, official practices and the kit's own choices in `practices.md`, and linters with the rules worth turning on in `tooling.md`. Every stack skill on the standard has all four.

## Working skills

| Skill                      | What it covers                                                                                        | Loads                                                                |
| -------------------------- | ----------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------- |
| `kit-rules`                | The kit's rules: reply length, evidence, change size, git, verification, subagents, tooling           | First, in every session and subagent                                 |
| `investigate`              | A read-only answer to how, why, or where, or a symptom traced to its cause                            | When you ask a question or report a bug without asking for a change  |
| `engineering-fundamentals` | Design and code checks: modularity, size, nesting, naming, I/O boundaries, errors, red-green-refactor | Before planning a change or editing code, in any language            |
| `test-patterns`            | Test design, fixtures, mocking, async, coverage, per runner                                           | Before editing a test, helper, fixture, or test config               |
| `git-patterns`             | Conventional Commits, rebase, reflog recovery, bisect, worktrees                                      | Before a commit, rebase, or other git operation                      |
| `security-patterns`        | XSS, injection, auth, sessions, CSRF, CSP, secrets, CVEs                                              | Before code that handles auth, secrets, or user input                |
| `slop-patterns`            | How to spot AI tells and filler, and rewrite them around a fact                                       | When a guard flags AI tells, or before drafting a commit, PR, or doc |
| `report-format`            | The shape and severity scale of audit, review, and dependency reports                                 | Before writing a report                                              |
| `code-host-patterns`       | GitHub and GitLab CLI and API calls for PRs, MRs, reviews, issues                                     | Before a `gh` or `glab` call                                         |
| `wcag-audit`               | The WCAG 2.2 AA checklist and severity rubric                                                         | For accessibility questions or an accessibility audit                |

## Stack skills

| Skill                       | What it covers                                                                                                                  | Loads before an edit to                                     |
| --------------------------- | ------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------- |
| `react-patterns`            | Hooks rules, component design, rendering performance                                                                            | `.jsx`, `.tsx`                                              |
| `next-app-router-patterns`  | The server and client boundary, caching, server actions, streaming, runtimes                                                    | `app/`, `next.config.*`                                     |
| `vue-patterns`              | The Composition API, reactivity, single-file components                                                                         | `.vue`, a composable                                        |
| `svelte-patterns`           | Svelte 5 runes, props, snippets, effects, event attributes, attachments, the move from Svelte 4                                 | `.svelte`, `.svelte.js`, `.svelte.ts`                       |
| `nuxt-patterns`             | Rendering modes, `useFetch` and `useAsyncData`, server routes, SSR state, Nitro                                                 | a Nuxt app, `nuxt.config.*`                                 |
| `typescript-patterns`       | Strictness, `any` vs `unknown`, `satisfies`, unions, generics, module boundaries                                                | `.ts`, `.tsx`, `tsconfig`                                   |
| `javascript-patterns`       | Modern syntax, async, ESM and CJS, errors                                                                                       | `.js`, `.mjs`, `.cjs`, `.jsx`, `package.json`               |
| `tailwind-patterns`         | Tailwind v4 `@theme` config, v3-to-v4 changes, variants                                                                         | a class list, a stylesheet, `tailwind.config.*`             |
| `storybook-patterns`        | CSF 3, args and `fn()` spies, play functions, story ids, the a11y addon                                                         | `*.stories.*`, `.storybook/`                                |
| `mermaid-patterns`          | Flowchart, sequence, state, class, ER, and chart syntax, config, themes, multi-chart files                                      | `.mmd`, a mermaid fence                                     |
| `graphql-patterns`          | Operations, fragments, the codegen client preset, Apollo Client 4                                                               | `.graphql`, `.gql`                                          |
| `python-patterns`           | Typing, project layout, async, errors, packaging, stdlib logging and structlog, prometheus-client                               | `.py`, `pyproject.toml`                                     |
| `django-patterns`           | The ORM, views, migrations, settings                                                                                            | a Django app                                                |
| `drf-patterns`              | Serializers, viewsets, permissions, throttling                                                                                  | a serializer, viewset, or API view                          |
| `fastapi-patterns`          | `Depends`, response models, async, errors, auth, with Pydantic v2                                                               | a file importing `fastapi`                                  |
| `flask-patterns`            | App factories, blueprints, contexts, the debugger, secret keys, escaping, sessions, file serving, 3.1 changes                   | a Flask app                                                 |
| `logging-patterns`          | What never to log, log injection, structured output, trace IDs, OpenTelemetry log attributes, in any language                   | logging code or config                                      |
| `monitoring-patterns`       | Instruments, Prometheus and OpenTelemetry naming, cardinality, histograms, Kubernetes probes, in any language                   | metrics, health-check, or probe code                        |
| `go-patterns`               | Errors, context, goroutines, interfaces, recent release features, tests                                                         | `.go`, `go.mod`                                             |
| `ruby-patterns`             | Keyword arguments, pattern matching, Data and Struct, frozen strings, 3.4 and 4.0 upgrades, unsafe deserialization              | `.rb`, `Gemfile`, `*.gemspec`                               |
| `rails-patterns`            | `params.expect`, Active Record queries and callbacks, migrations, Zeitwerk, the Security guide                                  | a Rails app                                                 |
| `sinatra-patterns`          | Classic and modular apps, routes, filters, settings, sessions, `Rack::Protection`, host authorization                           | a Sinatra app                                               |
| `grape-patterns`            | Params and validators, `declared(params)`, `rescue_from` and `error!`, versioning, mounting order                               | a Grape API                                                 |
| `sql-patterns`              | PostgreSQL types, NULL semantics, upserts, indexes, migration locks, dynamic SQL, MySQL and SQLite differences                  | `.sql`                                                      |
| `java-patterns`             | Records, sealed types, pattern matching, virtual threads, scoped values, `java.time`, 21-to-27 removals                         | `.java`, `pom.xml`, `build.gradle`                          |
| `kotlin-patterns`           | Null safety and platform types, coroutines, context parameters, Java interop, 2.2-to-2.4 removals                               | `.kt`, `.kts`                                               |
| `spring-boot-patterns`      | Constructor injection, configuration properties, proxies, `RestClient` and `JdbcClient`, Actuator exposure, 3.x-to-4.x upgrades | a Spring Boot app                                           |
| `csharp-patterns`           | Nullable types, records, pattern matching, async and `HttpClient`, locks, .NET 9-to-11 changes                                  | `.cs`, `.csproj`                                            |
| `aspnet-core-patterns`      | Minimal APIs, middleware order, DI lifetimes, `HttpContext`, OpenAPI, CORS, 9-to-11 changes                                     | an ASP.NET Core app                                         |
| `c-patterns`                | C23 features and compiler defaults, string and memory safety, integer overflow, CERT C rules                                    | `.c`, `.h`                                                  |
| `cpp-patterns`              | Ownership and smart pointers, C++20 and 23 features, compiler defaults, 17-to-26 removals, Core Guidelines rules                | `.cc`, `.cpp`, `.hpp`, `.h`, and other C++ files            |
| `php-patterns`              | Strict comparison, enums and readonly, property hooks, the pipe operator, unsafe input, 8.4-to-8.6 deprecations                 | `.php`, `composer.json`                                     |
| `laravel-patterns`          | Mass assignment, raw queries, eager loading, Blade escaping, config caching, uploads, queues, 12-to-13 upgrades                 | a Laravel app                                               |
| `rust-patterns`             | The 2024 edition, recent stabilizations, error handling, unsafe code, async locks, casts, lints                                 | `.rs`, `Cargo.toml`                                         |
| `express-patterns`          | 5.x routing and async errors, middleware order, body parsing, trust proxy, the security and performance guides                  | an Express app                                              |
| `nestjs-patterns`           | DI scopes, validation pipes, the request lifecycle, serialization, CORS and CSRF, 11 and 12 upgrades                            | a NestJS app                                                |
| `angular-patterns`          | Signals, control flow, OnPush and zoneless change detection, SSR hydration, sanitization, 20-to-22 changes                      | an Angular app                                              |
| `claude-code-mods-patterns` | Hooks and `next`, `ui.render` drawing, `$.state`, guards, plugin tests                                                          | a plugin's hooks module, `hooks.json`, `mods/`              |
| `bash-patterns`             | Safety flags, quoting, traps, ShellCheck                                                                                        | `.sh`, `.bash`, `.zsh`, a shebang script, a Makefile recipe |
| `docker-patterns`           | Dockerfiles, multi-stage builds, Compose, networking, volumes                                                                   | a Dockerfile, a Compose file, `.dockerignore`               |
| `opentofu-patterns`         | `moved`, `import`, and `removed` blocks, `for_each`, state secrets, the lock file                                               | `.tf`, `.tfvars`                                            |
| `vps-provisioning`          | Server setup, firewall, nginx reverse proxy, Let's Encrypt, systemd, hardening                                                  | a playbook, a provisioning script, nginx or systemd config  |
| `backup-patterns`           | The 3-2-1 rule, rsync, `pg_dump`, restic, retention, restore tests                                                              | a backup script or job                                      |

Your stack has none: `/meta-skill` drafts one from current docs and your repo's precedent ([commands](commands.md)).
