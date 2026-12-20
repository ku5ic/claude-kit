# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| 13.0 | `mermaid.mermaidAPI` is removed, config is frozen after `initialize()`, and `render()` ignores its container argument and only throws on an error | `mermaid.initialize`, `render`, `parse`, and `run`; per-call config as `render(id, text, { config })` |
| 13.0 | ELK, tidy-tree, hand-drawn, icons, math, interactions, and HTML labels are separate packages. Without the package the chart still renders, with a warning and a built-in fallback | `mermaid.registerPlugins([...])`, or `@mermaid-js/mermaid-max` for most of them at once |
| 13.0 | ELK isn't the default layout, and `layout: elk` without `@mermaid-js/layout-elk` falls back to `layered` | Register the package where a chart depends on ELK |
| 13.0 | `default` and `dark` are new themes, every diagram type draws in `default`, and `look` is ignored | `theme: classic` or `theme: classic-dark` for the 12.x colors |
| 13.0 | The default flowchart edge curve is `rounded`, not `basis` | `flowchart.curve: 'basis'` for smooth curves |
| 13.0 | An HTML tag past the basic inline set, such as `<div>` or `<table>`, renders as text, and `<img>` is off | `<b>`, `<i>`, `<br>`, and links in labels; `imageLabels: true` in `mermaid.initialize` for images |
| 13.0 | `themeCSS` and `dompurifyConfig` are removed, and `securityLevel` `sandbox` and `antiscript` map to `strict` with a warning | `strict`, or the new `stricter`, which allows relative links only |
| 13.0 | Imported from npm, Mermaid no longer renders `.mermaid` elements on page load; the CDN builds still do | `mermaid.run()`, or `startOnLoad: true` |
| 13.0 | Native ESM on Node.js 20 or later and ES2022 browsers; the tiny build is gone | `@mermaid-js/mermaid-base` with the diagram packages a page needs |
| 12.4 | `agentflow` is the keyword, and `agentflow-beta` stays as an alias | `agentflow` |
| 12.3 | A flowchart edge ID may no longer contain `[ ] ( ) { } \|` | Rename the edge ID without them |
| 12.3 | The legacy ER renderer is removed | None |
| 12.1 | `elk.orientFeedbackEdges` is on by default: an edge feeding back into a subgraph routes downstream, so existing ELK layouts with one change | `elk.orientFeedbackEdges: false` keeps the old routing |
| 12.0 | On 12.x, ELK is bundled and the default layout for flowchart, state, class, ER, requirement, use case, and agentflow diagrams. The tiny build omits ELK and falls back to dagre | `layout: dagre` for the old layout, on 12.x only |
| 12.0 | `redux-color` is the default theme and `neo` the default look for ten diagram types, by config key `agentflow`, `flowchart`, `swimlane`, `class`, `er`, `requirement`, `sequence`, `state`, `usecase`, and `venn`; every other type keeps `default` and `classic` | On 12.x, `theme: default` with `look: classic` for the old look; on 13, the 13.0 theme row |
| 12.0 | `defaultRenderer` is gone from the flowchart, class, and state config. An old setting is ignored, not rejected | `layout` |
| 12.0 | Mermaid 12.x requires ES2024, Safari 17.4 or later, and Node.js 22.12 or later | Stay on 11.17.2, the last 11.x, where the runtime is older |
| mmdc 12.0 | `--pdfFit` is removed and PDFs fit by default; `--width` and `--height` are replaced by `--size`; `--iconPacks` loads only from `node_modules`; `--cssFile` goes through `themeCSS`. Needs Puppeteer 25 and Node.js 22.13 | `--pdf-paper-format=Letter` for the old PDF size, `--size`, and `--iconPacksNamesAndUrls` for an icon pack URL |
| 11.17 | `classDiagram` renders with the unified renderer by default | `class: { defaultRenderer: 'dagre-d3' }` for the legacy one, on 11.x only |
| 11.17 | A quoted name before an xychart series, `bar "name" [...]`, adds it to the legend; an unnamed series stays out | Name each series the legend should show |
| 11.16.1 | `mermaidAPI.setConfig()` is deprecated and has no effect | `mermaid.initialize` |
| 11.15 | In a state diagram, a single `%` no longer starts a comment | `%%` |
| 11.14 | Internal element IDs (nodes, edges, markers, clusters) are prefixed with the diagram's SVG id, so an exact selector such as `#arrowhead` stops matching | `[id$="-arrowhead"]` in custom CSS or JS |
| 11.13 | `flowchart.htmlLabels` is deprecated | The root-level `htmlLabels` |
| 11.13 | A plain flowchart label wraps on its own, `\n` breaks a line, and text that looks like markdown ("1.", "- x") stays plain | Markdown in double quotes and backticks: ``id["`_markdown_ **text**`"]`` |
| 11.10 | `xychart`, `block`, and `sankey` drop the `-beta` suffix | The keyword without `-beta` |
| 11.9 | `packet` leaves beta | `packet` |
| 11.0 | `mermaidAPI` is deprecated | `mermaid.render` or `mermaid.run` |
| 11.0 | `useMaxWidth` defaults to true for gitGraph and sankey | `useMaxWidth: false` under the diagram's key for the old fixed width |
