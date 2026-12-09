# ADR 0116: Node apps build inside their own folder

- Status: accepted
- Date: 2026-12-09
- Supersedes: [ADR 0113](0113-an-app-that-builds-in-its-own-folder-is-a-warning-with-the-standard-layout-as-fix.md)
- Amends: [ADR 0102](0102-node-libraries-build-inside-their-own-folder.md) (decision 1),
  [ADR 0081](0081-web-environments.md) (the default output of a web app's environment builds)

## Context

ADR 0102 moved Node libraries into their own `dist` and kept apps in the workspace's
`dist/<project dir>`, because CI packs an app from there. For a Node app that runs from its build
(a service, a function app) the central folder caused one defect after another in a real workspace:

- Node looks for a package in the `node_modules` of the importing file's folders, upward. From
  `dist/apps/api` that walk never reaches `apps/api/node_modules`, where npm installs a package it
  cannot hoist, so the Functions worker failed with "Cannot find package".
- The function host ran from the build folder, so code that reads a project file by a relative path
  (`recipes/local`) found nothing.
- The build folder had no `package.json`, so Node warned that it re-parsed ES modules, and a function
  app needed `smith func assemble` to copy `package.json`, `host.json` and `local.settings.json`
  there, and a link to the project's `node_modules`.

Each fix added machinery to make the build folder look like the project folder.

## Decision

1. Every Node project builds inside its own folder, `dist` by default: libraries, packages and apps.
   A VS Code extension keeps `dist/<project dir>`: it ships a `.vsix` packed from there.
   `discovery.BuildsLikeApp` is true only for it.
2. `tsconfig.build.json` names the build folder as `outDir`. A build script may repeat it with
   `--outDir`; any other `tsc -p tsconfig.build.json` run (a watch script) then writes there too.
3. A function app runs from its project folder: `func start` without `--script-root`,
   `functions-framework` from the project, and `main` is `dist/functions.js` (Azure) or
   `dist/index.js` (Google). `smith func assemble` does nothing when the build folder is the project.
4. Deploy outputs stay in the workspace's `dist`: `smith func package` writes its stage and zip to
   `dist/<project dir>`, and the zip is kept in `dist/drop/<app>`. `smith run prune` writes the
   deploy folder of a Node app to `dist/<project dir>`, with a copy of the app's own `dist`, so the
   Dockerfile is unchanged.
5. A web app's environment builds go to `dist/<env>` in the app by default (`--environment-output
   project`); `workspace` is still offered.
6. Doctor reports a Node app that builds outside its folder the way ADR 0102 reports a library, with
   the same fix. ADR 0113's warning for an app that builds in its own folder is withdrawn.
7. The converters and the Create React App swap leave an app's build in its folder.

## Consequences

- Node, TypeScript, editors, the function host and npm see the build beside its `package.json` and
  `node_modules`, so the link, the copied manifest and the working-folder setting are not needed.
- An app built into `dist/<project dir>` by an older smith is reported by doctor, and
  `smith standardize` gives it the standard `tsconfig.build.json`.
- `smith clean` and the cache find the build through the task's declared outputs, as for a library.
