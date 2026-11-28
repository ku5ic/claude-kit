# Anti-patterns

Severity rubric: `skills/report-format`.

## `Marshal.load` on data from outside

`failure`. `Marshal.load` can rebuild almost any class loaded in the process, which can lead to remote code execution. Never unmarshal user input or other untrusted data.

## `YAML.unsafe_load`, or `YAML.load` on Ruby before 3.1

`failure` on untrusted input. Since 3.1, Psych 4 makes `YAML.load` safe by default, allowing basic classes and symbols only. `unsafe_load`, and `load` on older Rubies, build arbitrary objects. Use `YAML.safe_load` with `permitted_classes:` for what the data needs.

## A shell command built from input

`failure`. `Kernel.exec`, `system`, `spawn`, backticks, `%x[]`, and `IO.popen` must never run an unknown or unsanitized command.

## `Kernel#open` or `URI.open` with a dynamic argument

`failure`. Before 4.0, a leading `|` makes `open` start a process. RuboCop's `Security/Open` flags both with dynamic data.

## `eval` of a built string

`failure` when any part comes from input. `Kernel#eval` and `Binding#eval` run it as code. RuboCop's `Security/Eval` flags both.

## `rescue Exception`

`warning`. A bare `rescue` catches `StandardError` and its subclasses. RuboCop's `Lint/RescueException` flags rescuing `Exception`. Rescue the specific class.

## An empty `rescue`

`warning`. The error is gone with no trace, and RuboCop's `Lint/SuppressedException` flags it. Handle it, or let it raise.

## `retry` with no limit

`warning`. The Ruby docs warn that `retry` can loop forever. Count attempts and re-raise past the limit.

## A plain call chained after `&.`

`warning`. `a&.b.c` still raises `NoMethodError` when `a` is nil, since `.c` runs on the nil. Use `&.` all the way, or handle nil once.

## A constant holding a mutable literal

`warning`. Any caller can change the array or hash a constant points to. Freeze it, as in `ALLOWED = %w[a b].freeze`.

## Overriding `equal?`

`failure`. `equal?` is object identity and must never be overridden. Override `==` for value equality.

## `OpenStruct` in new code

`info`. RuboCop's `Style/OpenStructUse` discourages it, and since 4.0 `ostruct` is a bundled gem. Use `Data`, `Struct`, or a Hash.
