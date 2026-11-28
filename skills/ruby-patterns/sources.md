# ruby-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Ruby downloads, with the supported branches: https://www.ruby-lang.org/en/downloads/
- Ruby NEWS for the next release: https://raw.githubusercontent.com/ruby/ruby/master/NEWS.md
- RuboCop Lint, Security, and Style cops: https://docs.rubocop.org/rubocop/latest/cops_lint.html, https://docs.rubocop.org/rubocop/latest/cops_security.html, https://docs.rubocop.org/rubocop/latest/cops_style.html

### Version notes

Checked: 2026-11-28 against https://www.ruby-lang.org/en/news/2026/11/18/ruby-4-0-10-released/ and https://www.ruby-lang.org/en/downloads/

- 4.0 (4.0.0 on 2025-12-25, 4.0.10 current on 2026-11-18): `Set` and `Pathname` in core, leading-operator line continuation, `Ractor::Port`, more default gems made bundled. 3.4.13 and 3.3.14 are the other supported releases, and 3.2 is end of life.
- 4.1 is in development on master and not released. Its NEWS deprecates `ruby2_keywords` and removes `ObjectSpace._id2ref`.

## reference/idioms.md

### Claims

- Features by version, 4.0 rows: https://www.ruby-lang.org/en/news/2025/12/25/ruby-4-0-0-released/
- Features by version, 3.4 `it`: https://raw.githubusercontent.com/ruby/ruby/v3_4_0/NEWS.md
- Features by version, 3.2 rows: https://www.ruby-lang.org/en/news/2022/12/25/ruby-3-2-0-released/
- Features by version, 3.1 rows: https://www.ruby-lang.org/en/news/2021/12/25/ruby-3-1-0-released/
- Features by version, 3.0 row: https://www.ruby-lang.org/en/news/2020/12/25/ruby-3-0-0-released/
- Keyword arguments, separation and delegation: https://www.ruby-lang.org/en/news/2019/12/12/separation-of-positional-and-keyword-arguments-in-ruby-3-0/
- Keyword arguments, `ruby2_keywords` deprecation: https://raw.githubusercontent.com/ruby/ruby/master/NEWS.md
- Pattern matching: https://docs.ruby-lang.org/en/4.0/syntax/pattern_matching_rdoc.html
- Data and Struct: https://docs.ruby-lang.org/en/4.0/Data.html
- Frozen string literals, the magic comment: https://docs.ruby-lang.org/en/4.0/syntax/comments_rdoc.html
- Frozen string literals, the 3.4 warning: https://raw.githubusercontent.com/ruby/ruby/v3_4_0/NEWS.md

## reference/upgrades.md

### Claims

- Gems that left the default set, 4.0, CGI, `SortedSet`: https://raw.githubusercontent.com/ruby/ruby/master/doc/NEWS/NEWS-4.0.0.md
- Gems that left the default set, 3.4 and the Gemfile rule: https://raw.githubusercontent.com/ruby/ruby/v3_4_0/NEWS.md
- Gems that left the default set, 3.3: https://raw.githubusercontent.com/ruby/ruby/master/doc/NEWS/NEWS-3.3.0.md
- 4.0, every item: https://raw.githubusercontent.com/ruby/ruby/master/doc/NEWS/NEWS-4.0.0.md and https://www.ruby-lang.org/en/news/2025/12/25/ruby-4-0-0-released/
- 4.0, Ractor still experimental: https://docs.ruby-lang.org/en/4.0/Ractor.html
- 3.4, every item: https://raw.githubusercontent.com/ruby/ruby/v3_4_0/NEWS.md
- 3.3, every item: https://raw.githubusercontent.com/ruby/ruby/master/doc/NEWS/NEWS-3.3.0.md

## reference/anti-patterns.md

### Claims

- `Marshal.load` on data from outside: https://docs.ruby-lang.org/en/4.0/Marshal.html
- `YAML.unsafe_load`, Psych 4 safe by default: https://www.ruby-lang.org/en/news/2021/12/25/ruby-3-1-0-released/ and https://docs.ruby-lang.org/en/4.0/Psych.html
- A shell command built from input: https://docs.ruby-lang.org/en/4.0/security/command_injection_rdoc.html
- `Kernel#open` or `URI.open`, `eval`: https://docs.rubocop.org/rubocop/latest/cops_security.html
- `rescue Exception`, an empty `rescue`, a plain call chained after `&.`: https://docs.rubocop.org/rubocop/latest/cops_lint.html and https://docs.ruby-lang.org/en/4.0/syntax/exceptions_rdoc.html
- `retry` with no limit: https://docs.ruby-lang.org/en/4.0/syntax/exceptions_rdoc.html
- A constant holding a mutable literal, `OpenStruct`: https://docs.rubocop.org/rubocop/latest/cops_style.html
- Overriding `equal?`: https://docs.ruby-lang.org/en/4.0/Object.html
