# graphql-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

Apollo docs pages were checked against their source, https://github.com/apollographql/apollo-client/tree/main/docs/source.

## SKILL.md

### References

- GraphQL queries and variables: https://graphql.org/learn/queries/
- Apollo Client docs: https://www.apollographql.com/docs/react/
- Apollo Client releases: https://github.com/apollographql/apollo-client/releases
- Apollo Client 4 migration: https://github.com/apollographql/apollo-client/blob/main/docs/source/migrating/apollo-client-4-migration.mdx
- Apollo's codegen guide: https://www.apollographql.com/docs/react/development-testing/graphql-codegen
- GraphQL Code Generator client preset: https://the-guild.dev/graphql/codegen/plugins/presets/preset-client

### Version notes

Checked: 2026-12-20 against https://registry.npmjs.org/@apollo/client/latest, https://github.com/apollographql/apollo-client/releases, https://github.com/dotansimha/graphql-code-generator/releases

- @apollo/client 4.3.12 (2026-12-18) `latest`, 4.4 in alpha; 4.3.0 (2026-09-11) deprecated `skip` for `skipToken`. Apollo's codegen guide recommends `typescript-operations` over the client preset for Apollo apps, so the default moves; the Guild's docs still lead with the client preset.
- @graphql-codegen/client-preset 7.0.1 (2026-11-26) and @graphql-codegen/cli 8.0.0 (2026-11-07): GraphQL 14 and 15 and Node below 22.18 dropped.
- @apollo/client 4.0.0 (2025-08-21): hooks in `@apollo/client/react`, one `error`, `LocalState`. graphql 17.1.0 (2026-11-04) is `latest`, 16.15.0 `latest-16`; its changes are server-side and out of scope.

### Claims

- 4.3 default, `typescript-operations`: https://registry.npmjs.org/@apollo/client/latest, https://www.apollographql.com/docs/react/development-testing/graphql-codegen
- Row gating, every-client document rules: kit choice, the pattern skill standard in `skills/meta-skill/reference/pattern-skill-content.md`

## reference/upgrades.md

### Claims

- Apollo 4.3.9: https://github.com/apollographql/apollo-client/releases/tag/%40apollo%2Fclient%404.3.9
- Apollo 4.3 and 4.2: https://github.com/apollographql/apollo-client/blob/main/CHANGELOG.md
- Apollo 4.0 rows: https://github.com/apollographql/apollo-client/blob/main/docs/source/migrating/apollo-client-4-migration.mdx
- Apollo 3.12 data masking: https://github.com/apollographql/apollo-client/releases/tag/v3.12.0
- Codegen rows: https://github.com/dotansimha/graphql-code-generator/blob/master/packages/presets/client/CHANGELOG.md, https://github.com/dotansimha/graphql-code-generator/blob/master/packages/graphql-codegen-cli/CHANGELOG.md, https://github.com/dotansimha/graphql-code-generator/blob/master/website/content/docs/migration/operations-and-client-preset-from-5-0.mdx

## reference/anti-patterns.md

### Claims

- Interpolation: https://graphql.org/learn/queries/, https://github.com/ardatan/graphql-tools/blob/master/packages/graphql-tag-pluck/src/visitor.ts
- Anonymous operations: https://graphql.org/learn/queries/, https://the-guild.dev/graphql/codegen/docs/guides/react-vue
- Identifiers, `keyFields`, `cache.identify`: https://www.apollographql.com/docs/react/caching/overview, https://www.apollographql.com/docs/react/caching/cache-configuration, https://www.apollographql.com/docs/react/caching/cache-interaction
- Errors, `errorPolicy`: https://www.apollographql.com/docs/react/migrating/apollo-client-4-migration, https://www.apollographql.com/docs/react/data/error-handling
- `cache-and-network` on `client.query`: https://github.com/apollographql/apollo-client/blob/main/src/core/ApolloClient.ts
- Generics: https://www.apollographql.com/docs/react/data/typescript
- `useLazyQuery` from handlers: https://www.apollographql.com/docs/react/data/queries
- `refetchQueries`, list updates: https://www.apollographql.com/docs/react/data/mutations
- `merge`, `cache.modify`: https://www.apollographql.com/docs/react/caching/cache-field-behavior, https://www.apollographql.com/docs/react/caching/cache-interaction
- Fragment names, `possibleTypes`, the masking conflict: https://www.apollographql.com/docs/react/data/fragments, https://www.apollographql.com/docs/react/development-testing/graphql-codegen
- Generated files: kit choice, 9786c284
- Mocks: https://www.apollographql.com/docs/react/development-testing/testing
- Rules: https://raw.githubusercontent.com/graphql-hive/graphql-eslint/master/packages/plugin/src/configs/operations-recommended.ts, https://the-guild.dev/graphql/eslint/rules/require-selections

## reference/practices.md

### Claims

- Fragments and colocation: https://www.apollographql.com/docs/react/data/fragments, https://www.apollographql.com/docs/react/data/operation-best-practices
- `ErrorLink`, `RetryLink`: https://www.apollographql.com/docs/react/data/error-handling
- `keyFields`, `merge`, `keyArgs`: https://www.apollographql.com/docs/react/caching/cache-configuration, https://www.apollographql.com/docs/react/caching/cache-field-behavior, https://www.apollographql.com/docs/react/pagination/core-api
- Data masking: https://www.apollographql.com/docs/react/data/fragments
- Codegen for Apollo: https://www.apollographql.com/docs/react/development-testing/graphql-codegen
- Client preset off Apollo: https://the-guild.dev/graphql/codegen/plugins/presets/preset-client, https://the-guild.dev/graphql/codegen/docs/guides/react-vue

## reference/tooling.md

### Claims

- graphql-eslint 5.0.0: https://registry.npmjs.org/@graphql-eslint/eslint-plugin/latest, https://raw.githubusercontent.com/graphql-hive/graphql-eslint/master/packages/plugin/src/configs/operations-recommended.ts, https://the-guild.dev/graphql/eslint/docs/getting-started
- Codegen validation, `--check`: https://raw.githubusercontent.com/dotansimha/graphql-code-generator/master/packages/graphql-codegen-core/src/codegen.ts, https://the-guild.dev/graphql/codegen/docs/config-reference/codegen-config
- `tsc` on v3 code: kit probe, 9786c284
