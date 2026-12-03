# Upgrades

| Since           | Change                                                                                                           | Do instead                                                         |
| --------------- | ---------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------ |
| 5.3             | `exit` with no status in a trap uses `$?` from before the trap only at the trap's top level                      | Pass `exit` an explicit status in a trap                           |
| 5.3             | `array_expand_once` replaces `assoc_expand_once`                                                                 | `shopt -s array_expand_once`                                       |
| 5.3             | A `[[ =~ ]]` regex that fails to compile prints an error                                                         | Test the regex on the bash that runs the script                    |
| 5.3             | `IFS= read -r -d ''` misreads input in multibyte locales on bash 5.0 to 5.2                                      | On 5.0 to 5.2, `LC_ALL=C IFS= read -r -d ''`                       |
| ShellCheck 0.11 | SC2002, the useless `cat`, is off by default; SC2236 and SC2237 moved to the optional `avoid-negated-conditions` | `enable=useless-use-of-cat` in `.shellcheckrc`, as tooling.md says |
