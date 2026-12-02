# Anti-patterns

Severity rubric: `skills/report-format`.

Contents: unsafe input (`Marshal`, YAML, `JSON.load`, shell commands, `open`, `eval`, `send`, regexp anchors and input, `rand`), errors (`rescue Exception`, rescue order, empty `rescue`, `return` in `ensure`, `retry`, `Timeout`), objects and values (`&.`, constants, shared defaults, `equal?`, `method_missing`), threads and processes, legacy APIs (`crypt`, `OpenStruct`, `ruby2_keywords`), and pattern matching and `Struct`.

## `Marshal.load(data)` on data from outside

`failure`. `Marshal.load` can rebuild almost any class loaded in the process, which can lead to remote code execution. Never unmarshal user input or other untrusted data; use JSON or another format that loads only simple types.

Enforced by: `rubocop` `Security/MarshalLoad`, on by default.

## `YAML.unsafe_load`, or `YAML.load` on Ruby before 3.1

`failure` on untrusted input. Since 3.1, Psych 4 makes `YAML.load` safe by default, allowing basic classes and symbols only. `unsafe_load`, and `load` on older Rubies, build arbitrary objects. Use `YAML.safe_load` with `permitted_classes:` for what the data needs.

Enforced by: `rubocop` `Security/YAMLLoad`, on by default, for Ruby 3.0 and older.

## `JSON.load(input)`

`failure` on untrusted input. The docs warn that `JSON.load` is dangerous with JSON from untrusted users, since it can build Ruby objects. Use `JSON.parse`.

Enforced by: `rubocop` `Security/JSONLoad`, on by default.

## `system("convert #{input}")`

`failure`. `Kernel.exec`, `system`, `spawn`, backticks, `%x[]`, and `IO.popen` must never run an unknown or unsanitized command.

## `open(path)` or `URI.open(url)` with a dynamic argument

`failure`. Before 4.0, a leading `|` makes `open` start a process, and the same holds for `IO.read`, `IO.write`, `IO.readlines`, and `IO.foreach`. Use `File.open` or `File.read`.

Enforced by: `rubocop` `Security/Open`, on by default; `Security/IoMethods`, off by default.

## `eval(code)` with any part from input

`failure`. `Kernel#eval` and `Binding#eval` run the string as Ruby code.

Enforced by: `rubocop` `Security/Eval`, on by default.

## `obj.send(params[:method])`

`failure`. The security docs say never to pass user input as `send`'s first argument, and `public_send` is dangerous too, since `send` itself is public. Check the name against an allowlist.

## `/^\d+$/` to validate input

`failure`. `^` and `$` match at any line break, so `"1\nevil"` passes. Use `\A` and `\z` to match the whole string.

## `Regexp.new(input)`

`warning`. The docs advise against compiling untrusted input as a pattern. To search for text, pass it to `String#include?`, or escape it with `Regexp.escape`.

## `rand` or `Random` for a token

`failure`. The PRNG isn't for cryptographic use. Use `SecureRandom`.

## `rescue Exception`

`warning`. A bare `rescue` catches `StandardError` and its subclasses. Rescuing `Exception` also catches `Timeout::ExitException`, which `Timeout.timeout` raises to stop the block. Rescue the specific class.

Enforced by: `rubocop` `Lint/RescueException`, on by default.

## `rescue StandardError` before `rescue ArgumentError`

`warning`. A class rescued after its superclass never reaches its handler. Rescue the specific class first.

Enforced by: `rubocop` `Lint/ShadowedException`, on by default.

## `rescue` with an empty body

`warning`. The error is gone with no trace. Handle it, or let it raise.

Enforced by: `rubocop` `Lint/SuppressedException`, on by default; a body that's only a comment passes.

## `return` inside `ensure`

`warning`. It takes precedence over a raised exception, which is silently thrown away. Return from the method body.

Enforced by: `rubocop` `Lint/EnsureReturn`, on by default.

## `retry` with no limit

`warning`. `retry` restarts the `begin` block, and the docs warn it can loop forever. Count attempts and re-raise past the limit.

## `Timeout.timeout(5) { untrusted_call }`

`warning`. The block can rescue the timeout's exception or hold it off in `ensure`, so the docs say it can't enforce a timeout on untrusted code. Don't rely on it to stop a block you don't control.

## `a&.b.c`

`warning`. `&.` skips only the next call, so `.c` still runs on `nil` and raises `NoMethodError`. Use `&.` at every level, or handle `nil` once.

Enforced by: `rubocop` `Lint/SafeNavigationChain`, on by default.

## `ALLOWED = %w[a b]`

`warning`. Any caller can change the array or hash a constant points to. Freeze it, as in `ALLOWED = %w[a b].freeze`.

Enforced by: `rubocop` `Style/MutableConstant`, on by default.

## `Hash.new([])`

`warning`. Every missing key shares the one default object, so `h[:a] << 1` changes the default for all keys. Use a block, `Hash.new { |h, k| h[k] = [] }`.

Enforced by: `rubocop` `Lint/SharedMutableDefault`, off by default.

## `Array.new(3, [])`

`warning`. Every element is the same object. Use the block form, `Array.new(3) { [] }`, for a mutable element.

## `def equal?(other)`

`failure`. `equal?` is object identity and must never be overridden. Override `==` for value equality.

## `def method_missing(name, *args)` that never calls `super`

`warning`. A name the method doesn't handle never reaches the ancestors' `method_missing`. Call `super` for it, so they can pick it up.

## `Thread.new { ... }` never joined

`warning`. When the main thread ends, every other thread is killed, mid-work. Call `join` on the threads whose work must finish.

## `spawn` or `fork` with no `Process.wait` or `Process.detach`

`info`. The child becomes a zombie process. Wait for it, or detach it.

## `String#crypt` for a password

`failure`. The docs call it legacy and say not to use it any longer.

## `OpenStruct` in new code

`info`. Its docs advise against it, built from untrusted data it's a security issue, and since 4.0 `ostruct` is a bundled gem. Use `Data`, `Struct`, or a Hash.

Enforced by: `rubocop` `Style/OpenStructUse`, off by default.

## `ruby2_keywords` in new code

`info`. The 4.1 development line deprecates it, with removal planned for 4.4. Delegate with `(...)`.

Enforced by: `rubocop` `Lint/UselessRuby2Keywords`, off by default, for a method that doesn't need it.

## `case value` / `in {status: "ok"}` meant to match exactly

`warning`. A hash pattern matches even with other keys present, while an array pattern must match the whole array. Only `in {}` requires an empty hash; add `**nil` to reject extra keys.

## `case/in` with no `else`

`warning`. A value no branch matches raises `NoMatchingPatternError`, unlike `case/when`, which returns `nil`. Add `else` when a miss is expected.

## `Struct.new(:x, :y, keyword_init: false).new(x: 1, y: 2)`

`info`. No error is raised; the keywords become one Hash in `x`. Leave `keyword_init` unset to take keywords.
