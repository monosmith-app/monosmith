# smith stack set

`smith stack set` gives an existing project the stack that a selection of choices makes. The
choices are the ones [`smith choices`](choices.md) lists, one per axis. smith checks them with the
same choice solver that `smith add --with` uses.

## What it does

1. Solves the choices for the project's language: one choice per axis, and what each choice
   requires or conflicts with. An invalid selection gives one message with the fix.
2. Reuses a stack with the same choices. When there is none, it declares a new stack in
   `smith.toml` as `[stacks.<choices>]`, with the choices.
3. Records the stack under `[projects.<project>] stack`.

The project's own files do not change. Run [`smith standardize`](standardize.md) after it to give
the project the scripts and config files of its stack. For an Azure Functions app, that includes the
`package` script that packs the app with its `host.json`.

`--dry-run` shows the stack and what would change. Without `--yes` the command asks before it
writes. `--commit` commits the change as one operation that [`smith undo`](undo.md) reverts.

In the terminal interface, the stack row of a project's Settings lists the choices of the project's
language with what each gives. `Space` or a click ticks a choice and `Enter` saves the stack the
ticked choices make. smith reuses a stack with the same choices, or declares a new one in
`smith.toml`. A list longer than its panel scrolls.

## Synopsis

```sh
smith stack set <project> --with <choice,choice,...> [--dry-run] [--yes] [--commit]
```

## Arguments and flags

<!-- smith:begin stack set -->
Give an existing project the stack its choices make

Usage: `smith stack set <project> [flags]`

| Argument | Required | Meaning |
|---|---|---|
| `project` | yes | the project that gets the stack |

| Flag | Type | Default | Effect |
|---|---|---|---|
| `--commit` | boolean | off | commit the change as one operation so smith undo can revert it (nothing is committed without it) |
| `--dry-run` | boolean | off | show the stack and what would change, and change nothing |
| `--with <with>` | string, repeatable |  | the choices, comma-separated (smith choices lists them) |
| `-y, --yes` | boolean | off | do not ask for confirmation; without a terminal the change is made only with --yes |

<!-- smith:end stack set -->

## Examples

```sh
smith stack set api --with azure-functions,http-trigger,node24,eslint,jest
smith standardize api --dry-run   # the scripts and config files the stack gives api
smith stack set web --with react,vitest --dry-run
```

## What it refuses

- A project that does not exist: the message lists the projects.
- A choice that does not exist, or that is for another language.
- Two choices on one axis, or a choice whose requirement is not in the selection: the message is
  the solver's.
- A run without `--yes` that is not answered with `y`: nothing changes.
