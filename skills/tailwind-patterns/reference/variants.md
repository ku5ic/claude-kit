# Variants

- Stacked variants in v4 apply left to right, the reverse of v3. An order-sensitive stack flips, so v3 `first:*:pt-0` becomes v4 `*:first:pt-0`.
- v4 adds `not-` (`not-hover:opacity-50`), `nth-*` (`nth-3:`, `nth-[3n+1]:`), and `starting:` for entry animations (`starting:opacity-0`). `*:` for direct children is from 3.4.
- Container queries: `@container` on the parent, `@sm:flex` and the like on children. No plugin.
