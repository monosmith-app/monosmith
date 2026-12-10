// Package stackselect turns a selection of choices into the stack a project
// records: it solves the choices against what the loaded plugins offer,
// reuses a stack with the same choices or names a new one after them, and
// declares the new one in smith.toml as [stacks.<name>] with its choices.
// smith add --with uses it for a new project.
package stackselect
