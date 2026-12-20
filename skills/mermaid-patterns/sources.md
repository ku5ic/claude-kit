# mermaid-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Mermaid docs: https://mermaid.js.org/
- Changelog: https://raw.githubusercontent.com/mermaid-js/mermaid/develop/packages/mermaid/CHANGELOG.md
- Releases: https://github.com/mermaid-js/mermaid/releases
- mermaid-cli releases: https://github.com/mermaid-js/mermaid-cli/releases

### Version notes

Checked: 2026-12-20 against https://github.com/mermaid-js/mermaid/releases and https://github.com/mermaid-js/mermaid-cli/releases

- 13.0.0 (2026-12-16): current, a rewrite on a DOM-free core; the v12 syntax carries over. The `rounded` curve row moved from 11.13 to 13.0: the 11.13 changelog names it, but the 12.4.1 config schema and the 13 migration guide both give `basis` as the 12.x default.
- 12.4.1 (2026-12-01): the last 12.x. 12.4.0 (2026-11-27) made `agentflow` the keyword. 11.17.2 (2026-08-25) is the last 11.x.
- mermaid-cli 12.2.0 (2026-11-02) depends on `mermaid ^12.2.0`; `mmdc --version` prints only the CLI's version.
- 2026-12-02: rewritten to the pattern skill standard. `syntax.md`, `config.md`, and `rendering.md` went into the four standard files. Added upgrade rows from 11.0 to 12.4, traps from the flowchart, sequence, state, class, ER, quadrant, xychart, theming, and usage pages, and the tooling rows. Cut: the pie and quadrant syntax lines, which state no failure, and `mermaid.init`, deprecated in v10 and still working; the directive deprecation joined the frontmatter practice. The theming page says every type but swimlane uses the global default layout, dagre, while the layouts page, the 12.0.0 changelog, and `config.schema.yaml` (`layout` default `elk`) say ELK; the upgrades row follows the three. Reproduced 2026-11-27 with Typora's bundled Mermaid 12.2.0, rendering one file's charts at once through `mermaidAPI.render`: shared ids swapped nodes between charts, and a pie's `title` showed in the others.

### Claims

- Mermaid 13.0.0: https://github.com/mermaid-js/mermaid/releases/tag/mermaid%4013.0.0
- Mermaid 12.4.1: https://github.com/mermaid-js/mermaid/releases/tag/mermaid%4012.4.1
- mermaid-cli 12.2.0 and its `mermaid` range: https://raw.githubusercontent.com/mermaid-js/mermaid-cli/12.2.0/package.json
- `mmdc --version` prints the CLI's version: https://github.com/mermaid-js/mermaid-cli/blob/master/src/index.js

## reference/upgrades.md

### Claims

- 13.0 rows: https://mermaid.js.org/config/migration.html
- 12.4 `agentflow`: https://raw.githubusercontent.com/mermaid-js/mermaid/develop/packages/mermaid/CHANGELOG.md
- 12.3 edge IDs, the legacy ER renderer: https://raw.githubusercontent.com/mermaid-js/mermaid/develop/packages/mermaid/CHANGELOG.md
- 12.1 `elk.orientFeedbackEdges`: https://raw.githubusercontent.com/mermaid-js/mermaid/develop/packages/mermaid/CHANGELOG.md
- 12.0 ELK default and the diagrams it covers, the tiny build: https://mermaid.js.org/config/layouts.html, https://mermaid.js.org/config/usage.html
- 12.0 `redux-color` and `neo` for ten types, every other type on `default` and `classic`: https://mermaid.js.org/config/theming.html
- 12.0 `defaultRenderer` removed and ignored, the runtime requirements, 11.17.2 the last 11.x: https://github.com/mermaid-js/mermaid/releases/tag/mermaid%4012.0.0, https://github.com/mermaid-js/mermaid/releases
- mmdc 12.0 flags, Puppeteer 25, Node.js 22.13: https://github.com/mermaid-js/mermaid-cli/releases/tag/12.0.0
- 11.17 `classDiagram` unified renderer: https://raw.githubusercontent.com/mermaid-js/mermaid/develop/packages/mermaid/CHANGELOG.md
- 11.17 xychart legend: https://mermaid.js.org/syntax/xyChart.html
- 11.16.1 `mermaidAPI.setConfig()`: https://raw.githubusercontent.com/mermaid-js/mermaid/develop/packages/mermaid/CHANGELOG.md; `mermaid.initialize` preferred: https://mermaid.js.org/config/usage.html
- 11.15 state diagram `%`: https://raw.githubusercontent.com/mermaid-js/mermaid/develop/packages/mermaid/CHANGELOG.md
- 11.14 element ID prefix: https://raw.githubusercontent.com/mermaid-js/mermaid/develop/packages/mermaid/CHANGELOG.md
- 11.13 `htmlLabels`, plain labels: https://raw.githubusercontent.com/mermaid-js/mermaid/develop/packages/mermaid/CHANGELOG.md
- 11.10 `-beta` dropped: https://raw.githubusercontent.com/mermaid-js/mermaid/develop/packages/mermaid/CHANGELOG.md
- 11.9 `packet`: https://raw.githubusercontent.com/mermaid-js/mermaid/develop/packages/mermaid/CHANGELOG.md
- 11.0 `mermaidAPI` deprecated, `useMaxWidth`: https://github.com/mermaid-js/mermaid/releases/tag/v11.0.0

