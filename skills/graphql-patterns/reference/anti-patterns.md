# Anti-patterns

Severity levels: the report-format skill.

Contents: documents, Apollo errors and fetching, the cache, codegen, and tests.

## `` gql`query { user(id: "${id}") { name } }` ``

`failure`. Never build a document from runtime values: declare `$id: ID!` and pass `variables: { id }`. Codegen and graphql-eslint strip `${...}` before they parse, so neither reports it. An interpolated fragment document, the `gql` tag's composition, is the one exception.

## `query { ... }` with no operation name

`warning`. Name every operation, as in `query UserProfile($id: ID!) { ... }`. Codegen's guide says anonymous queries and mutations are ignored.

Enforced by: `@graphql-eslint/eslint-plugin` `no-anonymous-operations`, on in `operations-recommended`.

## `user { name }` with no `id`

`warning`. The cache keys an object by `__typename` and `id`, or its `keyFields`, so an object selected without them isn't updated in place.

Enforced by: `@graphql-eslint/eslint-plugin` `require-selections`, on in `operations-recommended`; set `fieldName` for a non-`id` key.

## `errorPolicy: "all"` handled as all-or-nothing

`warning`. Data and errors come back together, so show the partial `data` while `error` is set, and check `error` before treating `data` as complete.

## `client.query({ query, fetchPolicy: "cache-and-network" })`

`failure`. `client.query` returns one result, so Apollo throws a development invariant. Use `client.watchQuery`, or `cache-first` or `network-only`.

## `useQuery<GetUserQuery, GetUserVariables>(GET_USER)`

`warning`. Don't pass generic arguments to Apollo Client APIs; type the document with `TypedDocumentNode` and let the hook infer. Apollo 4.2's modern signatures reject them.

## `useLazyQuery` to run a query from an event handler that doesn't render its result

`info`. The docs call it an antipattern there. Call `client.query()` directly.

## `refetchQueries: ["GetTodos"]` for a query that isn't mounted

`warning`. Each query in `refetchQueries` must be active; an inactive one only logs a warning. Update the cache, or refetch an active query.

## A mutation that creates an object, with no `update` for the lists that should hold it

`warning`. A newly cached object isn't added to list fields automatically. Write it into each list in the mutation's `update` function.

## `merge(existing, incoming) { existing.push(...incoming) }`

`failure`. A `merge` function can't push `incoming` onto `existing`. Return a new array, `[...(existing ?? []), ...incoming]`.

## `cache.modify` to add a field the cached object lacks

`warning`. `modify` can't write fields that don't already exist in the cache. Use `writeQuery` or `writeFragment`.

## `keyFields` that differ from one write to another

`warning`. Using different key fields at different times makes the cache inconsistent. Declare them once in `typePolicies`.

## `` `${obj.__typename}:${obj.id}` `` as a cache ID

`warning`. Use `cache.identify(obj)`, which follows the type's `keyFields`.

## `fragment Avatar on User` in two files

`warning`. Fragment names must be unique across the whole app.

## A fragment on a union or interface type with no `possibleTypes`

`warning`. The cache can't match the fragment to concrete types. Pass `possibleTypes` to `InMemoryCache`.

## Codegen's client preset with fragment masking on, in an Apollo app

`warning`. Apollo's data masking can't run with the client preset's fragment masking. Set `presetConfig.fragmentMasking: false`, as Apollo's minimal client-preset config does.

## A hand edit in a generated file

`failure`. Kit choice. Change the source document or `codegen.ts`, and regenerate; never edit codegen output.

## A `MockedProvider` mock whose variables differ from the operation's

`warning`. A test gets a mock's result only for an operation that exactly matches its shape and variables, and a mock is used once unless `maxUsageCount` says more.

## `MockedProvider` with a default cache, in an app that sets `possibleTypes` or `typePolicies`

`warning`. Give it an `InMemoryCache` with the same options the app uses.
