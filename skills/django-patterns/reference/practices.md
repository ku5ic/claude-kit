# Practices

From the Django docs, for any file of a Django app; the area files hold those of one kind of file.

## `post_save.connect(...)` between two parts of your own project

`warning`. The signals docs: "Where possible you should opt for directly calling the handling code." Signals look loosely coupled but grow hard to follow and debug.
