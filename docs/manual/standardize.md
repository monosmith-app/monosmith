# smith standardize

`smith standardize` brings the configuration of projects to smith's standard: exactly what
[`smith add`](add.md) writes for a project of the same kind and stack. It is opinionated. Nobody
has to run it, but when you do, each project gets the standard in every sense
([ADR 0115](../architecture/decisions/0115-smith-standardize-applies-the-stacks-scaffold-as-an-opinionated-standard.md)).

## When to use it

- A converted or adopted workspace keeps each project's old configuration, and you want every
  project of a stack to have the same files with the same content.
- A project has config files its stack does not use (a third tsconfig, an old `.eslintrc.json`, a
  `jest.config.js` where the stack writes `jest.config.cts`), and you want them gone.

## What the standard is

The plugins of the project's stack give the standard: the scaffold plugin (typescript, functions
or vite) renders its templates for the project, and each toolchain plugin (eslint, jest, vitest)
gives what it sets up. Only configuration counts: the config files directly in the project's
folder, the scripts and tool fields of its `package.json`, and the workspace's root
`tsconfig.base.json`. Sources are not part of it.

| In your project | What smith does |
|---|---|
| a config file the standard has | replaces it with the standard's file |
| `compilerOptions.paths` in a tsconfig (import aliases) | records them in `smith.toml` and keeps them in the file |
| any other key of a standard file | takes the standard's value; a key the standard does not have goes |
| a `package.json` script the standard names | takes the standard's command |
| a `package.json` script the standard does not name | is removed; the `package.json` is kept as `package.json.pre-smith` |
| the root `tsconfig.base.json` | becomes the base of a new workspace, which extends `@monosmith/tsconfig/node.json` and sets nothing; yours is kept as `tsconfig.base.json.pre-smith` |
| `customConditions` and `erasableSyntaxOnly` in the root base | are set only where the code needs them: a library with the source condition, and code with enums, namespaces or parameter properties |
| a config file the standard does not have (`tsconfig*.json`, `eslint.config.*`, `.eslintrc*`, `jest.config.*`, `vitest.config.*`, `vite.config.*`, `babel.config.*`, `.babelrc*`) | is removed |
| a config file the standard has and you do not | is created |
| a file or key the project owns (`owns` in `smith.toml`) | stays as it is |
| an option `smith.toml` records other than the import paths | is removed from `smith.toml` |
| a tool a standard script runs and the workspace root lacks (`tsc-alias`, `npm-run-all2`, `azurite`) | is added to the root's `devDependencies`; run `npm install` after |

The recorded paths sit in a table for each project and file:

```toml
[projects.web.config."tsconfig.json".compilerOptions]
paths = { "@/*" = ["./src/*"] }
```

A project that keeps import paths gets `tsc-alias` after each `tsc` build, so the built code
resolves them at runtime.

## Keeping what the project owns

Some configuration is the project's own, not its stack's: a `vite.config.ts` with the app's build
steps, or a Jest configuration with the project's mocks. Name it in `owns`, as a project-relative
file or as a top-level key of a JSON file after a `#`:

```toml
[projects.app]
owns = ["vite.config.ts", "package.json#jest"]
```

smith neither replaces nor removes what a project owns, and the plan lists it in a note.

A project with no stack, or whose stack's plugins give no standard yet, keeps its configuration.
The plan says which projects these are, in one line per reason.

## What smith asks before it writes

smith shows the plan: `smith.toml` with the paths it records, each file that becomes the standard
with a diff and the keys it drops, then each config file it removes. A kept script that names a
removed file gives a warning. smith asks once. `--yes` answers yes; without a terminal the change
is made only with `--yes`. `--dry-run` shows the plan and writes nothing.

Then smith writes `smith.toml` and each file, and keeps each file it replaces or removes as
`<file>.pre-smith` (`.pre-smith-2` and up when a copy is already there). Last, it runs the changed
projects' `typecheck`, `build` and `test` without the cache. If one fails, an option the project
needs is not in its stack's standard: compare with the `.pre-smith` copies, or run
[`smith undo`](undo.md) to put the files back.

The change is one operation. With `[workspace] commit_operations` or `--commit` it is one
commit, and `smith undo` reverts it.

## Other commands

[`smith doctor`](doctor.md) does not check the standard, and [`smith convert`](convert.md) and
[`smith adopt`](adopt.md) keep the projects' configuration. Only `smith standardize` applies it.

## Synopsis

```sh
smith standardize [project...] [--dry-run] [--yes] [--commit]
```

## Arguments and flags

<!-- smith:begin standardize -->
Replace projects' configuration with smith's standard for their stack

Usage: `smith standardize [project...] [flags]`

| Argument | Required | Meaning |
|---|---|---|
| `project...` | no | the projects to standardize; with none, every project and the workspace root |

| Flag | Type | Default | Effect |
|---|---|---|---|
| `--commit` | boolean | off | commit the change as one operation so smith undo can revert it (nothing is committed without it) |
| `--commit-anyway` | boolean | off | with --commit, commit even when the check of the new project fails (the files exist, a tool is missing) |
| `--dry-run` | boolean | off | show the plan with a diff of every file; write nothing |
| `-y, --yes` | boolean | off | do not ask for confirmation; without a terminal the change is made only with --yes |

<!-- smith:end standardize -->

- `[project...]` are project names, as [`smith projects`](projects.md) lists them. With none,
  every project and the workspace's own files are standardized.

## In the TUI

In the Projects view, select a project and open **More**, then **Standardise configuration…**.
The palette in the Projects view has **Standardise configuration (Standardize)…** for every
project. Both open the form, which shows the plan before anything is written.

## See also

[ADR 0115](../architecture/decisions/0115-smith-standardize-applies-the-stacks-scaffold-as-an-opinionated-standard.md),
[ADR 0110](../architecture/decisions/0110-a-plugin-gives-the-standard-configuration-of-a-converted-project.md),
[`smith doctor`](doctor.md), [`smith divergences`](divergences.md), [`smith eject`](eject.md).
