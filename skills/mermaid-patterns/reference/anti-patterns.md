# Anti-patterns

<!-- chat: skip -->

Severity rubric: `skills/report-format`.

<!-- chat: end -->

Contents: flowchart (`end`, `---o`, comments, `linkStyle`, subgraph `direction`, external CSS, `stroke-dasharray`), sequence (`;` and `#`, `end`, box colors), state, class, and ER syntax, charts (quadrant, xychart, pie), limits, themes and security, and rendering (several charts in one file, `mermaidAPI.render`, `mermaid.run` ids, `mmdc`).

## A lowercase `end` in a flowchart label

`failure`. It breaks the flowchart. Capitalize the word or any letter in it, or quote the label.

```mermaid
A[end] --> B
A[End] --> B
```

## `A---oB` or `A---xB`

`warning`. A node id starting with `o` or `x` right after `---` draws a circle or cross edge to `B`, not a line to `oB`. Put a space before the id, or capitalize its first letter.

## `%%` after code on the same line

`warning`. Everything from `%%` to the end of the line is a comment, flow syntax included. A comment is a line of its own.

## `linkStyle` counted without the `~~~` links

`warning`. `linkStyle` takes edge indexes in definition order, from 0, and invisible `~~~` links count, so skipping them styles the wrong edge.

```mermaid
linkStyle 1,2,7 color:blue;
```

## A subgraph `direction` with a node linked outside the subgraph

`warning`. The `direction` is ignored and the subgraph takes its parent's. Keep every link of a subgraph that sets `direction` inside it, or drop the `direction`.

## External CSS on a diagram

`warning`. Internal ids are prefixed with the SVG element id, which outranks the external rule, so it's silently overridden. Use `classDef`.

## A comma in `stroke-dasharray`

`warning`. Commas delimit Mermaid's style list. Escape each one as `\,`.

```mermaid
classDef dashed stroke-dasharray: 5,5
classDef dashed stroke-dasharray: 5\,5
```

## A `;` or `#` in a sequence message

`warning`. A semicolon can stand for a line break, so it splits the message. Write `#59;` for `;` and `#35;` for `#`.

## The word `end` in a sequence message

`failure`. It can break the diagram. Wrap it in `()`, `""`, `{}`, or `[]`.

## A hex color on a sequence `box`

`warning`. `#` starts a comment there, so `#ff0000` isn't read as a color. Use a color name or `rgb()`, `rgba()`, `hsl()`, or `hsla()`, before the box's description.

## A transition between states inside two different composite states

`warning`. A state diagram can't define it.

## `classDef` on a start, end, or composite state

`warning`. A state diagram's `classDef` can't be applied to start or end states, or to or within composite states.

## A comma in a class diagram generic

`failure`. Generics that include a comma aren't supported.

## An ER entity name with a space, unquoted

`failure`. A name can include spaces only inside double quotes: `"name with space"`.

## `quadrant-1` placed top left

`warning`. `quadrant-1` is top right, `quadrant-2` top left, `quadrant-3` bottom left, and `quadrant-4` bottom right.

## A quadrant point styled with a border color and no `stroke-width`

`info`. The border color has no effect without `stroke-width`.

## `xAxisPosition: top` on a quadrant chart with points

`info`. With points, the x-axis always renders at the bottom.

## Categories on an xychart y-axis

`failure`. The y-axis takes only a numeric range, `y-axis title min --> max`. Categories go on the x-axis: `x-axis "title" [a, "b c", d]`.

## Unquoted xychart text with a space

`failure`. A title, axis title, or category with a space goes in `"`.

## Per-point labels on an xychart `bar`

`warning`. They're for `line` only. A `bar` accepts the syntax and ignores the labels.

## A negative pie value

`failure`. Values are positive numbers, up to two decimal places. A negative value is an error.

## A flowchart over `maxEdges` edges or a diagram over `maxTextSize` characters

`failure`. `maxEdges` defaults to 500 on 12.x and to 5,000 on 13. `maxTextSize` defaults to 50000. Both are secure keys, so frontmatter can't raise them. Only the site's `mermaid.initialize` can.

## `themeVariables` on a theme other than `base`

`warning`. Only the `base` theme can be customized. Set `theme: base` with the variables.

## A color name in `themeVariables`

`warning`. The theming engine recognizes only hex colors: `#ff0000` works, `red` doesn't.

## `securityLevel: loose`, or `antiscript` before 13, on a site that renders untrusted diagrams

`failure`. `loose` allows HTML tags in labels and enables click handlers. So does `antiscript` before 13, which removes only script elements. Keep the default `strict`, which encodes tags and disables clicks. Before 13, `sandbox` renders in a sandboxed iframe; 13 maps `sandbox` and `antiscript` to `strict`.

## A subgraph no edge crosses, in a file with other charts

`warning`. A viewer rendering the charts at once fails the layout with "undefined is not an object (evaluating '....get(E.id).node=E')": dagre lays out such a subgraph as a graph of its own through a module-level cluster map the renders share. Draw the grouping without a subgraph, or join it with an edge that crosses its border.

## The same id in two charts of one file

`warning`. A viewer rendering the charts at once swaps their nodes. Prefix each chart's node and subgraph ids with its own short name.

## A `title` in a chart that shares a file

`warning`. The diagram title is module-level state, so a viewer rendering the charts at once shows it in the others. Set no `title`, in the first line or the frontmatter, and name the chart in the heading above it.

## `mermaidAPI.render` called once per chart

`warning`. It has no queue, so the calls render at once and share module-level state, the source of the three entries above; Mermaid's maintainers call making every diagram safe to render at once a large re-architecture. `mermaid.render` queues calls and runs them one at a time, and 13 removes `mermaidAPI`.

## `mermaid.run` without `deterministicIds`

`warning`. Each SVG is named `mermaid-` plus `Date.now()`, so two charts rendered in the same millisecond share an id. Set `deterministicIds: true`.

## An `mmdc` pass taken as proof a file renders

`warning`. `mmdc` renders each chart alone, so it misses what breaks when a viewer renders them at once, and its Mermaid may differ from the viewer's. Check the multi-chart entries above by reading the file.
