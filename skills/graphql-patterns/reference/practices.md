# Practices

Contents: documents and fragments, link errors, the cache, data masking, and codegen.

## `fragment UserAvatar on User { id avatarUrl }` colocated with its component

`info`. Define a fragment for the fields a component needs, colocated with it, and compose the page query from its directly rendered children's fragments. Select only the fields the component renders.

## `new ApolloClient({ link: from([errorLink, httpLink]), cache })`

`info`. Log errors across operations with an `ErrorLink` from `@apollo/client/link/error`, placed before the terminating `HttpLink`. Add a `RetryLink` to retry network errors, since an `ErrorLink` retries an operation only once.

## `typePolicies: { Book: { keyFields: ["isbn"] } }`

`info`. Name the identifier of a type whose key isn't `id`, so the cache keys it by `__typename` and those fields. `keyFields: false` embeds a type in its parent instead of normalizing it.

## `merge(existing, incoming, { mergeObjects }) { return mergeObjects(existing, incoming) }`

`info`. A non-normalized nested object that incoming writes would otherwise overwrite gets a `merge` function in its field policy, using `mergeObjects`.

## `keyArgs: ["filter"]` on a paginated field

`info`. All of a field's arguments are key arguments by default. Name the ones that select a distinct list, and merge pages in a field policy; `fetchMore`'s `updateQuery` doesn't replace one.

## `dataMasking: true` with codegen's `inlineFragmentTypes: "mask"`

`info`. Apollo's data masking hides fragment fields from components that didn't ask for them; codegen emits matching types with `inlineFragmentTypes: "mask"` and `customDirectives: { apolloUnmask: true }`. Cache reads such as `readQuery` are never masked, and `@unmask` is an escape hatch after adding the fields to the operation.

## `plugins: ["typescript-operations", "typed-document-node"]` in `codegen.ts`

`info`. Apollo recommends `typescript-operations`, with `typed-document-node` or `near-operation-file`, over the client preset for Apollo apps. Set `nonOptionalTypename: true` and `skipTypeNameForRoot: true`, which match how Apollo adds `__typename`.

## `preset: "client"` with `presetConfig: { fragmentMasking: false }` in an Apollo app already on it

`info`. Keep the client preset to Apollo's minimal config, and exclude its output from `documents`: `["src/**/*.{ts,tsx}", "!src/gql/**/*"]`. Wrap each document in the generated `graphql()` and pass it to the client with no generic arguments.

## `FragmentType<typeof ItemFragment>` with `useFragment(ItemFragment, props.item)`, off Apollo

`info`. With the client preset's fragment masking on, for a client such as urql, type a component's fragment prop with `FragmentType` and unmask it with `useFragment`. When the rules-of-hooks lint rule flags it, rename it with `presetConfig.fragmentMasking.unmaskFunctionName: 'getFragmentData'`, since it isn't a hook. Turn masking off only as a project decision, never to silence a type error.
