# Practices

## `import` and `export` in new code

`info`. Kit choice. New code is an ES module; CommonJS (`require`, `module.exports`) stays only in code that's already CommonJS.

## `const cache = new Map()` for keys from input

`info`. Kit choice. A `Map` holds only the keys put into it, so user-provided keys can't collide with or override the prototype. Use a `Map` for keys from input or data and for non-string keys, and a plain object for a fixed set of keys known in the code. A `Map` keys objects by identity, iterates in insertion order, and has `size`.
