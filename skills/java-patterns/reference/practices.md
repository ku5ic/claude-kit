# Practices

From the Java SE API docs and the virtual threads guide.

## `--enable-preview`

`warning`. A preview feature needs `--enable-preview` and can change between releases. Never suggest one for code that ships without it. Still preview or incubating in 27: primitive types in patterns, `instanceof`, and `switch`; structured concurrency; lazy constants; the Vector API; and PEM encodings.
