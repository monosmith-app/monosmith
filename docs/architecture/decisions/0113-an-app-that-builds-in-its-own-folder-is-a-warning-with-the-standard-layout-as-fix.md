# ADR 0113: An app that builds in its own folder is a warning with the standard layout as fix

- Status: superseded by [ADR 0116](0116-node-apps-build-inside-their-own-folder.md)
- Date: 2026-12-07
- Amends: [ADR 0102](0102-node-libraries-build-inside-their-own-folder.md) (decision 1, how doctor reports an app),
  [ADR 0110](0110-a-plugin-gives-the-standard-configuration-of-a-converted-project.md) (decision 3, for the build of an app)

## Context

An app builds into the workspace's `dist/<project dir>` (ADR 0102), and CI packs it from there. A
function app passed doctor while its host ran a different build: its `build` script named
`tsconfig.release.json`, which wrote `../../dist/apps/api/dist`, but `tsconfig.build.json` wrote
`./dist`, and `package.json` `main` and `func start` read `./dist`. Doctor read only the `outDir`
of the tsconfig that the `build` script names, never `main`. An app whose `outDir` doctor could not
find (an extended tsconfig, another bundler) got no finding at all.

The project's tsconfig carried `paths`, so ADR 0110 never offered it the standard files.

## Decision

1. Doctor reads an app's `package.json` `main`. A built file (`.js`, `.cjs`, `.mjs`) inside the
   project folder and outside `dist/` is reported on the check `<app> compiles into dist/<dir>`,
   also when the build's `outDir` is right or cannot be found.
2. An app that builds or runs from its own folder is a **warning**: it works, but it does not
   follow the standard. A build task whose cache restores nothing stays a failure.
3. When smith cannot move the build in place, the fix gives the app the standard layout, the ADR
   0110 way:
   - every `tsconfig.<name>.json` of the app that sets `outDir` is kept as `<file>.pre-smith`
     (`-2` and up when a copy is there);
   - `tsconfig.build.json` takes the standard content, plus the file's `tsc-alias` options;
   - any other one (`tsconfig.release.json`) is removed, and the scripts that named it name
     `tsconfig.build.json`;
   - every `tsc` and `tsc-alias` command on `tsconfig.build.json` that emits passes
     `--outDir ../../dist/<dir>`;
   - `main`, `types` and the scripts that read the old local folder follow the build.
4. `tsconfig.json` keeps its own options (`paths`, `lib`, `types`): they are choices of the project
   (ADR 0110, decision 3), and the build reads them through `tsconfig.build.json`.
5. The fix is never applied by `--yes` alone.

## Consequences

- Local runs and CI use one build in one folder. A function host reads `main` from
  `dist/<dir>`, as an app built by smith does.
- A project that kept options in a replaced file (an `exclude` of its test folders, emit options)
  finds them in the `.pre-smith` copy and merges back what it needs.
- Replacing `paths` with Node subpath imports, which removes `tsc-alias`, rewrites every import of
  the app. It is not a doctor fix.
