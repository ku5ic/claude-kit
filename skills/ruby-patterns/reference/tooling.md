# Tooling

| Tool | Default rule set | Rules to turn on | Runs in |
| --- | --- | --- | --- |
| RuboCop 1.93.0 | The cops its `config/default.yml` enables. Cops added since the last major version are pending and stay off until enabled, one by one or with `NewCops: enable` | `Lint/SharedMutableDefault`, `Lint/UselessRuby2Keywords`, `Security/IoMethods`, `Security/CompoundHash`, `Style/OpenStructUse` | `rubocop` |
| Standard 1.57.0 | RuboCop under a fixed config it doesn't let you change. It turns off `Security/MarshalLoad`, `Lint/SuppressedException`, `Style/MutableConstant`, `Style/FrozenStringLiteralComment`, and `Style/OpenStructUse` | None; Standard can't be configured | `standardrb` |
| bundler-audit 0.9.3 | Checks `Gemfile.lock` against ruby-advisory-db, and flags `http://` and `git://` gem sources | None | `bundle-audit check --update` |
