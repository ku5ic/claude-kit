# ruby-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Ruby releases: https://www.ruby-lang.org/en/downloads/releases/
- Ruby branches and their maintenance status: https://www.ruby-lang.org/en/downloads/branches/
- Ruby NEWS for 4.0, 3.4, and 3.3: https://raw.githubusercontent.com/ruby/ruby/master/doc/NEWS/NEWS-4.0.0.md, https://raw.githubusercontent.com/ruby/ruby/v3_4_0/NEWS.md, https://raw.githubusercontent.com/ruby/ruby/master/doc/NEWS/NEWS-3.3.0.md
- Ruby NEWS for the next release: https://raw.githubusercontent.com/ruby/ruby/master/NEWS.md
- Ruby security docs: https://docs.ruby-lang.org/en/4.0/security/security_rdoc.html
- RuboCop Lint, Security, and Style cops: https://docs.rubocop.org/rubocop/latest/cops_lint.html, https://docs.rubocop.org/rubocop/latest/cops_security.html, https://docs.rubocop.org/rubocop/latest/cops_style.html

### Version notes

Checked: 2026-12-20 against https://www.ruby-lang.org/en/downloads/releases/, https://www.ruby-lang.org/en/downloads/branches/, and https://www.ruby-lang.org/en/news/

- 4.0 (4.0.0 on 2025-12-25, 4.0.10 current on 2026-11-18): `Set` and `Pathname` in core, leading-operator line continuation, `Ractor::Port`, more default gems made bundled. 4.0 and 3.4 (3.4.13) are in normal maintenance, 3.3 (3.3.14) in legacy maintenance with end of life expected 2027-03-31, and 3.2 reached end of life on 2026-04-01. 4.0.10, 3.4.13, and 3.3.14 fix the Regexp and String case-conversion vulnerabilities of 2026-11-18.
- 3.4 (2024-12-25): `it`, Prism by default, chilled string literals, new error-message quoting.
- 4.1.0 is not released; preview2 shipped 2026-12-08. Its NEWS makes `Class.allocate` raise, removes `Socket.gethostbyname` and `ObjectSpace._id2ref`, deprecates `ruby2_keywords` for removal in 4.4, freezes `Regexp` instances and `Symbol#to_s` results, and makes prism a bundled gem.

### Claims

- Default 4.0, branch status: https://www.ruby-lang.org/en/downloads/branches/

## reference/upgrades.md

### Claims

- Bundled gems must be in the `Gemfile`: https://raw.githubusercontent.com/ruby/ruby/master/doc/NEWS/NEWS-3.3.0.md
- 4.0 rows: https://raw.githubusercontent.com/ruby/ruby/master/doc/NEWS/NEWS-4.0.0.md and https://www.ruby-lang.org/en/news/2025/12/25/ruby-4-0-0-released/
- 4.0, Ractor still experimental: https://docs.ruby-lang.org/en/4.0/Ractor.html
- 3.4 rows: https://raw.githubusercontent.com/ruby/ruby/v3_4_0/NEWS.md
- 3.4, `Hash.new` with keyword arguments: https://docs.rubocop.org/rubocop/latest/cops_lint.html (`Lint/HashNewWithKeywordArgumentsAsDefault`)
- 3.4, `+"literal"` copies when mutating would warn: https://docs.ruby-lang.org/en/4.0/String.html
- 3.3 rows: https://raw.githubusercontent.com/ruby/ruby/master/doc/NEWS/NEWS-3.3.0.md

## reference/anti-patterns.md

### Claims

