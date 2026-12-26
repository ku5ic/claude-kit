# Design tells

Choices a model makes by default, each fine when the brief or the project's tokens ask for it. How to walk these tables: [design-review.md](design-review.md).

Contents: color, typography, layout, surfaces and effects, motion, icons and imagery, template chrome.

## Color

| Tell | Instead |
| --- | --- |
| Purple, indigo, or violet gradient on the hero, headline, or primary button | A palette derived from the subject: 4 to 6 named colors with roles (base, surface, text, accent, signal) |
| Gradient text on headings or big numbers | Solid color; emphasis from size, weight, or position. Gradient text also fails contrast easily |
| Neon or cyan accents on dark, glowing borders | One accent with one job, at full contrast |
| Radial glow or blurred blobs behind content | Remove; depth comes from surface levels |
| Five or six saturated colors at equal weight | One dominant, one accent, one neutral; decide what earns the accent |
| Cream surface by reflex | Fine when the subject calls for it |
| A tinted near-black (`#0B0B0B`, `#111`) everywhere | The palette's own text color |

## Typography

| Tell | Instead |
| --- | --- |
| Inter, Geist, Roboto, or the system stack as the display face | A face chosen for the subject. Inter can stay for body text if a distinct display face carries identity |
| One word in the headline italic, bold, or colored | The whole headline carries the treatment, or none of it |
| A tracked-out uppercase eyebrow over every heading | Drop it, or keep it where it names a real category |
| A pill badge above the hero headline ("New", "Introducing v2") | The news in the headline, or nothing |
| A headline that fills the first screen | A size from a type scale |
| Italic serif display as an editorial shortcut | Only for editorial subjects |
| Headings and body nearly the same size or weight | A scale with clear steps |
| Monospace for small labels by reflex | Only for code, ids, tabular figures |
| Lines past about 80 characters | `max-w-prose` or a `ch` max width |

## Layout

| Tell | Instead |
| --- | --- |
| Centered hero: headline, subline, two buttons | Open with the most characteristic thing in the subject's world: a demo, real data, one sentence |
| Three or six identical icon-heading-text cards | Rank the points; give the important one room; drop the weak ones |
| Hero metric block: big number, small label, three stats | The number in context, or none |
| Bento grid with no reason for its cell sizes | Cells sized by content, or a plain flow |
| Cards inside cards | Whitespace and proximity; cards only for independently actionable items |
| `01 / 02 / 03` markers on things that aren't a sequence | Numbers only for steps, timelines, rankings |
| One gap size everywhere | Tight inside groups, wide between them |
| Hero, Logos, Features, Testimonials, Pricing, FAQ, CTA, for any product | Order by what this audience needs first |

## Surfaces and effects

| Tell | Instead |
| --- | --- |
| One large radius on cards, buttons, inputs, and images alike | A radius scale tied to element size and role |
| The same soft shadow under every card | Elevation only where something floats: menus, dialogs, drag |
| Hairline border and diffuse shadow on one surface | An edge or an elevation, not both |
| Glass panels and frosted cards by reflex | Only where layering is real, like a sheet over a map |
| A thick colored left border on a plain card | Side stripes for status only: alert, quote |
| Grid, dot, or noise backgrounds as decoration | A plain surface unless the texture means something |
| Gradient washes between sections | Spacing and a type change |

## Motion

| Tell | Instead |
| --- | --- |
| Fade-and-slide-up on every section | One orchestrated moment, or none |
| Hover lift on every card | Hover feedback only on things you can act on |
| Bounce easing on routine actions | Standard easing |
| A pulsing dot on state that never changes | A dot tied to a real state, with a text label |
| A scrolling logo marquee | A static row, or nothing |
| Any motion without `prefers-reduced-motion` handling | Always handle it; it's also an accessibility failure |

## Icons and imagery

| Tell | Instead |
| --- | --- |
| Emoji as UI icons in nav, headings, buttons, cards | One icon set; emoji only in copy, for tone |
| An icon in a tinted rounded square over every feature heading | The icon inline with its label, or none |
| Blob and abstract-circle hero art | Real screenshots, photos, or nothing |
| Placeholder images or an empty `src` | Real assets, or the layout without the slot |
| Icons with no accessible name | `aria-hidden` when decorative, a label when the icon is the content |

## Template chrome

Small pieces that show up whatever the subject:

- Meta strings joined with a middle dot (U+00B7).
- Labels shaped `WORD - fragment`, or the same with an em dash (U+2014).
- A right arrow (U+2192) or `->` after every link and button label.
- "Live", "Beta", "New" badges with nothing live, beta, or new behind them.
- Status dots and colored tags on nav items.
- A "Trusted by" row of placeholder logos.
