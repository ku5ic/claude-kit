# Practices

From the Kotlin and `kotlinx.coroutines` docs.

## `@OptIn(ExperimentalXxxApi::class)` or a `-X` flag

`warning`. An Experimental feature may change or disappear at any time, which is why it needs an explicit opt-in. Never suggest one for code that ships without it.
