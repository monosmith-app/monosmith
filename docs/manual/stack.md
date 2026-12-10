# smith stack

`smith stack` gives an existing project its stack. A stack is the set of plugins a project is built
with. Each project records one stack by name, and the stacks themselves are tables in `smith.toml`.
See [Stacks](../reference/stacks.md).

`smith add --with` gives a new project the stack its choices make. `smith stack set` does the same
for a project that exists already, for example a project that [`smith convert`](convert.md) gave
the default stack of its language.

## When to use it

- A project has the wrong stack, for example an Azure Functions app that records `node-jest`.
- You want to say what a project is made of (`azure-functions`, `node24`, `eslint`, `jest`) and not
  write the `[stacks.<name>]` table by hand.

## Subcommands

<!-- smith:begin stack -->
Give a project the stack its choices make

Usage: `smith stack <command>`

| Subcommand | Meaning |
|---|---|
| `smith stack set` | Give an existing project the stack its choices make |

No flags.

<!-- smith:end stack -->
