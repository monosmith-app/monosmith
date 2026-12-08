# ADR 0114: smith standardize makes every project config the stack standard plus recorded options

- Status: superseded by [ADR 0115](0115-smith-standardize-applies-the-stacks-scaffold-as-an-opinionated-standard.md)
- Date: 2026-12-08
- Amends: [ADR 0110](0110-a-plugin-gives-the-standard-configuration-of-a-converted-project.md), point 3 and point 6

## Context

ADR 0110 lets a plugin give the standard configuration of a project. A plugin offers a file only
where the standard cannot change how the project builds. In practice, most real projects have a
tsconfig with one option of their own (`jsx`, `lib` with the DOM, `types` with jest), so the plugin
offers nothing, `smith doctor` says nothing, and `smith divergences` does not list the file. A team
cannot bring a workspace to smith's defaults, and it cannot see how far it is from them.

The Node standard is also written twice. `smith add` renders the stack's templates (the typescript,
vite, eslint, jest and vitest plugins, and each choice's slots, such as `react` adding
`"jsx": "react-jsx"`). `plugin-node/standardfiles` keeps a second, hand-written tsconfig. The two
drift.

Teams want one action that brings every project's configuration to smith's defaults, in every
language, and keeps the choices the project really needs.

## Decision

1. **The standard of a project is its stack's scaffold.** For each project, a plugin renders the
   configuration files that `smith add` writes for a new project with the same name, folder, kind
   and stack. Source and sample files (`src/**`, a README) are never part of the standard. A project
   with no stack takes the language's `[default_stacks]` entry. Each plugin answers
   `project/standard` for the files it scaffolds; the host sends each plugin the projects whose stack
   uses it, not only the projects it owns. The hand-written Node tsconfig goes.
2. **Project options are configuration, not divergence.** `smith.toml` gets a table per project and
   file whose keys the standard merges on top of the scaffold:

   ```toml
   [projects.loader.config."tsconfig.json".compilerOptions]
   lib = ["es2025", "DOM", "DOM.Iterable"]
   types = ["jest", "node"]
   ```

   The table is for JSON and TOML files (tsconfig, package.json keys, pyproject.toml, Cargo.toml).
   A merged object keeps the standard's other members; an array or a scalar replaces the standard's.
3. **The plugin sorts the keys; the host fits the file.** For a JSON standard file (`format: "json"`)
   the plugin names two lists of dotted key paths. `owned` are keys the build command owns
   (`compilerOptions.outDir`, `noEmit`, `sourceMap`): the file keeps them as it has them, and they are
   neither recorded nor lost. `recordable` are the project's choices (`compilerOptions.lib`, `types`,
   `jsx`, `paths`, `include`): a value the file has there that the standard lacks is recorded in
   `smith.toml` and kept. The host merges the recorded options into the standard, then the owned
   keys, then the new choices, and compares by value, not by text. Every other key the file sets
   differently is **lost**: the workspace's base gives it (an old `target`, a strictness flag, a
   wrong `extends`). `smith convert`, `smith adopt`, `smith doctor` and `smith standardize` all fit the
   same way.
4. **A file that is code is owned or standard.** `eslint.config.mjs`, `jest.config.ts` and other
   files that are programs take no merged keys. Each one is the standard, or it is ejected (the
   project owns it, ADR 0064), and `smith divergences` lists it as ejected.
5. **What is lost decides who may apply it.** A difference that loses nothing cannot change how the
   project builds: `smith convert` and `smith adopt` apply it, and record its choices. A difference
   that loses keys is left to `smith standardize`, which shows them. `smith doctor` warns for every
   difference; the fix of a project that records or loses keys runs
   `smith standardize <project> --yes`, so each project reads `smith.toml` again and folded fixes never
   write it from an old copy.
6. **`smith standardize [project...]`** brings the projects (all of them when none is named) to the
   standard:
   - it shows a preview: each file, what is recorded in `smith.toml`, and what the file loses;
   - it asks once (`--yes` skips the question; `--dry-run` stops after the preview);
   - it writes `smith.toml`, then each standard file, keeping the file it replaces as
     `<path>.pre-smith` (`-2` and up); a manifest changes by keys only and gets no copy;
   - it runs `smith verify` on the projects it changed and reports the result;
   - it makes one commit, `chore: standardize project configuration`, which `smith undo` reverts.
7. **The TUI** offers "Standardise…" under More in a project's detail (the selected project) and in
   the palette (every project). Both open the command's form, which shows the preview first.
8. **Manifests change by keys only.** A package.json takes the stack's scripts and its `smith`
   block, and gains the devDependencies the stack needs. Its name, version, dependencies and every
   other key stay. The same holds for pyproject.toml, Cargo.toml, go.mod and a `.csproj`.
9. **Order of work.**
   1. The protocol (`owned`, `recordable`), the `config` table, the fitting, `smith standardize`, the
      TUI action, and the Node tsconfig files of a project with no bundler or framework (a Vite,
      Next, Angular or Electron project keeps its framework's tsconfig for now).
   2. The standard comes from the stack's templates (point 1): the typescript, vite, eslint, jest and
      vitest plugins answer for their own files, and the hand-written Node tsconfig goes. A recorded
      option that a choice of the catalogue gives (`"jsx": "react-jsx"` gives `react`) becomes that
      choice in the project's stack. The package.json keys (point 8), and eslint and jest as standard
      or ejected.
   3. Python, Go, Rust and .NET through the same protocol, then the other plugins.

## Consequences

- One action brings a workspace to smith's defaults, and doctor and divergences show the distance
  from them. A project's real needs (a browser `lib`, jest types) are visible in `smith.toml`, where
  a review sees them, and not hidden in a tsconfig.
- `smith add` and the standard read the same templates, so a new project and a standardized one are
  the same.
- A recorded option is a choice the team keeps. A hand edit of a standard file is drift again, and
  its fix is either "record it" or "go back to the standard".
- Replacing a file can still break a build when an option was dropped as a contradiction or when a
  choice does not fit. The preview, the `.pre-smith` copies, the verify step and `smith undo` make
  that visible and reversible.
