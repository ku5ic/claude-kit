# Anti-patterns

Severity levels: the report-format skill.

Contents: promises and async (floating promises, `forEach`, sequential awaits, event handlers, streams), errors and the process (thrown values, `uncaughtException`, `process.exit`, `'error'` events), injection and unsafe input (`eval`, `exec`, prototype pollution, ReDoS, `Math.random`, `Buffer`), values and numbers (`==`, `||`, floats, money, large integers, `isNaN`, `typeof`, arrays), language traps (`var`, implicit globals, `with`, `this`, ASI, octal), built-ins (`sort`, `parseInt`, `Date`, regex `lastIndex`, sparse arrays, `JSON`), and modules (`require` with `import`, `exports`, top-level `await`, the lockfile, sync APIs in a server).

## `saveUser(user)` with no `await`, `return`, or `.catch()`

`failure`. A rejected promise nobody handles raises an uncaught exception, which ends the process under Node's default `--unhandled-rejections=throw`. Await it, return it, or end a deliberate fire-and-forget call with `.catch()`.

Enforced by: `@typescript-eslint/no-floating-promises`, on in `recommended-type-checked`, which needs type information; `promise/catch-or-return` reports only `.then()` chains, on in eslint-plugin-promise's `recommended`.

## `items.forEach(async (item) => { await save(item) })`

`failure`. `forEach` expects a synchronous callback and doesn't wait for the promises, so the caller continues before any save finishes and their rejections go unhandled.

```js
items.forEach(async (item) => {
  await save(item);
}); // wrong
await Promise.all(items.map((item) => save(item))); // right
```

## `const a = fetchA(); const b = fetchB(); await a; await b`

`warning`. If `b` rejects while `a` is still pending, the rejection is unhandled, whatever `catch` the caller has. Await `Promise.all([a, b])` or `Promise.allSettled`.

## `emitter.on("data", async (chunk) => { ... })`

`warning`. An `async` event handler that throws becomes an unhandled rejection, since the emitter ignores the returned promise. Catch inside the handler.

## `readable.pipe(writable)` with no error handling

`warning`. When the readable errors, the writable isn't closed, and the open stream leaks memory. Close each stream on error.

## `throw "not found"`

`failure`. A caught value is expected to be an `Error` with a `message`; a string has neither a stack nor the properties a handler reads. Throw an `Error` or a subclass.

Enforced by: `no-throw-literal`, off by default; `@typescript-eslint/only-throw-error`, on in `recommended-type-checked`.

## `catch (err) { log(err.code) }` with no type check

`warning`. `throw` accepts any value, so the caught value may not be an `Error`, and `err.cause` may not be one either. Check `err instanceof X` or `Error.isError(err)` before reading its properties, and match a Node error by `err.code`, since its `message` may change in any version.

## `catch {}`

`warning`. An empty block swallows the error. Handle it, rethrow it, or leave a comment saying why it's safe to ignore.

Enforced by: `no-empty`, on by default.

## `process.on("uncaughtException", log)` that carries on

`failure`. The process is in an undefined state after an uncaught exception, and the Node docs say it isn't safe to resume normal operation. Use the handler only for synchronous cleanup before the process exits.

## `console.log(result); process.exit(0)`

`warning`. `process.exit()` ends the process before pending writes to stdout finish, which are asynchronous on pipes on POSIX, so output is lost. Set `process.exitCode` and let the process exit on its own.

Enforced by: `n/no-process-exit`, on in eslint-plugin-n's recommended configs.

## An `EventEmitter` that can emit `"error"` with no `"error"` listener

`warning`. An `"error"` event with no listener is thrown and ends the process. Listen for `"error"` on every emitter or stream that can emit it.

## `eval(input)` or `new Function(body)`

`failure`. Both run a string as code with the caller's privileges, an injection sink, and a strict CSP forbids them. Use `JSON.parse` for data and a lookup object for dispatch.

Enforced by: `no-eval`, `no-new-func`, and `no-implied-eval`, off by default; `@typescript-eslint/no-implied-eval`, on in `recommended-type-checked`.

## `exec(\`convert ${file}\`)` with user input

`failure`. `exec` runs the string through a shell, so shell metacharacters in the input run commands. Use `execFile` or `spawn` with an argument array and no `shell` option.

## `Object.assign(target, JSON.parse(body))` or a recursive merge of parsed input

