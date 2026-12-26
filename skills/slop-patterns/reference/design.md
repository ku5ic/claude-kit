# Design slop

A visual decision nobody made. Given no constraint, a model fills each free choice (font, palette, layout, radius, motion) with the most common value it has seen, so every subject gets the same page.

The test is never "is it ugly". Ask whether this choice would change if the product, the audience, or the brief changed. If not, it's a default, and the default is the tell.

## The brief wins

1. When the brief names a look, build that look, even one the tables call a tell.
2. Read the project's tokens first: Tailwind v4 `@theme`, `tailwind.config.*`, CSS custom properties, a `DESIGN.md`, a design-system package.
3. A value from those tokens is a decision. A raw default (`indigo-500`, `rounded-2xl` on everything) in a project with its own tokens is the tell.

## Two looks to avoid by default

- A purple or indigo gradient, Inter, a centered hero, three rounded icon cards, and soft shadows.
- What a model reaches for next: a cream background with a serif display and a terracotta accent, near-black with one acid accent, or a broadsheet of hairline rules.

Swapping the first for the second is the same mistake.

## Copy in the UI

| Tell | Instead |
| --- | --- |
| Marketing verbs: supercharge, empower, unlock, enterprise-grade | What the product literally does |
| Slogans: "X, reimagined", "Not just a tool. A platform.", "Simple. Fast. Secure." | One claim with a fact behind it |
| Generic buttons: "Get started", "Learn more", "Submit" | What happens: "Create workspace", "Save changes" |
| One action named two ways ("Publish", then "Your post is live!") | One word throughout: "Publish", "Published" |
| "Oops! Something went wrong" | What happened and how to fix it |
| Mood copy in an empty state: "Nothing to see here yet!" | The next action |
| Title Case Buttons | Sentence case |
| Lorem ipsum, "Feature one" | Real content from the brief |

Accessibility is a separate WCAG audit. Handle `prefers-reduced-motion`, visible focus, and AA contrast in every change all the same.
