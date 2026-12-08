# smith standardize

`smith standardize` brings the configuration files of projects to smith's standard: the files
[`smith add`](add.md) writes for a project of the same kind and stack. A project's own choices
stay, recorded in `smith.toml`, so they are configuration and not a divergence. Everything else
in the file that differs from the standard goes, since the workspace's base gives it.

## When to use it

- A converted or adopted workspace keeps each project's old tsconfig, and you want every project
  to follow the same shape.
- [`smith doctor`](doctor.md) warns that a project "differs from smith's standard", and you want
  to see and apply the change.
- A project's tsconfig sets `lib`, `types` or `jsx`, and you want those choices written down where
  a review sees them.

## What happens to each key

A plugin gives the standard of each file and sorts its keys. For a project's `tsconfig.json` and
`tsconfig.build.json`:

| The file sets | What smith does | Examples |
|---|---|---|
| a choice of the project | records it in `smith.toml` and keeps it in the file | `lib`, `types`, `typeRoots`, `jsx`, `jsxImportSource`, `paths`, `baseUrl`, `allowJs`, `checkJs`, `resolveJsonModule`, the decorator options, `plugins`, how the code runs (`module`, `moduleResolution`, `allowImportingTsExtensions`, `rewriteRelativeImportExtensions`, `verbatimModuleSyntax`, `erasableSyntaxOnly`, `esModuleInterop`, `allowSyntheticDefaultImports`), `include`, `exclude`, `files`, `references` |
| a key the build owns | keeps it as it is, records nothing | `outDir`, `declaration`, `declarationMap`, `sourceMap`, `inlineSourceMap`, `inlineSources`, `tsBuildInfoFile`, `incremental`, `composite`, `noEmit`, `emitDeclarationOnly`, `removeComments`, `rootDir` |
| anything else | drops it: the workspace's `tsconfig.base.json` gives it | `target`, `strict`, `noUnusedLocals`, an `extends` that is not the workspace's base |

The recorded options sit in a table for each project and file, by the file's path inside the
project:

```toml
[projects.loader.config."tsconfig.json".compilerOptions]
lib = ["es2025", "DOM", "DOM.Iterable"]
types = ["jest", "node"]
jsx = "react-jsx"
```

The standard file is the stack's file with this table merged on top. You can write the table by
hand too: an object merges member by member, and an array or a value replaces the standard's.

A project whose framework owns its tsconfig (one that depends on Vite, Next, Angular, Electron or
another bundler) keeps its file for now. An Nx layout (`tsconfig.lib.json`) keeps its files.

## What smith asks before it writes

smith shows the plan: `smith.toml` with the options it records, then each file with a diff, the
keys it drops, and where your file is kept. It asks once. `--yes` answers yes; without a terminal
the change is made only with `--yes`. `--dry-run` shows the plan and writes nothing.

Then smith writes `smith.toml` and each file, keeping the file it replaces as
`<file>.pre-smith` (`.pre-smith-2` and up when a copy is already there). Last, it runs the
changed projects' `typecheck` and `build` without the cache. If one fails, a dropped option was
probably needed: record it in `smith.toml` and run `smith standardize` again, or run
[`smith undo`](undo.md) to put the files back.

The change is one operation. With `[workspace] commit_operations` or `--commit` it is one
commit, and `smith undo` reverts it.

## How the other commands use the same rules

- [`smith doctor`](doctor.md) warns for each project whose files differ, and says what the
  standard records and drops. When a file records or drops keys, the fix runs
  `smith standardize <project> --yes`.
- [`smith convert`](convert.md) and [`smith adopt`](adopt.md) apply the standard only to files that
  drop nothing, and record their choices. They leave the other files to `smith standardize`.

## Synopsis

```sh
smith standardize [project...] [--dry-run] [--yes] [--commit]
```

## Arguments and flags

<!-- smith:begin standardize -->
Bring projects' configuration files to smith's standard, keeping their own options in smith.toml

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

[ADR 0114](../architecture/decisions/0114-smith-standardize-makes-every-project-config-the-stack-standard-plus-recorded-options.md),
[ADR 0110](../architecture/decisions/0110-a-plugin-gives-the-standard-configuration-of-a-converted-project.md),
[`smith doctor`](doctor.md), [`smith divergences`](divergences.md), [`smith eject`](eject.md).
