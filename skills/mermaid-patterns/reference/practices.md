# Practices

## Frontmatter `config:`

`info`. Configure a diagram in a YAML frontmatter block before its type line, not a `%%{init: ...}%%` directive, deprecated since 10.5.0. Its config overrides the site config, except the secure keys (`secure`, `securityLevel`, `startOnLoad`, `maxTextSize`, `suppressErrorRendering`, `maxEdges`), which only `mermaid.initialize` sets.

```yaml
---
config:
  theme: base
  themeVariables:
    primaryColor: "#00ff00"
---
```

## `id["..."]` for punctuation or unicode

`info`. Quote a label that holds punctuation or unicode text. An entity code is base 10, so `#35;` is `#`.

## `darkMode: true` on a dark background

`info`. It changes how derived colors are calculated, so a dark theme on a dark page sets it.

## `accTitle` and `accDescr`

`info`. Mermaid writes them to the SVG's `<title>` and `<desc>` with `aria-labelledby` and `aria-describedby`. `accTitle:` and single-line `accDescr:` take a colon and end at the line's end; a multi-line `accDescr { ... }` takes no colon.

## Event bindings after the SVG is in the DOM

`info`. When rendering through the API, insert the SVG, then call the bind function the render returned, so click handlers attach.
