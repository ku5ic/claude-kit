# 4. Robust

- 4.1.2 Name, Role, Value (A): custom widgets expose the correct role, state, and properties via ARIA where native semantics fall short.
- 4.1.3 Status Messages (AA): live regions announce async status without a focus change.

## APG patterns

- Menu and menubar: for application menus that mimic desktop UI. Site navigation normally uses the disclosure pattern with `<nav>` and links, since it doesn't need the menu keyboard model.
- A custom widget with no APG pattern: audit it against 4.1.2, where the user agent must report a role, an accessible name, and the current state. Test with VoiceOver (macOS), NVDA (Windows), or the browser's accessibility tree inspector.
