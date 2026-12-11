# Tasks, cache and affected

> Terms such as project, kind, task and stack are defined in the [glossary](glossary.md). How it works inside: [execution and cache](../architecture/execution-and-cache.md). Why a task missed the cache: `smith why-miss`, and the [troubleshooting guide](../guides/troubleshooting.md).

## Tasks

A task is a command a plugin infers for a project: `build`, `test`, `lint`,
`typecheck`, `start` and any npm script. Each has:

| Field | Meaning |
|---|---|
| `command` | argv, run without a shell, from the project root; `{workspaceRoot}`, `{projectRoot}` and `{smith}` (the running smith binary) are expanded |
| `dependsOn` | `build` — this project's build first; `^build` — the build of every project this one imports first (reaching through projects without a build); `web:build` — a specific task |
| `inputs` | globs relative to the project, `{workspaceRoot}/...` for root files, `!` to exclude; default: every file of the project |
| `outputs` | directories restored on a cache hit (`dist`) |
| `ship` | files a tool writes into its own work folder that smith links into the shipped folder `dist/<project dir>` after the task ([below](#the-shipped-folder-and-the-work-folder)); set by a plugin |
| `release` | the `command` and `ship` of the optimised profile, which `--release` runs ([below](#the-release-profile)); set by a plugin |
| `fix` | a lint task's fix, which `smith lint --fix` runs in place of the lint, never from or into the cache; set by a plugin ([Fixing lint problems](../manual/lint.md#fixing-problems)) |
| `cache` | whether results are cached |

```sh
smith run <task>... [-p <projects>] [--affected] [--parallel N] [--bail] [--no-cache] [--release] [--fix] [--json]
smith build | test | lint | typecheck [project...]
```

Project selection (`-p`, comma-separated or repeated): a name, a glob over names
or directories (`apps/*`), `kind:package`, `lang:go`, `tag:x`, and `!` to
exclude.

Every task runs with the workspace's Python environment (`.venv`) first on
`PATH`, the way npm puts `node_modules/.bin` first, so `python` and the tools
installed in the venv are the workspace's on every OS.

Tasks run in parallel (one per CPU by default) in dependency order. A failed task
skips the tasks that depend on it; independent tasks keep going unless `--bail`.
Ctrl+C stops every process tree smith started — on Windows through a Job Object,
elsewhere through a process group.

### Changing tasks for a set of projects

Each project's tasks come from its plugin; smith.toml changes them in three
layers, the later winning field by field: `[tasks.<task>]` (every project),
`[[groups]]` (the projects a group selects, such as `lang:node` and
`kind:lib`) and `[projects.<name>.tasks.<task>]` (one project). A workspace
whose libraries share the same overrides states them once in a group, and the
one library that differs overrides only its own task. `smith explain
<project>:<task>` shows which layer each value came from. See
[Groups](configuration.md#groups). The cache key follows the
resolved task, whichever layer a value came from.

### Default tool configuration

smith owns the lint, type check and tests of a repository, so the repository holds only overrides. A Go
module lints with `golangci-lint run --config .smith/defaults/golangci.yml` and a
Python project with `ruff check --config .smith/defaults/ruff.toml`,
`mypy --config-file .smith/defaults/mypy.ini` and
`pytest -c .smith/defaults/pytest.ini`, unless the repository configures the tool
itself (`.golangci.{yml,yaml,toml,json}`; `ruff.toml`, `.ruff.toml` or `[tool.ruff]`
in a `pyproject.toml`; `mypy.ini` or `[tool.mypy]`; `pytest.ini` or
`[tool.pytest.ini_options]`, and the other files each tool reads), in the project or
above it, up to the workspace root. That configuration then replaces smith's default
whole and smith passes no `--config`. The default is written from the smith binary
into `.smith/defaults/` (ignored by version control) whenever it differs. The default
file is an input of the task, so its content is part of the cache key (the file is
ignored, so the key reads it from disk by name), as is the smith version: editing a
default, or a release that changes one, reruns the task. Node
works the same way through `@monosmith/eslint-config`. See
[Go](../plugins/using/catalogue/go.md#lint-configuration) and
[Python](../plugins/using/catalogue/python.md#tool-configuration).

Rust formats with `cargo fmt --check -- --config-path .smith/defaults/rustfmt.toml`
and PHP lints with `phpstan analyse -c .smith/defaults/phpstan.neon`, the same way
(see [Rust](../plugins/using/catalogue/rust.md#format-configuration) and
[PHP](../plugins/using/catalogue/php.md#phpstan-configuration)). The other languages
have no smith default: their tool takes no configuration path, or the plugin's
scaffold already writes the configuration (JVM's Checkstyle in the pom, Dart's
`analysis_options.yaml`, Ruby's `.rubocop.yml`), or the tool is not configurable
from smith (`dotnet format` reads `.editorconfig` by walking up from each file).

To own a default, [`smith eject <tool>`](../manual/eject.md) copies it into the
workspace root as the file the tool reads; `smith eject` alone lists what applies.

### deps-check

A Node package (`kind = package`) gets a `deps-check` task, and its `lint` (or,
without one, its `build` or `test`) runs after it, so CI's verify phase checks
it. It fails when a file imports a package that the package.json does not
declare where installing the package from npm installs it, which the
workspace hides because npm hoists every dependency to the root:

- a file that ships may import what `dependencies`, `peerDependencies`
  (optional peers in `peerDependenciesMeta` too) and `optionalDependencies`
  declare
- a test, e2e suite, test double, tool or config file (`*.test.*`,
  `*.spec.*`, `*.config.*`, and anything under `e2e/`, `tools/`, `test/`,
  `tests/`, `__tests__/` or `testing/`) may also import `devDependencies`,
  what the workspace root declares and what another workspace package
  declares (a test never ships, and the workspace installs it)
- Node's built-ins, the package's own name, `#` subpath imports and, in a VS
  Code extension, `vscode` are always fine

Versions are not compared, and a declaration nothing imports is not reported.
`smith doctor` reports the same, per package. A project that defines its own
`deps-check` script keeps it.

Python and Go packages (`kind = package`) get the same task, `deps-check`, run
before their `lint` (or, without one, another verify task), with the same
output lines and the same exit policy: a non-zero exit when anything is
undeclared, nothing printed when all is declared, and one `smith doctor` finding
per package. It runs `smith py-deps-check` and `smith go-deps-check`:

- a Python package must declare, in its `pyproject.toml` (or `requirements.txt`),
  a distribution that provides each module its files import; the standard
  library, the project's own modules and imports guarded by `try` or `if
  TYPE_CHECKING:` are fine, tests may also use development dependencies, and
  when a declared distribution's import name cannot be known (it is not in
  smith's table of well-known names and is not installed in `.venv`) smith
  reports nothing for the package rather than guess
  ([python](../plugins/using/catalogue/python.md#tasks))
- a Go module must require, in its `go.mod`, the module of every package its
  files import; the standard library, the module's own packages, the modules
  of `go.work` and the modules a `replace` directive names are fine, and a
  `// indirect` requirement counts
  ([go](../plugins/using/catalogue/go.md#tasks))

## Builds go to dist/

Every build writes to one directory at the workspace root, `dist/`, in a path
that mirrors the project's: `apps/api` (Go) builds into `dist/apps/api/`. Nothing is
written into a source tree, and deleting `dist/` cleans everything. A Node project is the
exception: it builds into `dist/` inside its own folder, beside its `package.json` and
`node_modules` (ADR 0102, ADR 0116).
`dist/drop/` holds what `smith ci pack` keeps, and `dist/release/` holds release
assets. A tool that builds the whole workspace into one directory gets its own
folder there: Cargo builds into `dist/cargo` (`target-dir` in
`.cargo/config.toml`, written with the first crate).

| Language | Builds to |
|---|---|
| Go | `dist/<project dir>/`: the app's binary (`go build -o`) |
| Python | `dist/<project dir>/`: a package's wheel and sdist (`python -m build --outdir`) |
| Node (TypeScript) | `dist/` inside the project: an app's, a library's or a package's compiled JavaScript (`tsc`, `outDir`); a Vite, Angular or Astro app's site. A VS Code extension builds into `dist/<project dir>/`. `smith func package` and `smith run prune` still write their deploy folders to `dist/<project dir>/` |
| Dart, Flutter | `dist/<project dir>/`: a Flutter web app, or a Dart app's `dart build cli` output |
| C, C++ | `dist/<project dir>/`: the CMake build (Ninja) |
| Bicep | `dist/<project dir>/template` and `parameters` |
| Lua | `dist/<project dir>/`: the rock installed by `luarocks make --tree` |
| Swift | `dist/<project dir>/`: the SwiftPM build (`swift build --scratch-path`) |
| AppleScript | `dist/<project dir>/<name>.scpt` (`osacompile`, macOS only) |
| Rust | `dist/<project dir>/`: an app's programs, linked from `dist/cargo/debug/` (`release/` with `--release`; the work folder of the whole workspace) |
| .NET | `dist/<project dir>/`: an app's build, linked from `dist/dotnet/bin/<project>/debug/` (`release/` with `--release`); a function app's published folder, linked from `dist/dotnet/publish/<project>/release/`; `dist/dotnet` (`bin/` and `obj/`) is the work folder of the whole workspace |
| JVM | `dist/<project dir>/`: the jar, linked from `dist/maven/<artifactId>/`, or the jar or debug APK, linked from `dist/gradle/<artifactId>/` |

### The shipped folder and the work folder

`dist/<project dir>` is the **shipped folder**: what a project ships or runs
(ADR 0092). Some tools keep their output in a **work folder** of their own,
with their incremental state: `dist/cargo`, `dist/dotnet`,
`dist/gradle/<artifactId>`, `dist/maven/<artifactId>`. For these, the build
task names the shipped files in its `ship` field (globs relative to the
project; a plugin sets it, `smith.toml` does not). After the tool succeeds,
smith hard-links each file into the shipped folder:

```
cli:build ▶ cargo build -p cli
cli:build │ shipped 1 file to dist/apps/cli
cli:build ✓ 4.1s
```

- smith makes the links again after every build. A tool writes a new file, and a
  link to the old one would keep the old content.
- When a link fails (another volume, a file system without hard links), smith
  copies the file and says so. It never makes a symbolic link.
- When Windows does not let smith replace a running program, the build still
  passes: the shipped folder keeps the old file, and smith names the program to
  close (`→ close cli.exe and build again`). The new build is in the work folder.
- When no file matches, smith warns: the tool wrote somewhere else
  (`→ run smith doctor to check where the tool builds`).

The task's `outputs` name the shipped folder only, never a work folder. A cache
restore empties each output folder first, so a shared work folder as an output
would lose the build state of every other project. The Cargo and .NET builds
are not cached: `dotnet test --no-build` and `dotnet run --no-build` read the
work folder. A cache hit restores copies of the shipped files, not links.

### The release profile

`smith build --release` (and `smith run <task> --release`) builds the
optimised profile. A task with a `release` field runs that command and ships
that profile's files:

| Tool | Default | With `--release` |
|---|---|---|
| Rust | `cargo build -p <crate>`, ships `dist/cargo/debug/<bin>` | `cargo build -p <crate> --release`, ships `dist/cargo/release/<bin>`; `test` and `start` add `--release` too |
| .NET | `dotnet build`, ships `dist/dotnet/bin/<project>/debug/` | `dotnet build -c Release`, ships `.../release/`; `test` and `start` read the same configuration (`-c Release --no-build`) |
| Android | `gradle :path:assemble`, ships `outputs/apk/debug/` | `gradle :path:assembleRelease`, ships `outputs/apk/release/` |

Every other tool (Go, Python, Dart, plain JVM, Maven...) has one profile and
ignores the flag. A Vite, Angular or Astro build is already the production
build. A web app with environments takes its mode from the environment
(`build:<env>`), not from `--release`.

- Both profiles stay in the work folder (`dist/cargo/debug/` and
  `dist/cargo/release/`). The shipped folder `dist/<project dir>` holds the
  files of the last build.
- The cache key holds the command, so each profile has its own cache entry. A
  switch back to the other profile restores it from the cache when the task is
  cached.
- `smith release` and the CI phases (`smith ci verify`, `pack`, `native`)
  always run with `--release`. The generated pipelines run these phases, so
  they need no flag of their own.

TypeScript libraries don't build at all. A library's `package.json` exports
its sources (`"exports": "./src/index.ts"`). TypeScript reads them, and so
does Node 24 when an app runs, stripping the types. That's why relative imports
name the file (`./greeting/index.ts`): `tsc` rewrites them to `.js` when it
emits, and `erasableSyntaxOnly` keeps the code to what Node can strip. A
package is read from its sources inside the workspace too. It is published from
`dist/packages/<name>/`, where smith stages a copy of its `package.json` whose
`exports`, `main` and `types` point at the built files, along with its README
and LICENSE.

A package's declarations (`.d.ts`) are written by its `build` script, into the
same build output, so they are cached and restored with it. A package built by
`tsc` gets them from `declaration`. One bundled by esbuild needs
`&& tsc -p tsconfig.build.json --emitDeclarationOnly --declaration --declarationDir <dir>`
after the bundle (convert writes this for Rollup packages). If `package.json`
names a `.d.ts` that the build did not produce, `smith doctor` says so, and
`smith doctor --fix` appends that step to the build script.

`smith doctor` enforces this. Any task output outside `dist/` fails, naming
the task and where its outputs were set (a plugin or `smith.toml`). For Node, a
`tsconfig` whose `outDir` is in the source tree fails too.

## Serving an app for a task

An end-to-end suite needs the app it tests running first and stopped after.
Any task can say so, whatever tool it runs (Playwright's runner, Jest or Vitest
driving `playwright`, Cypress, `pytest-playwright`):

```toml
[projects.web-e2e.tasks.e2e]
serve         = "web:start"               # a task started before the suite, stopped after
serve_url     = "http://127.0.0.1:5173"   # waited for (HTTP 2xx) before the suite starts
serve_timeout = "60s"                     # how long to wait; default 60s
```

`serve` is a task of the same project (`start`) or of another (`web:start`).
smith first runs what that task depends on (`web:start` depending on `build`
makes `build` a dependency of the suite), then starts it in the background with
its output prefixed `web:start │`, polls `serve_url` every 200 ms until it
answers with a 2xx, and runs the suite with `E2E_BASE_URL` set to that URL.
When the suite ends, passed or failed or cancelled, smith stops the app and its
whole process tree.

The suite does not run when the app exits before it answers or does not answer
within `serve_timeout`: the task fails and says why. Without `serve_url` the
suite starts as soon as the app has been started.

The served app is part of the task's cache key: the `serve` target and URL, and
the sources of the app's project and everything it depends on, so a cached
passing suite is a miss when the app changed. `smith why-miss` shows a changed
target as `serve`. `smith doctor` reports a `serve` that names no task,
`serve_url` or `serve_timeout` without `serve`, a `serve_url` that is not
http(s), and a `serve_timeout` that is not a duration.

## Cache

A task's **key** is a SHA-256 over a versioned, canonical encoding of:

- the task id and its command (before `{workspaceRoot}` and `{smith}` are expanded, so keys do
  not depend on where the repository is checked out)
- the declared env (the task's own `env`, never the colour variables smith adds; see
  [Tool colour](#tool-colour))
- the content of every input file
- the sources of every project it depends on, transitively
- the keys of the tasks it depends on
- the OS/architecture, the smith version, and the version of every plugin
  that shapes the project (its language plugin, its stack's plugins, its
  conventions)
- the version of the compiler or runtime the task runs with (`node --version`,
  `go version`, `python --version`, `rustc --version`, `dotnet --version`,
  `java -version`, `php`, `ruby`, `dart`, `cmake`), which the language plugin
  reports as part of the project and probes once per run. A `build` cached on
  Node 20 is a miss on Node 22. A plugin that cannot tell leaves it out, and the
  key is then what it was before

On a hit, smith replaces the task's output directories with the cached files and
replays its log. On a miss it clears the outputs, runs the task, and stores the
result if it succeeded.

The store is a directory (`.smith/cache/v1`) split like Bazel's remote cache:
`ac/` holds one small JSON entry per key; `cas/` holds blobs named by their
SHA-256, shared between entries. Writes land by rename, so an interrupted run
never leaves a half-written entry; an entry with a missing blob is a miss. The local
cache is kept under `[cache] max_size_mb` (default 2048; `0` means no limit): after a run that
stored new results, smith removes the least recently used entries past the limit, at most about
once an hour and never what was used in the last five minutes. The remote cache is never
pruned. [`smith cache`](../manual/cache.md) shows the size (`status`), trims now (`prune`),
deletes the cache (`clear`) and checks it for damage (`verify`).

Each entry also keeps what its key was computed from (the files and their
digests, the command, env, upstream sources and dependency keys), and `last/`
remembers, per task, the key of its most recent cached run. That is what
`smith why-miss` compares with:

```sh
$ smith why-miss api:build
api:build would run: 2 change(s) since its last cached run (2026-10-16 09:12)
  upstream   core changed
  dependency core:build changed   (smith why-miss core:build)
```

It names added, removed and changed input files, a changed command, env
variables (names only), the projects upstream whose sources changed, the
dependency tasks whose keys changed, a new smith or plugin version, and a new
toolchain (`toolchain  node 20.11.0 → 22.3.0`). It runs nothing; `--json` prints the same report.

A run says the same in short for each task it runs: the `task.finished` event of
`--json-events` carries `miss` (see [serve.md](serve.md)), and the terminal
interface shows it as `miss · 2 files changed` in the Tasks of a project and
`Cache miss: 2 files changed` over the log of the task.

Everything goes through a `Storage` interface (`Has/Get/Put/Delete/Walk/Touch`)
with a conformance test. It stores three kinds (`ac`, `cas`, `last`); the
remote backends below implement the same interface.

### Tool colour

When a run's output reaches a person who sees colour, smith asks each tool to colour its own
output, although the tool's stdout is a pipe. The decision is the one smith uses for its own
text: never with `NO_COLOR` or `TERM=dumb`; yes with `FORCE_COLOR`, on GitHub Actions, Azure
Pipelines and GitLab, and in a terminal. `smith run --json`, `--json-events` (see below), the
MCP server and the editor engine are always plain.

- **The tool's own colour.** The task's environment gets `FORCE_COLOR=1` (Node: jest, vitest,
  eslint, pnpm, the `node --test` runner; ruff), `npm_config_color=always`, `CARGO_TERM_COLOR=always`, `PY_COLORS=1` (pytest),
  `PYTHON_COLORS=1`, `MYPY_FORCE_COLOR=1` and
  `DOTNET_SYSTEM_CONSOLE_ALLOW_ANSI_COLOR_REDIRECTION=1`. A plain run gets `NO_COLOR=1` and
  the same variables switched off instead. smith does not set `CLICOLOR_FORCE=1`: Go's terminal
  libraries obey it, so a Go test that checks rendered text would see colour codes.
- **smith paint.** A tool with no colour of its own in a pipe (`go test`, the Rust test
  harness, MSBuild and `tsc` errors) has its result lines painted: pass green, fail and error
  red, warning yellow, skipped dim. smith paints a line only when it has no colour already, and
  only wraps it in colour codes: the characters stay the same.
- **smith's own lines.** The glyph of a line smith prints itself is painted: the start `▶` and the
  arrow `→` dim, `✓` green, `×` red, `!` and `▲` yellow, `»` dim; `smith doctor`, `smith convert`, `smith adopt` and the cache and release reports do the same. Only the
  glyph, never the words. It follows the one colour decision of smith (a terminal, or a CI that renders
  colour; never `NO_COLOR` or `TERM=dumb`) and ignores the tool colour a host hands on, so the
  interface and `--json` read these lines plain.
- **Only colour passes.** Every other escape code (cursor movement, line erasing, progress
  bars, window titles, links) is removed, and a coloured line ends with a reset.
- **What smith reads stays plain.** The failure hint, the CI failure tail, the test counts, the
  CI annotations and the job summary read the output without its codes. A plugin's `Output`,
  `Capture` and `CaptureTimeout` always ask the tool for plain text.
- **The cache stores the log plain.** An entry can come from another machine (the remote
  cache), so the log is stored without escape codes. A replay to a plain destination has none;
  a replay to a colour destination gets smith paint again, but not the tool's own colour.
- **The cache key does not change.** The colour variables are not part of the task's declared
  env, so a run with colour and a run without share their entries.
- **Plugins.** A plugin's stdout is the protocol pipe, so the host passes the decision on in
  `SMITH_TOOL_COLOR` (`1` or `0`); `toolrun.Run` and `toolrun.Quiet` follow it.
- **`--json-events`.** `line` is always plain. When the run was handed tool colour
  (`SMITH_TOOL_COLOR=1`, which only the terminal interface sets) a coloured line also comes
  in `styled` ([Serve](serve.md)).
- **Windows.** smith turns on virtual terminal processing in a classic console, so the codes
  render there too.

### Remote cache

A remote store behind the local cache shares results between machines. CI
builds once and every developer's next run replays it:

```toml
[cache]
remote = "s3://acme-smith-cache/main"   # or https://cache.acme.dev/smith, azblob://acme/smith
remote_read_only = false               # true on developer machines, if only CI should write
```

Every object is signed with HMAC-SHA256 under `SMITH_CACHE_KEY`, a secret the
team shares (a CI secret, a developer's environment), and the signature covers
the object's name too. A local miss asks the remote, and a hit is verified, and
for blobs digest-checked, before it is kept locally and used. An object that
fails verification is a miss, said once. So is a remote that cannot be
reached, and a remote that cannot be written is only a warning. A remote cache
can make a run slower, never wrong. Without `SMITH_CACHE_KEY` the remote is
off: nothing is shared unsigned.

| Store | `remote` | Credentials |
|---|---|---|
| any server taking PUT, GET and HEAD | `https://host/path` | `SMITH_CACHE_TOKEN`, sent as a bearer token, when set |
| S3 | `s3://bucket/prefix` | `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_SESSION_TOKEN`, `AWS_REGION`; `AWS_ENDPOINT_URL_S3` for an S3-compatible store |
| Azure Blob | `azblob://account/container/prefix` | `AZURE_STORAGE_SAS_TOKEN` |
| GitHub Actions cache | `gha://prefix` | none: each job hands smith the job's cache token (see below) |

The generated pipelines pass the key and the backend's credentials to the steps
that run tasks, and keep the cache read-only in pull requests; see
[The remote cache](ci.md#the-remote-cache) in CI pipelines, with a worked Azure
Blob example. The generated pipelines also pass `AWS_ENDPOINT_URL_S3`, so an
S3-compatible store works in CI as it does on a developer machine.

**Example: Cloudflare R2.** R2 speaks the S3 protocol, so it needs no new
setting. Make a bucket, then an R2 API token with object read and write on it.
Set:

```toml
[cache]
remote = "s3://smith-cache/shop"
```

and keep these as secrets: `SMITH_CACHE_KEY`, `AWS_ACCESS_KEY_ID` and
`AWS_SECRET_ACCESS_KEY` (from the token), `AWS_REGION=auto` and
`AWS_ENDPOINT_URL_S3=https://<account id>.r2.cloudflarestorage.com`. Use one
prefix per project in a shared bucket (`shop`, `blog`). Check the current free
allowance on Cloudflare's pricing page before you rely on it.

**Example: the GitHub Actions cache.** Every GitHub repository has a cache its
Actions jobs share, free up to 10 GB, with nothing to create. Set:

```toml
[cache]
remote = "gha://"
```

and keep `SMITH_CACHE_KEY` as a repository secret (`smith cache key` makes it and
sets it with `gh secret set`). GitHub gives the cache service's address and
token to actions only, not to `run:` steps, so the generated workflow adds an
`actions/github-script` step after each smith install that exports
`ACTIONS_RESULTS_URL` and `ACTIONS_RUNTIME_TOKEN`; a hand-written workflow needs
the same step. Pull requests read what `main` stored and write nothing.

Its limits come from GitHub: only Actions jobs reach it, so a developer's
machine uses its local cache (smith says nothing about the remote there); an
entry unused for 7 days is removed, and the oldest go when the repository passes
its limit; smith cannot list or delete entries, so `smith cache clear --remote`
does not apply (remove them under Actions › Caches, or with `gh cache delete`).
The prefix (`gha://shop`) keeps two workspaces of one repository apart.

`SMITH_CACHE_REMOTE` and `SMITH_CACHE_READ_ONLY=1` override the settings for
one machine. The remote holds results only: which run was last (for
`smith why-miss`) and pruning stay local.

**Where a hit came from.** A task the remote served prints `✓ from remote cache`;
a task this machine's cache held prints `✓ from cache`. The closing line counts
both and names the remote ones: `✓ 31/31 tasks succeeded (31 from cache, 29 of
them remote, 1m 2s saved) in 4s`. In `--json` each cached result has
`"source": "local"` or `"source": "remote"`; in `--json-events` the
`task.finished` event of a cached task has the same `source`, and the
`run.finished` summary adds `cachedRemote` (left out when it is 0). So after
`smith cache clear` a hit that still comes says where it came from.

**Filling the remote.** A run uploads what it stores at once. An upload that
fails (the remote did not answer, the machine was offline) is a warning and is
not sent again by the next run, which finds the entry locally.
[`smith cache push`](../manual/cache-push.md) sends every local entry the
remote lacks, signed as a run signs it; it asks first (`HEAD`) and never
uploads an entry the remote holds. The interactive shell shows the state of
the remote in its header and the count of entries it lacks on Home (see
[the shell](../manual/tui.md#the-screen)).

**Clearing the remote.** `smith cache clear --remote` deletes every entry and
blob under the remote's prefix (`--all` clears the local cache too); plain
`smith cache clear` stays local. It lists the prefix (S3 `ListObjectsV2`, Azure
List Blobs, page by page) and deletes each object, after a question that names
the store, the workspace and the count. A plain `https://` store cannot list:
smith deletes there only the entries this machine's cache holds, and says so.
The credentials need list and delete rights; a 403 says which. See
[`smith cache clear`](../manual/cache-clear.md).

### Set up the remote cache

Four things make a remote cache work: a storage place, a key, the backend's
credential, and the setting. You make the key yourself; smith never stores it.
[`smith cache setup`](../manual/cache-setup.md) walks through all four with
choices: it lists the places with `az` or `aws` (each command shown before it
runs), writes `[cache] remote` after you confirm, makes the key and the Azure
SAS token, and prints the steps for each CI provider in `[ci] providers`. For
Azure Pipelines the setup sets the secret variables itself when you agree: it
finds the pipeline from the git remote, asks before it replaces a variable that
exists, and shows the organisation, project, pipeline and names (never the
values) before it writes. The value reaches Azure through a private temporary
file, never a command line. If `az` or its `azure-devops` extension is missing,
or nobody is signed in, the setup says which and shows the steps to do by hand.
The interactive shell shows the same setup as screens (Enter on `cache.remote` in
the Settings tab, or the command palette), and VS Code opens it in a terminal.
The sections below say the same by hand.

**What the key is.** `SMITH_CACHE_KEY` is a random secret that every machine and
pipeline of the team shares. smith signs each cached object with it
(HMAC-SHA256) and checks the signature before it uses the object. A person who
can write to the storage but does not know the key cannot plant a result.

**Who makes it.** You do, once: run `smith cache key`. It makes 32 random bytes
from the operating system (64 hex characters) and puts them on the clipboard
without showing them. `smith cache key --print` prints the key instead. On a
terminal, `c` copies the key again, `g` makes another one (the old key is then
wrong: use the newest everywhere), `u` keeps it for your user (Windows: a user
variable, after the command is shown and asked; macOS and Linux: a marked block in the profile of
your shell, written only after you press Enter on the file and the lines with the key hidden;
`smith cache key --remove` undoes it), and `q` ends. The clipboard
clears after 60 seconds, or on `q`, but only if it still holds the key
(`--clear-after 0` turns this off). A clipboard-history tool may keep a copy.

**Where it lives.** In the environment only. smith does not read it from
`smith.toml` or from a `.env` file. In CI it is a secret of the provider:
GitHub repository secret, Azure Pipelines secret variable, GitLab masked
variable, CircleCI project variable, Bitbucket secured repository variable
(`smith ci check` lists the steps for the providers in `[ci] providers`). On a
developer machine it is a user environment variable or a password-manager entry
the developer exports.

**Without the key** the remote is off: nothing is shared unsigned, runs use the
local cache, and `smith doctor` warns once. A pull request from a fork gets no
secrets, so the remote is off there too. Other pull requests only read the
cache; a push to the release branch writes.

**Rotating it.** Make a new key, put it in every place, and delete the old one.
Objects signed with the old key fail verification and count as misses, so the
cache fills again under the new key. Nothing is wrong or lost; the next runs
are slower once.

**SAS token or key.** They are different secrets. The key (`SMITH_CACHE_KEY`)
proves an object is yours. For Azure Blob the SAS token
(`AZURE_STORAGE_SAS_TOKEN`) lets smith reach the container, with read, write,
delete, create and list permission (`rwdcl`; a developer who only reads needs
read). Delete and list are for `smith cache clear --remote`: a token made before
smith asked for them cannot clear the remote, so issue a new one. A SAS token
expires, so renew it before its date and update the secret. Signing in to Azure
through `az` directly is not supported by the backend today.

The SAS token screen of `smith cache setup` works like the key screen. It names the variable, and
`u` keeps the token for your user as `AZURE_STORAGE_SAS_TOKEN` with the same confirmation (a user
variable on Windows, a marked block in your shell profile elsewhere). A token signed in as you
(user delegation) lasts at most 7 days, because Azure limits it, so the question offers only 7
days and a Back choice. A weekly expiry means renewing the CI secret every week. A token signed
with the account key can last 30, 90 or 365 days. `smith cache key --remove` removes both
variables.

**One prefix for each workspace.** The cache key of a task does not include the
workspace. Give each workspace its own prefix, for example
`azblob://acme/cache/smith/shop` and `azblob://acme/cache/smith/blog`. The
workspaces stay apart, and deleting a workspace's prefix deletes only its
cache. Two workspaces may share one prefix when they share code, so one fills
the cache for the other. Blob storage has no real folders: a prefix appears at
the first write.

Google Cloud Storage is not supported. Use S3, Azure Blob or an HTTPS server.

## Affected

```sh
smith affected [--base main]
smith test --affected
```

The affected projects are those owning a changed file (since the merge base
with the base branch, plus uncommitted and untracked files) and every project
that depends on them. The base is `--base`, else `SMITH_BASE`, else the pull
request target (`GITHUB_BASE_REF`, `SYSTEM_PULLREQUEST_TARGETBRANCH`,
`CI_MERGE_REQUEST_TARGET_BRANCH_NAME`), else the release branch.

When smith cannot be sure it affects **everything**: no base, an unknown base, no
common ancestor (a shallow clone), or a changed workspace-level file such as
`smith.toml` or a lockfile. Documentation (`*.md`, `docs/**`) never affects a
project. Too wide costs minutes; too narrow reports green for code nothing
checked.

### Shared schemas

A JVM service that exports an OpenAPI spec, with a Go client and a TypeScript
frontend generated from it, shares no import with them, so the language
plugins report no edge. smith links them through the schema. A project owns
the OpenAPI (`openapi.yaml`, `swagger.json`), AsyncAPI (`asyncapi.yaml`),
Protocol Buffers (`*.proto`) and GraphQL (`*.graphql`, `*.gql`) files inside
its directory, and a consumer names what it consumes:

```toml
[projects.orders-go]
consumes_schemas = ["services/orders/openapi.yaml"]

[projects.storefront]
consumes_schemas = ["services/*/openapi.yaml", "contracts/*.proto"]

[projects.orders]
schemas = ["contracts/*.proto"]     # owned, though outside its directory
```

A consumer depends on the owner of every schema it consumes, so changing the
spec marks the owner and its clients affected (`smith affected`,
`smith run --affected`), orders the owner's tasks before theirs, and shows in
`smith graph`. A schema outside every project's directory still names its
owner instead of affecting everything. The globs are workspace-relative; see
[configuration](configuration.md#shared-schemas).

`smith graph --blast-radius <project|file>` lists everything a change reaches,
across languages, and whether each step is an import or a schema:

```text
$ smith graph --blast-radius services/orders/openapi.yaml
services/orders/openapi.yaml starts at orders
  orders-go            via schema of orders
  storefront           via schema of orders
```

### Generated code from schemas

`[projects.<name>.generate]` turns a shared schema into code in the consumer,
without a hand-written task:

```toml
[projects.orders-go.generate]
schema = "services/orders/openapi.yaml"
generator = "go"
version = "7.8.0"
```

smith adds a `generate` task to `orders-go` that runs before its `build`,
`lint`, `typecheck` and `test`. Its only input is the schema file (so it is
cached on the schema's content, and re-runs only when the schema or `version`
changes), and its output is the `out` directory (default `generated`), restored
on a cache hit. The project consumes the schema, so the graph, `smith affected`
and `smith graph --blast-radius` already link it to the schema's owner.

For an OpenAPI file the command is `npx @openapitools/openapi-generator-cli@<version>
generate -i <schema> -g <generator> -o <out>`; for a `.proto` file it is
`protoc -I <dir> --<generator>_out=<out> <schema>`. `version` is required so
the tool is pinned (it is also `SMITH_GENERATOR_VERSION` in the task's
environment). Any other tool, or a protoc wrapper, goes in `command`, with
`{schema}`, `{schema_dir}`, `{out}` and `{generator}` replaced. The task can be
refined like any other with `[projects.<name>.tasks.generate]`.

### Watch paths for deployment platforms

```sh
smith affected --paths      # every app, a tab, the directories to watch
smith affected --json       # the same under "watch", with the affected projects
```

A deployment platform that rebuilds on a push needs to know which directories
can change an app: the app's own and those of every project it depends on,
transitively. For each app:

```
web	apps/web libs/core libs/ui
api	apps/api libs/core
```

Both list every app, affected or not, and ignore `--base`.

## Paths

Inside smith every path is POSIX and relative: project roots, task `cwd`,
inputs and outputs, cache entries and keys, graph and JSON output. Paths keep
the case git reports for them. Whatever a plugin or `smith.toml` gives is put
in that form when the workspace is read (backslashes become slashes, `.` and
`..` segments are resolved), and an absolute path or one that climbs out of
the workspace is an error.

On disk smith joins them to the absolute workspace root, so files nested past
Windows' 260-character limit still save to and restore from the cache: Go
adds the `\?\` long-path prefix to absolute paths. Git itself needs
`git config core.longpaths true` to check such files out.