- `Marshal.load`: https://docs.ruby-lang.org/en/4.0/Marshal.html
- `YAML.unsafe_load`, Psych 4 safe by default: https://raw.githubusercontent.com/ruby/ruby/v3_1_0/NEWS.md and https://docs.ruby-lang.org/en/4.0/Psych.html
- `JSON.load`: https://docs.ruby-lang.org/en/4.0/JSON.html
- A shell command built from input: https://docs.ruby-lang.org/en/4.0/security/command_injection_rdoc.html
- `open` and the IO methods with a leading `|`: https://docs.rubocop.org/rubocop/latest/cops_security.html and https://raw.githubusercontent.com/ruby/ruby/master/doc/NEWS/NEWS-4.0.0.md
- `eval`: https://docs.rubocop.org/rubocop/latest/cops_security.html and https://docs.ruby-lang.org/en/4.0/security/security_rdoc.html
- `send` with user input, `^` and `$`, `Regexp.new(input)`: https://docs.ruby-lang.org/en/4.0/security/security_rdoc.html
- `rand` for a token: https://docs.ruby-lang.org/en/4.0/Random.html
- `rescue Exception`, an empty `rescue`, shadowed exceptions, `return` in `ensure`, `a&.b.c`: https://docs.rubocop.org/rubocop/latest/cops_lint.html and https://docs.ruby-lang.org/en/4.0/syntax/exceptions_rdoc.html
- `Timeout::ExitException` and `Timeout.timeout` on untrusted blocks: https://docs.ruby-lang.org/en/4.0/Timeout.html
- `retry` with no limit: https://docs.ruby-lang.org/en/4.0/syntax/exceptions_rdoc.html
- `a&.b.c`, `&.` skips one call: https://docs.ruby-lang.org/en/4.0/syntax/calling_methods_rdoc.html
- A constant holding a mutable literal: https://docs.rubocop.org/rubocop/latest/cops_style.html and https://docs.ruby-lang.org/en/4.0/syntax/comments_rdoc.html
- `Hash.new([])`: https://docs.ruby-lang.org/en/4.0/Hash.html
- `Array.new(3, [])`: https://docs.ruby-lang.org/en/4.0/Array.html
- Overriding `equal?`: https://docs.ruby-lang.org/en/4.0/Object.html
- `method_missing` without `super`: https://docs.ruby-lang.org/en/4.0/BasicObject.html
- Threads never joined: https://docs.ruby-lang.org/en/4.0/Thread.html
- `spawn` with no wait: https://docs.ruby-lang.org/en/4.0/Kernel.html
- `String#crypt`: https://docs.ruby-lang.org/en/4.0/String.html
- `OpenStruct`: https://docs.ruby-lang.org/en/3.4/OpenStruct.html, https://docs.rubocop.org/rubocop/latest/cops_style.html, and the 4.0 NEWS
- `ruby2_keywords`: https://raw.githubusercontent.com/ruby/ruby/master/NEWS.md and https://docs.ruby-lang.org/en/4.0/syntax/methods_rdoc.html
- Hash patterns, `**nil`, `case/in` with no `else`: https://docs.ruby-lang.org/en/4.0/syntax/pattern_matching_rdoc.html
- `Struct` with `keyword_init: false`: https://docs.ruby-lang.org/en/4.0/Struct.html and https://www.ruby-lang.org/en/news/2022/12/25/ruby-3-2-0-released/
- Each `Enforced by` line, on or off by default: https://raw.githubusercontent.com/rubocop/rubocop/v1.93.0/config/default.yml

## reference/practices.md

### Claims

- `Data` and `Struct`: https://docs.ruby-lang.org/en/4.0/Data.html
- `==`, `eql?`, and `hash`: https://docs.ruby-lang.org/en/4.0/Object.html and https://docs.rubocop.org/rubocop/latest/cops_security.html
- `deconstruct_keys`, `=>` and `in`, symbol keys: https://docs.ruby-lang.org/en/4.0/syntax/pattern_matching_rdoc.html
- `# frozen_string_literal: true`: https://docs.ruby-lang.org/en/4.0/syntax/comments_rdoc.html and https://docs.ruby-lang.org/en/4.0/String.html
- `source` blocks for internal gems: https://guides.rubygems.org/security/

## reference/tooling.md

### Claims

- RuboCop 1.93.0, pending cops: https://rubygems.org/gems/rubocop and https://docs.rubocop.org/rubocop/latest/versioning.html; defaults from https://raw.githubusercontent.com/rubocop/rubocop/v1.93.0/config/default.yml
- Standard 1.57.0, its fixed config: https://rubygems.org/gems/standard, https://github.com/standardrb/standard, and https://raw.githubusercontent.com/standardrb/standard/main/config/base.yml
- bundler-audit 0.9.3: https://rubygems.org/gems/bundler-audit and https://github.com/rubysec/bundler-audit
