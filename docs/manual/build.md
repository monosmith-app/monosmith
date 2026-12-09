# smith build

`smith build` runs the `build` task: it compiles or bundles each selected project, after building
the projects it imports. A Node project (an app,
a library or a package) builds into its own `dist` (ADR 0102, ADR 0116); a project of another
language, and a VS Code extension, into the workspace's `dist/<project dir>`. It is
[`smith run build`](run.md) with the task fixed.

## When to use it

- Before you run an app, package it, or check that everything still compiles.
- To produce build outputs another task depends on (`^build` in
  [`smith explain`](explain.md) means "the build of the projects this one imports first").

For tests, lint and type checks use their own shortcuts; for something else, `smith run`.

## Synopsis

```sh
smith build [project]... [-p <projects>] [--affected [--base <branch>]] [--parallel <n>] [--bail] [--no-cache] [--release] [--json | --json-events]
```

## Arguments and flags

<!-- smith:begin build -->
Run the build task (same as `smith run build`)

Usage: `smith build [project]... [flags]`

| Argument | Required | Meaning |
|---|---|---|
| `project...` | no | projects to run (the same as `-p`) |

| Flag | Type | Default | Effect |
|---|---|---|---|
| `--affected` | boolean | off | only projects affected by changes since --base |
| `--bail` | boolean | off | stop starting tasks after the first failure |
| `--base <base>` | string | the pull request target, else the release branch | base branch for --affected (default: the PR target, else the release branch) |
| `--fix` | boolean | off | fix what each linter can fix, without the cache, then report what is left (lint only); a language whose linter has no fix runs its plain lint |
| `--json` | boolean | off | print the summary as JSON |
| `--json-events` | boolean | off | print the run as JSON lines, one event each (see docs/reference/serve.md), and nothing else |
| `--no-cache` | boolean | off | run every task even if a cached result exists |
| `--parallel <parallel>` | integer | the number of CPUs | tasks to run at once (default: CPU count) |
| `-p, --project <project>` | string, repeatable |  | projects to run: names, globs, kind:app, lang:go, tag:x, !exclude (also -w, --workspace, --projects) |
| `--release` | boolean | off | build the optimised profile (cargo --release, dotnet -c Release, Android release); other tools ignore it |
| `--verbose` | boolean | off | show the log of every project, not only the ones that fail |

<!-- smith:end build -->

Positional `project` names and `-p` are two ways to select projects; the selector syntax
(`web`, `apps/*`, `kind:app`, `lang:go`, `tag:x`, `!api`) and every interaction between the
flags are described on [`smith run`](run.md#arguments-and-flags).

## Output

A project that builds shows one line with its time. The log of a project that fails is shown in full,
and so is every log with `--verbose`. A result taken from the cache shows no log.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | Every build succeeded or came from the cache. |
| 1 | A build failed or was skipped because a dependency failed, or the selection matched nothing. |

## Files and environment

Writes each project's declared outputs, normally `dist/<project dir>`, or `dist` inside a Node
project (`smith doctor` checks that every build writes there), and the task cache. Environment variables are those
of [`smith run`](run.md#files-and-environment).

## Examples

One project; `web` has no changes since its last build, so a second run is a cache hit:

```sh
smith build -p web
```

```text
web:build ▶ npm run build
web:build ✓ 935ms
✓ 1/1 tasks succeeded (0 from cache) in 959ms
```

```sh
smith build web
```

```text
web:build ✓ from cache
...
```

Every publishable package:

```sh
smith build -p kind:package
```

The optimised build. A Rust app runs `cargo build --release` and ships
`dist/cargo/release/<bin>` to `dist/<project dir>`; a .NET app builds `-c Release`; an
Android module runs `assembleRelease`. A tool without profiles (Go, Python, Vite...) builds
as usual. `smith release` and the CI phases always build this way
([the release profile](../reference/tasks-and-cache.md#the-release-profile)):

```sh
smith build cli --release
```

## Common errors

| Message | Cause and remedy |
|---|---|
| `no project matches "nope" (projects: ...)` | `smith projects` lists the names. |
| `ui:build → the command tsc was not found: install it, ...` | Dependencies are not installed. `smith install`. |
| `× web:build exited with code 2` | The compiler failed; read the lines above it. |

## Related

[`smith run`](run.md), [`smith test`](test.md), [`smith ci verify`](ci.md),
[`smith why-miss`](why-miss.md).
