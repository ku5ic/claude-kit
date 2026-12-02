# Diagram style

## Readability

- Every fence starts with the config frontmatter from Colors. `useMaxWidth: false` makes a large graph render at full size with a scroll, instead of shrinking to the page width. For a C4 view, the frontmatter goes above the file's content, which otherwise stays verbatim.
- Large C4 views get split, not shrunk. A container view over 12 nodes becomes 2 or 3 files, each one cluster of containers plus the externals that cluster touches. When this run made the split, the `c4-containers.mmd` it split and its `.svg` are deleted, and the report's header line names each file deleted. A node keeps the same label in every file it appears in, and its id takes that file's prefix. Each view is embedded under its own provenance line.
- The report is one file of charts, under the mermaid-patterns skill's multi-chart entries in `reference/anti-patterns.md`. Each C4 file prefixes its ids with its view (`ctx_`, `<cluster>_`), and each drawn diagram with its own.
- Node labels run 1 to 4 words. Paths and detail go in the prose, the table, or a C4 file's `%% path:` comment.
- Edges carry a label only when it adds information: a count, a verb that isn't "uses". A C4 view labels every line ([c4.md](c4.md)).

## Colors

One muted palette everywhere: slate blue for the repo's own parts, sage for people, sand for external systems, terracotta for risk.

The config frontmatter, as the first lines of every fence. It sets the slate blue every node gets by default, and themes edges, quadrants, pie slices and bars to match:

```yaml
---
config:
  theme: base
  flowchart:
    useMaxWidth: false
    nodeSpacing: 50
    rankSpacing: 70
  themeVariables:
    fontSize: 18px
    fontFamily: Inter, system-ui, sans-serif
    primaryColor: "#e8eef6"
    primaryTextColor: "#1f3550"
    primaryBorderColor: "#4a6fa5"
    lineColor: "#7b8794"
    secondaryColor: "#e4efe6"
    tertiaryColor: "#f4eee5"
    quadrant1Fill: "#f6e1d8"
    quadrant2Fill: "#f4eee5"
    quadrant3Fill: "#eef1f4"
    quadrant4Fill: "#e8eef6"
    quadrantPointFill: "#c8664a"
    pie1: "#4a6fa5"
    pie2: "#5b8a6b"
    pie3: "#a8875e"
    pie4: "#c8664a"
    pie5: "#8a7bb0"
    pie6: "#5f9ea0"
    pie7: "#b0a58f"
    xyChart:
      plotColorPalette: "#4a6fa5"
---
```

In C4 files and drawn flowcharts, mark people with `classDef person fill:#e4efe6,stroke:#5b8a6b,color:#23422d`, external nodes with `classDef ext fill:#f4eee5,stroke:#a8875e,color:#4a3d2c`, C4 system subgraphs with `classDef boundary fill:#ffffff,stroke:#4a6fa5,color:#4a6fa5` (otherwise they take the sand of externals), and hotspot nodes with `classDef hot fill:#f6e1d8,stroke:#c8664a,color:#5a2a1c`.
