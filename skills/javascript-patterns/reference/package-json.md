# package.json

## `"type": "module"`

`info`. `"type"` sets the module system for every `.js` file whose nearest parent `package.json` it's in; with no `"type"`, `.js` is CommonJS. Set it explicitly, since Node 22.7+ otherwise detects ES module syntax with a second parse and a warning.

## `"exports"` added to a published package

`warning`. Once `"exports"` is defined, every subpath it doesn't list is closed to importers, `package.json` included, which the Node docs call a likely breaking change. Release it as a major version, or list every entry point consumers use.

## `"exports"` with both `"import"` and `"require"` conditions

`warning`. Consumers that load both get two copies of the package, with two separate states, so singletons split and `instanceof` across them is `false`. Ship one entry point, or document the constraint.

## `"engines": { "node": ">=26" }`

`info`. Kit choice. Set `engines.node` to the Active LTS at minimum. npm only warns on a mismatch unless `engine-strict` is set, and eslint-plugin-n's `no-unsupported-features` rules read it.
