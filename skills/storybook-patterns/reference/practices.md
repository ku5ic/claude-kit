# Practices

## `export default { id: 'button', ... }` before a rename

`info`. Kit choice. Renaming an export, a title, or the directory an inferred title comes from changes the id, so search for the old id before the rename. A manual `id` in the meta keeps permalinks working through it.
