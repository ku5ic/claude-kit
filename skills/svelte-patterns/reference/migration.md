# From Svelte 4

| Svelte 4                                     | Svelte 5                                                          |
| -------------------------------------------- | ----------------------------------------------------------------- |
| `let` at the top level                       | `$state`                                                          |
| `$:` for a derived value                     | `$derived`                                                        |
| `$:` for a side effect, `afterUpdate`        | `$effect`                                                         |
| `beforeUpdate`                               | `$effect.pre`                                                     |
| `export let`, `$$props`, `$$restProps`       | `$props()`, with a rest property                                  |
| `on:click`                                   | `onclick`                                                         |
| `createEventDispatcher`                      | callback props                                                    |
| the `slot` element                           | snippets and `{@render}`                                          |
| `svelte:component` with `this`               | the component variable used as the tag, `item.component` included |
| `new Component()`, `$set`, `$on`, `$destroy` | `mount`, `$state`, callback props, `unmount`                      |
| `use:` actions                               | `{@attach}`, from 5.29                                            |

- `beforeUpdate` and `afterUpdate` aren't allowed in runes mode, and the migration doesn't convert them.
- `createEventDispatcher`, the `slot` element, and every `svelte/legacy` export are deprecated. Legacy mode will eventually be removed.
- `mount` doesn't run effects or `onMount`. Call `flushSync()` to run them. Since 5.13, `unmount` can play outro transitions.
