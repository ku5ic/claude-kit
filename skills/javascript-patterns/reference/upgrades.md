# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| Node 26.15.1 | Every earlier 26.x can have its memory corrupted by `JSON.parse()` on malformed input (CVE-2026-143945, critical), and `try`/`catch` doesn't help. 24 and 22 aren't affected | 26.15.1 or later in the base image, `.nvmrc`, `.tool-versions`, and CI |
| Node 26.15.0, 24.24.0, 22.24.0 | Security release of 2026-12-09: four high-severity fixes, among them a TLS client that keeps `authorized: true` after switching to an untrusted certificate (CVE-2026-143942) | One of these or later on its line |
| Node 26 | `--experimental-transform-types` is removed | Write only erasable TypeScript for Node's type stripping, or compile with a build step |
| Node 26 | `Temporal` is a global, on by default | `Temporal` for new date and time code, in place of parsing strings with `Date` |
| Node 26 | `ServerResponse.prototype.writeHeader()` and the `node:_stream_*` modules are removed | `writeHead()`, and `node:stream` |
| Node 26 | `module.register()` is runtime-deprecated | `module.registerHooks()` |
| ES2026 | `Error.isError(value)` | `Error.isError(e)` in place of `e instanceof Error`, which fails across realms |
| ES2026 | `Array.fromAsync(asyncIterable)` | It in place of a `for await` loop that pushes into an array; `Array.from` doesn't take an async iterable |
| ES2026 | `Map` and `WeakMap` `getOrInsert()` and `getOrInsertComputed()` | Them in place of `if (!m.has(k)) m.set(k, v)` |
| Node 25.4 | `require()` of a synchronous ES module is no longer experimental | `--no-require-module` turns it off (the Node 22.12 row) |
| Node 25.2 | Type stripping is stable, and its flag is `--no-strip-types` | `--no-strip-types` turns it off (the Node 22.18 row) |
| Node 25 | `fs.F_OK`, `fs.R_OK`, `fs.W_OK`, and `fs.X_OK` are removed | `fs.constants.F_OK` and its siblings |
| Node 25 | `SlowBuffer` is removed | `Buffer.allocUnsafeSlow(size)` |
| Node 25 | The `recursive` option of `fs.rmdir` is removed | `fs.rm(path, { recursive: true, force: true })` |
| Node 25 | Corepack is no longer distributed with Node | Install Corepack yourself where the project relies on it |
| ES2025 | Import attributes; Node 22 dropped import assertions | `import data from "./data.json" with { type: "json" }`, never `assert { type: "json" }` |
| ES2025 | `RegExp.escape(string)` | It in place of a hand-written escape before `new RegExp(input)` |
| Node 24 | `url.parse()` is runtime-deprecated | `new URL(input)`, the WHATWG URL API |
| Node 24 | Explicit resource management is on (V8 13.6), and `Symbol.dispose` and `Symbol.asyncDispose` left experimental in 24.2 | `using` and `await using` for a resource with a dispose method (`practices.md`) |
| Node 24 | `--experimental-permission` is renamed | `--permission` |
| Node 23.11 | Passing `args` to `spawn` or `execFile` with `shell: true` is deprecated | Drop `shell`, and pass the arguments as the array |
| Node 23 | `util.isArray`, the other `util.is*` checks, and `util.log` are removed, after a runtime deprecation in 22 | `Array.isArray()`, `typeof`, and the checks `node:util` still documents |
| Node 22.18 | Type stripping runs `.ts` files by default, on the 23 line from 23.6. Enums, namespaces with runtime code, and parameter properties fail, and `.ts` files under `node_modules` are refused | TypeScript's `erasableSyntaxOnly`, so the compiler reports the syntax Node can't strip |
| Node 22.12 | `require()` of a synchronous ES module is on by default, also on 23.0 and 20.19, and a module graph with top-level `await` throws `ERR_REQUIRE_ASYNC_MODULE` | `require()` for an ES module without top-level `await`; `import()` for one with it |
| Node 22.7 | Syntax detection is on: a `.js` file with ES module syntax, in a package with no `"type"`, runs as an ES module after a second parse, with a warning | Set `"type"` in `package.json` (`package-json.md`) |
| Node 22 | `crypto.createCipher()` and `crypto.createDecipher()` are removed | `crypto.createCipheriv()` and `crypto.createDecipheriv()` |
