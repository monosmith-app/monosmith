# ADR 0115: smith standardize applies the stack's scaffold as an opinionated standard

- Status: accepted
- Date: 2026-12-08
- Supersedes: [ADR 0114](0114-smith-standardize-makes-every-project-config-the-stack-standard-plus-recorded-options.md)
- Amends: [ADR 0110](0110-a-plugin-gives-the-standard-configuration-of-a-converted-project.md), points 3 to 6

## Context

ADR 0114 made the standard of a project its stack's scaffold, but it kept many of the project's own
keys: a list of "owned" keys the build controls, and a long list of "recordable" choices (`lib`,
`types`, `jsx`, `module`, `include` and more). It compared only `tsconfig.json` and
`tsconfig.build.json`, skipped projects whose framework owns the tsconfig (Vite), and the node
plugin gave a hand-written tsconfig that did not follow the stack.

The result: on real workspaces, `smith standardize` said "Nothing to standardize" while the
projects' tsconfig files clearly differed from what `smith add` writes. A project with three
tsconfig files kept all three, although its stack has two.

The user who runs `smith standardize` asks for smith's standard. Nobody has to run it, but when a
team does, the result must be the standard in every sense.

## Decision

1. **The standard of a project is exactly what `smith add` writes for it.** The scaffold plugin of
   the project's stack (typescript, functions or vite) renders its templates for the project, with
   the stack's choices. Each toolchain plugin of the stack (eslint, jest, vitest) gives what it sets
   up. The project's current shape is not used: the standard is the stack's, not one fitted to the
   files the project has now. Only configuration is compared: the config files directly in the
   project's folder and the project's `package.json` scripts and tool fields. Sources, starters and
   the workspace's root files are not part of it.
2. **Two things are the project's own, and stay:**
   - `compilerOptions.paths` in a tsconfig (the import aliases). smith records them in `smith.toml`
     and merges them into the standard.
   - The `package.json` scripts the standard does not name. A script the standard names takes the
     standard's command.
   Every other key in a standard file takes the standard's value, and every key the standard does
   not have goes. The plan lists the keys each file drops.
3. **A config file the standard does not have is removed.** Each plugin names the patterns of its
   language's config files (`tsconfig*.json`, `eslint.config.*`, `.eslintrc*`, `jest.config.*`,
   `vitest.config.*`, `vite.config.*`, `babel.config.*`, `.babelrc*`). A file in the project's folder
   that matches and that the standard has not is removed. smith keeps a copy of each removed or
   replaced file as `<file>.pre-smith`. A kept script that names a removed file gives a warning.
4. **A project with no standard is left alone.** A project is standardized only when a plugin gives
   it a whole standard file. A project with no stack, or whose stack's plugins give no standard yet,
   keeps its configuration, and the plan says so in one line per reason.
5. **Only `smith standardize` applies the standard.** `smith doctor` does not check it, not even as
   a warning: the standard is opt-in. `smith convert` and `smith adopt` keep the projects'
   configuration. Their `--project-config` flag is deprecated and has no effect.
6. **The change is verified.** After it writes the files, smith runs `typecheck`, `build` and `test`
   of the changed projects without the cache. A failure says how to restore the copies or undo.

The protocol changes to match: `StandardParams` gets `choices` (each project's stack choices),
`StandardResult` gets `scripts` (the standard scripts of a project's manifest) and `configs` (the
config file patterns of a project's language), and `StandardFileContent.owned` goes.

## Consequences

- A standardized workspace has the same configuration files, with the same content, as a new
  workspace made with `smith add`. A difference between two projects of one stack is only their
  import paths and their extra scripts.
- An option a project really needs (a `lib` with the DOM on a non-web stack, a jest `types` entry)
  is dropped. The verify step finds it. The fix is a stack that gives it, not a recorded option.
- A Vite app's `vite.config.ts` is replaced too. Custom plugins or proxies in it are lost; the
  `.pre-smith` copy keeps them.
- Other languages give their standards through the same method when their plugins implement it.
