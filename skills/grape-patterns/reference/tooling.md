# Tooling

Brakeman checks Ruby on Rails applications, and its docs name no Grape support. The Ruby tools are in ruby-patterns.

| Tool                | Default rule set                                                                                                      | Rules to turn on | Runs in                             |
| ------------------- | --------------------------------------------------------------------------------------------------------------------- | ---------------- | ----------------------------------- |
| rubocop-grape 0.5.0 | Its Grape cops, `Grape/ParamsPosition` and `Grape/RouteParamType` among them, on by default; none reports a Trap here | None             | `rubocop` with rubocop-grape loaded |
