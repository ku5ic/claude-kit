# Report shape

```markdown
# Impact: <target> [<symbol>]

<N> consumers and <T> tests, <M> after one hop. Window: 6 months.

## TL;DR

- <how far a change reaches>
- <the one consumer to check first, and why>
- <where it's least covered>

---

## Consumers

| Consumer | Uses | Tests | Commits |
| -------- | ---- | ----- | ------- |

---

## Fragile call sites

- <file:line>: <what it relies on beyond the signature, and what breaks>

---

## Caveats

- <unresolvable imports, a language with no scanner, reflection or string dispatch>
```

`Uses` is the symbol or call the consumer touches. A consumer with no tests and the most commits sorts first. Fragile call sites and Caveats are left out when empty.