`failure`. A `__proto__` key in the parsed object triggers the prototype setter when merged by `Object.assign`, a `for...in` copy, or a deep merge, and pollutes `Object.prototype`. Validate the input against a schema that rejects extra keys, copy with spread, which triggers no setters, or merge into a `Map` or an `Object.create(null)` object.

## `new RegExp(pattern).test(input)` with a user-supplied pattern or a nested quantifier

`warning`. A vulnerable regular expression can take exponential time on crafted input and block the event loop. Keep regular expressions that validate user input simple, and escape user text with `RegExp.escape` on ES2025+.

## `Math.random()` for a token, an ID, or a password

`failure`. `Math.random()` isn't cryptographically secure. Use `crypto.getRandomValues()`.

## `new Buffer(size)` or `Buffer(input)`

`failure`. The `Buffer()` constructor is deprecated for usability issues that can lead to security issues. Use `Buffer.alloc()`, `Buffer.from()`, or `Buffer.allocUnsafe()`.

Enforced by: `n/no-deprecated-api`, on in eslint-plugin-n's recommended configs.

## `Buffer.allocUnsafe(size)` sent before every byte is written

`warning`. Its memory isn't initialized and may hold sensitive data from earlier allocations. Use `Buffer.alloc()` unless the code fills the whole buffer first.

## `if (a == b)`

`warning`. Loose equality converts types before comparing, so its result is hard to predict. Use `===` and `!==`; `x == null` is the one form that reads as intended, true only for `null` and `undefined`.

Enforced by: `eqeqeq`, off by default; its `null: "ignore"` option allows `x == null`.

## `const port = config.port || 3000`

`warning`. `||` replaces every falsy value, so a configured `0`, `""`, or `false` is lost. Use `??`, which replaces only `null` and `undefined`.

## `0.1 + 0.2 === 0.3`

`warning`. Floats aren't exact, and `0.1 + 0.2` is `0.30000000000000004`, so `===` fails. Compare within a tolerance suited to the numbers' magnitude; `Number.EPSILON` fits only values near 1.

Enforced by: `no-loss-of-precision` reports only literals that lose precision, on by default.

## `const total = price * quantity` on a currency amount in a `Number`

`failure`. Kit choice. Float arithmetic on money drifts. Use integer minor units (cents) or a decimal library, never a `Number` holding a fractional amount.

## `JSON.parse(body).id` on an ID above 2^53

`failure`. Integers outside `Number.MIN_SAFE_INTEGER` to `Number.MAX_SAFE_INTEGER` lose precision, and `JSON.parse` corrupts them before a reviver sees them. Send such IDs as strings, and parse them to `BigInt` where arithmetic is needed.

## `JSON.stringify({ id: 1n })` or `1n + count`

`warning`. Serializing a `BigInt` throws a `TypeError`, and so does mixing one with a `Number` in arithmetic. Convert it to a string at the boundary, and coerce both operands to one type before arithmetic, minding that a `BigInt` coerced to a `Number` can lose precision.

## `Math.round(-0.5)`

`info`. `Math.round` rounds an exact half toward positive infinity, so `Math.round(0.5)` is `1` and `Math.round(-0.5)` is `-0`. Round negative halves explicitly where the sign matters.

## `isNaN(value)`

`warning`. Global `isNaN` coerces its argument first, so `isNaN("123ABC")` is `true`. Use `Number.isNaN`, and `Number.isFinite` over `isFinite`.

Enforced by: `no-restricted-globals`, off by default and empty until configured; `use-isnan`, on by default, reports only comparisons with `NaN`.

## `typeof value === "object"` as an object check

`warning`. `typeof null` is `"object"`, and arrays are objects too. Check `value !== null`, and use `Array.isArray` for arrays.

## `value instanceof Array`

`warning`. It's `false` for an array from another realm, such as an iframe. Use `Array.isArray`.

## `console.log(order)` left in production code

`warning`. Kit choice. Leftover debugging is dead code (`skills/kit-rules/reference/change.md` section 4). Delete it, and send logging that stays through a structured logger.

Enforced by: `no-console`, off by default.

## `var count = 0`

`warning`. Kit choice. `var` is function-scoped, hoisted as `undefined`, and redeclarable without error. Use `const`, or `let` when the binding is reassigned, never `var`.

Enforced by: `no-var` and `prefer-const`, off by default.

