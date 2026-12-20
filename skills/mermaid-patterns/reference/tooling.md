# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| mermaid-cli 12.2 (`mmdc`) | No lint rules. It renders each chart with Mermaid in a headless browser through Puppeteer, and a parse or render error prints to stderr and exits 1 | None | `mmdc -i diagram.mmd -o out.svg`; a Markdown input renders one image per mermaid fence, `out-1.svg`, `out-2.svg`, and so on |
| `mermaid.parse` (Mermaid 13.0) | Validates syntax without rendering; it throws on an error, or returns `false` with `suppressErrors: true` | None | A browser, or from 13 Node.js. On 12.4 in Node.js it returns `false` for valid input (mermaid-js/mermaid#6370), so a `false` there proves nothing |