## reference/anti-patterns.md

### Claims

- A lowercase `end`, `A---oB`, `%%` after code, `linkStyle`, subgraph `direction`, external CSS, `stroke-dasharray`: https://mermaid.js.org/syntax/flowchart.html
- `~~~` links count in `linkStyle`: https://raw.githubusercontent.com/mermaid-js/mermaid/develop/packages/mermaid/src/diagrams/flowchart/flowDb.ts
- A `;` or `#`, the word `end`, a hex color on a `box`: https://mermaid.js.org/syntax/sequenceDiagram.html
- A transition between composite states, `classDef` on states: https://mermaid.js.org/syntax/stateDiagram.html
- A comma in a generic: https://mermaid.js.org/syntax/classDiagram.html
- An ER entity name with a space: https://mermaid.js.org/syntax/entityRelationshipDiagram.html
- Quadrant positions, border color, `xAxisPosition`: https://mermaid.js.org/syntax/quadrantChart.html
- xychart axes, quoting, per-point labels: https://mermaid.js.org/syntax/xyChart.html
- A negative pie value: https://mermaid.js.org/syntax/pie.html
- `maxEdges`, `maxTextSize`, and the secure keys: https://raw.githubusercontent.com/mermaid-js/mermaid/develop/packages/mermaid/src/schemas/config.schema.yaml
- `themeVariables` on `base` only, hex colors only: https://mermaid.js.org/config/theming.html
- `securityLevel` values: https://mermaid.js.org/config/usage.html
- A subgraph no edge crosses, the cluster map: https://raw.githubusercontent.com/mermaid-js/mermaid/develop/packages/mermaid/src/rendering-util/layout-algorithms/dagre/mermaid-graphlib.js
- The same id in two charts, a large re-architecture: https://github.com/mermaid-js/mermaid/issues/4369
- A `title` in a shared file, the diagram title: https://raw.githubusercontent.com/mermaid-js/mermaid/develop/packages/mermaid/src/diagrams/common/commonDb.ts
- `mermaidAPI.render` has no queue: https://raw.githubusercontent.com/mermaid-js/mermaid/develop/packages/mermaid/src/mermaidAPI.ts; `mermaid.render` queues: https://raw.githubusercontent.com/mermaid-js/mermaid/develop/packages/mermaid/src/mermaid.ts
- `mermaid.run` ids and `deterministicIds`: https://raw.githubusercontent.com/mermaid-js/mermaid/develop/packages/mermaid/src/utils.ts, https://raw.githubusercontent.com/mermaid-js/mermaid/develop/packages/mermaid/src/schemas/config.schema.yaml
- An `mmdc` pass, each chart on its own page: https://github.com/mermaid-js/mermaid-cli/blob/master/src/index.js

## reference/practices.md

### Claims

- Frontmatter `config:`: https://mermaid.js.org/config/configuration.html, https://mermaid.js.org/config/directives.html; the secure keys: https://raw.githubusercontent.com/mermaid-js/mermaid/develop/packages/mermaid/src/schemas/config.schema.yaml
- `id["..."]`, entity codes: https://mermaid.js.org/syntax/flowchart.html
- `darkMode`: https://mermaid.js.org/config/theming.html
- `accTitle` and `accDescr`: https://mermaid.js.org/config/accessibility.html
- Event bindings and `bindFunctions`: https://mermaid.js.org/config/usage.html

## reference/tooling.md

### Claims

- `mmdc` exit code, one image per fence, Puppeteer: https://github.com/mermaid-js/mermaid-cli/blob/master/src/index.js, https://github.com/mermaid-js/mermaid-cli/blob/master/src/cli.js
- `mermaid.parse` and `suppressErrors`: https://mermaid.js.org/config/usage.html
- `mermaid.parse` returns `false` in Node.js: https://github.com/mermaid-js/mermaid/issues/6370
