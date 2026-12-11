# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| `@graphql-eslint/eslint-plugin` 5 | `flat/operations-recommended`: graphql-js validation plus `no-anonymous-operations`, `require-selections`, `no-deprecated`, `unique-operation-name`, `selection-set-depth` (`maxDepth: 7`), and naming rules | None | ESLint, with `graphqlPlugin.processor` for code files and `graphql-config` for the schema |
| GraphQL Code Generator CLI 8 | Validates documents against the schema whenever both exist, and fails on duplicate operation or fragment names; `skipDocumentsValidation` turns it off | None | `graphql-codegen`; `graphql-codegen --check` in CI fails on stale output |
| TypeScript 7 | Reports v3 Apollo imports and options on v4: a root hook import, `ApolloError` (`TS2305`), `result.errors`, `resolvers` on `ApolloClient` | None | `tsc --noEmit` |
