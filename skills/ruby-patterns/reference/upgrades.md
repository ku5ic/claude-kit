# Upgrades

A bundled gem, unlike a default gem, must be in the `Gemfile` or gemspec before code under Bundler requires it.

| Since | Change | Do instead |
| --- | --- | --- |
| 4.0 | ostruct, pstore, benchmark, logger, rdoc, win32ole, irb, reline, readline, and fiddle became bundled gems | Add each one the code requires to the `Gemfile` |
| 4.0 | CGI left the default gems, except `cgi/escape` | `require "cgi/escape"` for the escape methods, or the `cgi` gem |
| 4.0 | `SortedSet` is no longer an autoloaded constant | The `sorted_set` gem and `require "sorted_set"` |
| 4.0 | `Set` and `Pathname` are core classes. `Set#inspect` prints a display like an array literal | Drop `require "set"`, and update tests that match the old `Set` text |
| 4.0 | Passing arguments to `Set#to_set` and `Enumerable#to_set` is deprecated | Call `to_set` with no arguments |
| 4.0 | A line starting with `\|\|`, `&&`, `and`, or `or` continues the line before it | Lead a continued condition with the operator, like a leading `.` |
| 4.0 | `Array#rfind` is added | `ary.rfind { ... }` over `ary.reverse_each.find { ... }` |
| 4.0 | A leading `\|` in `Kernel#open` and the `IO` class methods no longer starts a process. 3.3 deprecated it, `URI.open` included | `IO.popen` to run a command |
| 4.0 | `Ractor::Port` replaces `Ractor.yield`, `Ractor#take`, `close_incoming`, and `close_outgoing`, which are gone. The Ractor API is still experimental | `Ractor::Port` |
| 4.0 | `*nil` no longer calls `nil.to_a` | Expect `*nil` to splat nothing, whatever `nil.to_a` returns |
| 4.0 | `Net::HTTP` no longer sets `Content-Type: application/x-www-form-urlencoded` on a request with a body | Set the header where the request needs it |
| 4.0 | `Process::Status#&` and `#>>` are removed, and `ObjectSpace._id2ref` is deprecated | Remove the calls |
| 4.0 | A top-level `Ruby` module is defined. 3.4 reserved the name and warns on defining it | Name the app's own constants something else |
| 4.0 | A "wrong number of arguments" backtrace names the receiver's class or module | Update tests that match the old text |
| 3.4 | `it` in a block with no ordinary parameters names the block's first parameter. 3.3 warned on such a call | `it()` or `self.it` to call a method named `it`, and `it` over `_1` in a one-line block |
| 3.4 | Mutating a string literal in a file without the `frozen_string_literal` comment warns, under `-W:deprecated` or `Warning[:deprecated] = true` | `+"literal"` for a string the code mutates |
| 3.4 | Mutating the string `Symbol#to_s` returns warns | `+sym.to_s`, which copies when mutating would warn |
| 3.4 | Prism is the default parser | `--parser=parse.y` selects the old one |
| 3.4 | A block or keyword arguments in an index assignment (`a[0, &b] = 1`, `a[k: 1] = 2`) are no longer allowed | Call the `[]=` method |
| 3.4 | Error messages and backtraces quote with a single quote, not a backtick, and name the class, as in `'Object#foo'`. `Hash#inspect` prints `{user: 1}` and `{"a" => 1}` | Update tests that match the old text |
| 3.4 | `Hash.new(key: :value)` raises, since keyword arguments now configure the hash, such as `capacity:`. 3.3 warned | `Hash.new({key: :value})` for a Hash default |
| 3.4 | `"1.E-1".to_f` returns 0.1, not 1.0, and `Kernel#Float` accepts a decimal with its fraction omitted | Check parsing that relied on the old result |
| 3.4 | `Integer#**` returns an `Integer` where it used to return `Float::INFINITY` for a large result | Check code that tests for `Infinity` |
| 3.4 | `Range#step` iterates with `+` for every type | Check `step` over non-numeric ranges |
| 3.4 | `Range#size` raises `TypeError` for a range that can't be iterated | Check the range type before `size` |
| 3.4 | The `URI` default parser follows RFC 3986, not RFC 2396 | Test URI parsing of unusual input |
| 3.4 | `Timeout.timeout` rejects a negative value | Clamp computed timeouts at zero |
| 3.4 | `Refinement#refined_class` is removed | `Refinement#target` |
| 3.4 | mutex_m, getoptlong, base64, bigdecimal, observer, abbrev, resolv-replace, rinda, drb, nkf, syslog, and csv became bundled gems. 3.3 warned on requiring them without a `Gemfile` entry | Add each one the code requires to the `Gemfile` |
| 3.3 | racc became a bundled gem, and `ext/readline` is retired | `racc` in the `Gemfile`; reline, or the `readline-ext` gem |
| 3.3 | `Kernel#lambda` with a non-lambda, non-literal block raises `ArgumentError` | Pass a literal block, or use the proc as it is |
| 3.3 | `Array#pack` and `String#unpack` raise `ArgumentError` on an unknown directive | Fix the directive string |
| 3.3 | `Time.new` with a string argument is stricter: a date-only string such as `"2023-12-20"` raises | `Time.new(2023, 12, 20)` |
| 3.3 | `NoMethodError` messages no longer call `#inspect` on the receiver, as in "for an instance of Array" | Update tests that match the old text |
| 3.3 | `Socket#recv` and `recv_nonblock` return `nil`, not an empty string, on a closed connection, and `recvmsg` returns `nil` too | Check for `nil` where the code checked for `""` |