## `total = 0` with no declaration

`failure`. Assigning an undeclared name creates a global in sloppy mode and throws in strict mode and modules.

Enforced by: `no-undef`, on by default.

## `with (obj) { ... }`

`failure`. `with` causes confusing bugs, blocks optimization, and is a syntax error in strict mode and modules.

Enforced by: `no-with`, on by default.

## `setTimeout(this.tick, 1000)` or a callback that reads `this`

`warning`. `this` depends on how a function is called, and a callback is usually called with `this` as `undefined`. Use an arrow function, which keeps the surrounding `this`, or `bind`.

## `{ total: () => this.price * this.qty }` as an object method

`warning`. An arrow function has no own `this`, `arguments`, or `super`, so it shouldn't be a method. Use method syntax, `total() { ... }`.

## `return` followed by a line break and the value

`failure`. Automatic semicolon insertion ends the statement after `return`, which returns `undefined`. Keep the expression on the same line as `return`, `throw`, or `yield`, and start no line with `(`, `[`, or a template literal without a semicolon before it.

Enforced by: `no-unreachable` and `no-unexpected-multiline`, on by default.

## `const mode = 0755`

`warning`. A `0`-prefixed literal is legacy octal, and a syntax error in strict mode. Use `0o755`.

Enforced by: `no-octal`, on by default.

## `numbers.sort()`

`failure`. With no compare function, `sort` compares elements as strings, so `80` sorts before `9`. Pass `(a, b) => a - b`. `sort` also sorts in place; use `toSorted()` to keep the original.

## `parseInt(value)` on a number, or as `Math.trunc`

`warning`. `parseInt` converts its argument to a string first, so `parseInt(1e21, 10)` is `1`, and without a radix it infers one from the string. Use `Math.trunc` for numbers and pass the radix for strings.

## `new Date("03/04/2026")`

`warning`. Only the ISO date time format parses the same everywhere; other strings are implementation-defined. With no offset, a date-only ISO string is UTC and a date-time string is local time, and months count from `0`. Use `Temporal` on Node 26+, or parse ISO strings only.

## `const re = /x/g; if (re.test(a)) ... if (re.test(b))`

`warning`. A `g` or `y` regex keeps `lastIndex` after a match, so the next `test` on another string starts mid-string. Drop the flag for a yes-or-no check, or reset `lastIndex`.

## `new Array(3).forEach(fn)` or `arr.length = n` to pad

`warning`. Empty slots aren't elements, and `forEach`, `map`, and other iteration methods skip them. Use `Array.from({ length: n }, fn)`, which never makes a sparse array.

## `for (const i in array)`

`warning`. `for...in` visits inherited enumerable properties and gives string keys. Use `for...of`, a numeric `for`, or `forEach`.

## `JSON.parse(text, (key, value) => { if (key === "date") return new Date(value) })`

`warning`. A reviver that returns `undefined` deletes the property, so every untransformed value is dropped. Return the value unchanged on every path it doesn't transform.

## `require("./x.js")` and `import y from "./y.js"` in one file

`failure`. ES module `import` statements are a syntax error in CommonJS, and `require` isn't defined in an ES module. Use one system per file, and bridge with `import()` from CommonJS or `module.createRequire()` from an ES module.

## `exports = { load, save }`

`failure`. It rebinds the local `exports` variable and exports nothing. Assign `module.exports = { load, save }`.

## Top-level `await` in a `.cjs` file or a module other code `require()`s

`failure`. Top-level `await` works only in ES modules, and `require()` of a module graph that uses it throws `ERR_REQUIRE_ASYNC_MODULE`. A top-level `await` that never resolves exits Node with code 13.

Enforced by: `n/no-top-level-await`, off by default.

## `.gitignore` listing `package-lock.json`

`warning`. The npm docs say the lockfile is meant to be committed, and `npm ci` needs it. Commit the one that matches the package manager.

## `fs.existsSync(path)` before `fs.readFileSync(path)`

`warning`. The file can change between the check and the use. Open or read it directly and handle the `ENOENT` error.

## `fs.readFileSync`, `crypto.pbkdf2Sync`, or `zlib.inflateSync` in a request handler

`warning`. A synchronous API blocks the event loop and every other request until it completes. Use the asynchronous form in a server; large `JSON.parse` and `JSON.stringify` calls block it too.
