# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| Apollo 4.3.9 | The client and cache read, write, and update methods infer `TVariables` only from the document, so variables of another type no longer compile | Pass the variables the typed document declares |
| Apollo 4.3 | `skip` in `useQuery` and `useSubscription` is deprecated, and TypeScript 5.9 is the minimum | `skipToken` in place of the options |
| Apollo 4.2 | Modern type signatures reject manual generic arguments, and `DeclareDefaultOptions` must register `errorPolicy` and `returnPartialData` | A typed document, no generics |
| Apollo 4.0 | React hooks move to `@apollo/client/react`, `@apollo/client/core` to `@apollo/client`, and `@apollo/client/testing/core` to `@apollo/client/testing` | `import { useQuery } from "@apollo/client/react"` |
| Apollo 4.0 | `ApolloError` is removed, and errors arrive in one `error` property | `CombinedGraphQLErrors.is(error)`, then `error.errors` |
| Apollo 4.0 | The `resolvers` option of `ApolloClient` is removed, and a `@client` field throws without `localState` | `localState: new LocalState({ resolvers })`, from `@apollo/client/local-state` |
| Apollo 4.0 | `onCompleted` and `onError` in `useQuery` are removed, after 3.13 deprecated them | Derive state from `data` and `error` |
| Apollo 4.0 | `notifyOnNetworkStatusChange` defaults to `true` | `defaultOptions.watchQuery.notifyOnNetworkStatusChange: false` for v3 behavior |
| Apollo 4.0 | `useLazyQuery`'s execute rejects on errors under `errorPolicy: "none"`, and takes only `variables` and `context` | `try`/`catch` around it |
| Apollo 4.0 | `getCacheKey` is removed from a link's context | `operation.client.cache.identify(obj)` |
| Apollo 4.0 | `canonizeResults` is removed, since it caused memory leaks, and `addTypename` is always on | Drop both options |
| Apollo 4.0 | `MockLink` defaults to `realisticDelay` when a mock sets no `delay` | Await mocked results, such as with `findBy` queries |
| Apollo 3.12 | Data masking arrives with `dataMasking: true` and `@unmask` | `dataMasking: true` in the `ApolloClient` options, and `@unmask` per fragment as an escape hatch |
| codegen client-preset 7.0, CLI 8.0 | GraphQL 14 and 15 and Node below 22.18 are dropped, and `emitLegacyCommonJSImports` is removed | `importExtension` |
| codegen client-preset 6.0 | Nullable result fields are never optional, and `__typename` is no longer optional by default | Regenerate and update types that relied on optional fields |
| codegen CLI 7.0 | `noSilentErrors` is on by default | Fix the invalid file it reports |
