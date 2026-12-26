# Reviewing a design

For `/unslop` on UI work, or before calling a UI change done. The test and the UI copy rules are in [design.md](design.md), the tables in [design-tells.md](design-tells.md).

## Review

1. Read the brief and the project's tokens ([design.md](design.md), The brief wins). List the choices the brief fixes and the ones it leaves free.
2. Scan the changed files; fix tier 1 and 2 hits.

<!-- chat: skip -->

3. Render the page and screenshot it at desktop and mobile widths. Judge the screenshot, not the code.
4. Walk the tables in [design-tells.md](design-tells.md) against the screenshot. For each hit, ask whether the choice would change with the product; replace the default with a choice tied to the subject, or remove it.

<!-- chat: end -->

<!-- chat: only
In claude.ai chat, nothing renders, so review the code. Check the pasted code against the project's design system or tokens, asking for them if they aren't in the conversation, then walk the tables in [design-tells.md](design-tells.md) against it. For each hit, ask whether the choice would change with the product; replace the default with a choice tied to the subject, or remove it. Name anything only a render could settle.
-->

5. Answer the four questions below, design quality and originality first. Claude scores well on the other two by default.
6. Spend boldness in one place. One element is memorable; the rest is quiet. Remove one more decoration than feels necessary.
7. Copy pass with [design.md](design.md), Copy in the UI.
8. Quality floor: visible keyboard focus, WCAG AA contrast (gradient text and gray on color fail most), reduced motion, ordered headings, line length, layout down to 320px. The full check is a WCAG 2.2 AA audit.

| Criterion | Question | On a no |
| --- | --- | --- |
| Design quality | "Does the design feel like a coherent whole rather than a collection of parts?" | Name the parts that don't belong together |
| Originality | "Is there evidence of custom decisions, or is this template layouts, library defaults, and AI-generated patterns?" | Every table in design-tells.md |
| Craft | "Technical execution: typography hierarchy, spacing consistency, color harmony, contrast ratios." Does each hold up? | The color, typography, and layout tables, and the quality floor |
| Functionality | "Can users understand what the interface does, find primary actions, and complete tasks without guessing?" Use it to find out | Name the task and where the user has to guess |

## False positives

- The brand really is purple: use it from tokens, not Tailwind's defaults.
- Inter as body text in a dense product UI is a fine choice; the tell is Inter as the only identity.
- Cards suit independently actionable items: a repo list, a kanban board.
- A dense dashboard repeats radius and shadow; that's consistency, if the values come from tokens.
- Marketing pages use marketing language. Flag it when it's vague, not when it exists.
- A design system or component library defines the defaults on purpose. Scan its docs and stories; don't flag its token definitions or its variant names (an `elevated` card).

## What the scan catches

<!-- chat: skip -->

`kit slop` reads UI files line by line with the `on: [ui]` rules in `kit.d/slop.yml` (the file types are set in `go/internal/slop`): `ui-placeholder`, `ui-emoji-label`, `ui-default-gradient`, `ui-gradient-text`, `ui-marketing`, and the tier 3 `ui-glass`, `ui-eyebrow`, `ui-chrome-glyph`.

`guard-tokens` blocks an edit that uses a token the project never defines: a `var(--x)` with no fallback, or a Tailwind v4 color shade outside the default palette and the project's `@theme`. A contrast claim needs a number, and `kit contrast <fg> <bg>` prints the ratio and the WCAG levels it passes. The claim verifier sends back a contrast, "matches the design", or "responsive" claim that no measurement or screenshot backs.

<!-- chat: end -->

`ui-default-gradient`, `ui-gradient-text`, and `ui-glass` are house style, since no published source names them. On 1,217 pre-2022 human UI files and Laravel Jetstream's Tailwind stubs, they never fired. `ui-eyebrow` fired 6 times on Jetstream, which is why it's tier 3.

The scan can't see layout (identical card grids, hero metric blocks, section order, nested cards), motion without reduced-motion handling (that needs the whole project), or anything a token resolves at build time. Those belong to the review above. A false block on a correct design costs more trust than a missed gradient, so the scan errs toward silence.
