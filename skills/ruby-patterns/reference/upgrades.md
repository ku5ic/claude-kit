# Upgrades

What each release removed or moved. Check the project's Ruby version before applying a row.

## Gems that left the default set

Under Bundler, a bundled gem must be listed in the `Gemfile` before code requires it.

| Release | Became bundled gems                                                                                     |
| ------- | ------------------------------------------------------------------------------------------------------- |
| 4.0     | ostruct, pstore, benchmark, logger, rdoc, win32ole, irb, reline, readline, fiddle                       |
| 3.4     | mutex_m, getoptlong, base64, bigdecimal, observer, abbrev, resolv-replace, rinda, drb, nkf, syslog, csv |
| 3.3     | racc                                                                                                    |

- 4.0 removed CGI from the default gems, except the `cgi/escape` methods such as `CGI.escape` and `CGI.escapeHTML`.
- 4.0 removed `SortedSet`. Code that uses it needs the `sorted_set` gem.

## 4.0

- A leading `|` in `Kernel#open` and the IO methods no longer starts a process. 3.3 deprecated it.
- `Ractor::Port` replaces `Ractor.yield`, `Ractor#take`, `close_incoming`, and `close_outgoing`, which are gone. The Ractor API is still marked experimental.
- `*nil` no longer calls `nil.to_a`.
- `Net::HTTP` no longer sets `Content-Type: application/x-www-form-urlencoded` on its own. Set it where the request needs it.
- `Process::Status#&` and `#>>` are removed. `ObjectSpace._id2ref` is deprecated.

## 3.4

- Prism is the default parser. `--parser=parse.y` selects the old one.
- A block or keyword arguments in an index assignment (`a[0, &b] = 1`, `a[k: 1] = 2`) are a syntax error.
- Error messages and backtraces quote with single quotes and name the class: `'Object#foo'`. `Hash#inspect` prints `{user: 1}` and `{"a" => 1}`. A test matching the old text breaks.
- `Range#size` raises `TypeError` for a range that can't be iterated.

## 3.3

- Forking through `Kernel#open` and `URI.open` is deprecated, and removed in 4.0.
- `Kernel#lambda` with a block that isn't a literal lambda raises `ArgumentError`.
- `Array#pack` and `String#unpack` raise `ArgumentError` on an unknown directive.
