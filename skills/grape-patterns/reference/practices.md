# Practices

From the Grape README at the 4.1.0 tag, and grape-entity.

## `helpers do params :pagination do`

`info`. Define reusable params inside `helpers`, then `use :pagination`. In 4.1 a name `use` can't find raises when the API class is defined.

## `rescue_from :grape_exceptions`

`info`. It's opt-in. Since 4.0 it outranks a catch-all class handler, and a handler for one Grape exception class still wins over it.

## `present user, with: UserEntity`

`info`. It needs the grape-entity gem. Since 4.0, `present` no longer picks up a top-level `::Entity` constant on its own.
