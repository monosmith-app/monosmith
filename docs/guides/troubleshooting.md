# Troubleshooting

Find your symptom, run the command, apply the remedy. Two commands solve most
problems, so start with them:

```sh
smith doctor      # every failed check names its remedy
smith why-miss <project>:<task>   # why a task ran instead of coming from the cache
```

If this page does not help, `smith explain <project>:<task>` shows how a task
resolved and where each value came from, and `smith info` shows the smith
version and workspace in use.

## smith says it cannot find the workspace

```text
× this folder is not a smith workspace yet (there is no smith.toml); it already holds a repository
  → smith adopt --dry-run shows what bringing it under smith involves
```

The advice depends on the folder: an Nx or Turborepo workspace is sent to
`smith convert --dry-run`, any other existing repository to
`smith adopt --dry-run`, and an empty folder to `smith new <name>`. In an empty
folder the message reads "there is no smith workspace here (no smith.toml in
this folder or above it)".

smith looks for a `smith.toml` in the current folder, then in each parent.
Change into the workspace, or set `SMITH_WORKSPACE_ROOT` to its path. Commands
that make or inspect a workspace, or need none, work outside one: `new`,
`convert`, `adopt`, `info`, `kinds`, `schema`, `commands`, `plugin`,
`completion` and `help`. In a terminal, a bare `smith` outside a workspace
opens the Start menu instead.

## smith says smith.toml needs a newer smith

```text
smith: This smith (1.100.0) is older than smith.toml needs. Run `smith update`.
```

A teammate or CI used a newer smith that added tables or keys to `smith.toml`
(or raised its `schema`), and this smith does not know them. Run `smith update`. When a launcher
runs smith and the workspace pins `[workspace] smith`, raise the pin instead: the launcher runs
the pinned version. `--verbose` adds the parse errors, one per unknown table or
key. A single unknown key is not taken for a newer smith, because it is more
likely a typo: that error names the key.

## A task ran again and I expected the cache

Ask:

```sh
smith why-miss web:test
```

```text
web:test would run: 1 change(s) since its last cached run (2026-10-19 07:21)
  upstream   ui changed
```

The answer names the cause. What each label means:

| Label | Cause | What to do |
|---|---|---|
| an added, removed or changed file | an input changed | expected. If the file should not matter, narrow the task's `inputs` in `smith.toml` ([tasks](../reference/tasks-and-cache.md#tasks)) |
| `upstream` | a project this one imports changed | expected |
| `dependency` | a task this one waits for has a new key | run `smith why-miss` on that task |
| `command` | the command changed, for example after a plugin or stack change | expected |
| `env` | a declared environment variable changed (names only) | expected |
| a new smith or plugin version | the key includes both | expected after an upgrade |
| `toolchain  node 20.11.0 → 22.3.0` | the compiler or runtime changed | expected; pin the version in CI and locally |
| `serve` | the app a task serves changed | expected |

Surprising misses usually come from three places:

- **A task rewrites its own inputs.** A build that writes a file inside the
  project, or a formatter that rewrites sources, changes the key every run.
  `smith doctor` fails with "tracked files are not generated files" and "every build
  writes to dist/" for the two common forms.
- **A task reads files its `inputs` do not list.** Then the cache serves a stale
  result, not a miss. Add the files to `inputs`.
- **The cache is shared with another machine that has other tool versions.**
  Compiler versions are part of the key, so a cache from CI on Node 24 does not
  answer a laptop on Node 22. Align the versions (`smith doctor` warns when
  Node or Python differ from CI).

To skip the cache once, use `smith run <task> --no-cache`. To remove it, run
[`smith cache clear`](../manual/cache-clear.md).

## The cache is using too much disk

smith keeps the local cache under `[cache] max_size_mb` (default 2048) by itself:
after a run that stored new results it removes the least recently used entries
past the limit. `smith cache status` shows how big the cache is, how full it is
against the limit, and which tasks take the room; `smith doctor` warns when it
is over. Entries and blobs less than five minutes old are kept, so a cache can be
over its limit for a few minutes after a big run.

- To trim now: `smith cache prune` (`--dry-run` shows what would go, and
  `--max-size-mb 512` trims below the setting).
- To lower the limit for good: `smith config set cache.max_size_mb 512`. `0`
  means no limit, and then nothing is pruned.
- To delete it all: `smith cache clear`.
- If `smith cache status` shows unusable entries, or a crash left the store
  damaged: `smith cache verify --fix`.

See [`smith cache`](../manual/cache.md).

## A task is wrong, but it passes from the cache

Run with `--no-cache` to see whether the task really passes. If it fails
then, the key is missing an input: list it under `inputs` for that task (see
the previous section).

## Remote cache does nothing

A remote cache is off unless `SMITH_CACHE_KEY` is set, because smith signs
every object and never shares anything unsigned. `smith doctor` says so, with
the remedy: export `SMITH_CACHE_KEY` with the value your team shares, plus the
backend's credentials (see [the remote cache](../reference/tasks-and-cache.md#remote-cache)),
or leave it unset to work with the local cache. A remote that cannot be reached
is a plain miss, never an error. `SMITH_CACHE_READ_ONLY=1` makes a machine
read the shared cache but never write it.

## What `smith doctor` reports, and what to do

Every failed check prints a `→` line with the remedy, one per way out. Checks
that pass are summarised: a check that repeats for every project is one line
("npm workspaces include each project (23 projects)"); `smith doctor --verbose`
lists them all. The checks, grouped by who owns them:

### Workspace checks (owned by smith)

| Check | Meaning and remedy |
|---|---|
| the cache directory is ignored by git | `.smith/` would be committed. Add `.smith/` to `.gitignore` (`smith doctor --fix` does it) |
| the repository has commits | releases and `--affected` need history. Make the first commit |
| the local cache is within its limit (a warning, only once a cache exists) | the cache is bigger than `[cache] max_size_mb`. Run `smith cache prune` |
| the local cache has no unusable entries (a warning, only once a cache exists) | entries that can never be a hit. Run `smith cache verify --fix` |
| `derived file <path> (<renderer>) is up to date` (only with `[derive] enabled = true`) | the finding names the state and the owner. A file in `stale` or `missing`: run `smith derive`. A file in `drift` or `diverged`: read the diff with `smith derive --explain <path>`, then `--replace`, `--adopt` or `--eject` it. See [Derived files](derived-files.md) |
| the clone has full history | a shallow clone cannot compute versions or affected projects. `git fetch --unshallow`; in CI, check out with `fetch-depth: 0` |
| the monosmith dependency is the launcher (a warning) | package.json (or its lockfile) resolves `monosmith` 2.x or older, which is smith itself. From 3.0 the package is the launcher, and smith no longer publishes its versions to npm, so that dependency stays old for good. An exact 3.x version with no lockfile (`"monosmith": "3.16.0"`, which `smith convert` wrote up to 3.16) names a smith version that npm does not have, so `npm install` fails with `ETARGET`. `smith doctor --fix` asks first: it sets the dependency to `^3` and runs `npm install` to refresh package-lock.json. When the workspace has no `[workspace] smith` and ran a 2.x smith, it also pins the version you had, so the same smith keeps running |
| tracked files are not generated files | git tracks a file that .gitignore ignores or a task writes (a build output, a cache). Stop tracking generated files (`git rm --cached <file>`), or commit the change on purpose |
| every build writes to dist/ | a task's output is outside `dist/`. Point the tool there (tsconfig `outDir`, `--outdir`, `-o`) and set the task's `outputs` in `smith.toml` |
| `<project> compiles into dist/<dir>` | a Node app builds into its own folder, or its `package.json` `main` reads it (a warning). `smith doctor --fix` offers to move it (per project, with a preview), offers the standard layout with a `.pre-smith` copy of each replaced tsconfig, or refuses with the reason. See [doctor](../manual/doctor.md#a-build-that-writes-outside-dist) |
| every task that serves an app can start it | `serve` must name an existing task, `serve_url` must be an `http(s)` URL, `serve_timeout` a duration like `60s`, and both only with `serve` |
| projects do not import each other in a cycle | smith cannot order a cycle: `smith doctor` and `smith graph` still open the workspace and list it with the import to remove, while `run`, `build`, `affected` and releases stop with `smith: projects import each other in a cycle: ui → web → ui`. Remove that import, move what both need into a project neither imports back, or merge the two |
| package-lock.json matches package.json (a warning, only for an npm workspace that has a lockfile) | `npm ci --dry-run` refuses the lockfile, so CI and a fresh clone cannot install. Run `npm install`, then commit package-lock.json (`smith doctor --fix` runs the install and asks first). The dry run installs nothing and takes about a second |
| package-lock.json holds the packages every platform needs (a warning, only when a lockfile exists) | an entry of the lockfile depends on a package the lockfile does not hold, usually the optional packages (`@emnapi/*`, platform binaries) of an OS other than the one that made it, so `npm ci` fails on CI. `smith doctor --fix` removes package-lock.json and runs `npm install --package-lock-only` to resolve every platform (it asks first). Commit the new file. The check only reads the file |
| every package name starts with the workspace namespace | renames the package in its manifest (npm, Composer, Cargo, Python; asks first, and only when no other project depends on it) |
| CI pipelines match the workspace | the generated pipeline is stale. Run `smith ci generate` and commit it (`smith doctor --fix` does the same) |
| The MonoSmith agent files are installed and current (a warning) | `.claude/agents/smith.md`, `.mcp.json` or `.vscode/mcp.json` is missing, has no smith server, or is an older text smith wrote. Run `smith agent install`, or set `[agent] enabled = false` in `smith.toml`. A file you edited is yours and passes |
| release tags resolve under each project's tag prefix | a project's release tags use another name, so its next release would start from scratch. `smith adopt --tags` creates them |
| release tags are not behind the registry | a version is already published beyond the latest tag. See [releasing](../reference/releasing.md) |
| `<project> can be verified` (a warning) | the project has no `lint` or no `test` task, so CI never checks it. Add the task, or declare it under `[projects.<name>.tasks]` |
| `<project>:<task> keeps the dependencies its plugins add` (a warning) | a `depends_on` override in `smith.toml` replaces the plugin's list, dropping dependencies it did not repeat. Add them back, or leave them out on purpose (`smith explain <project>:<task>` shows where each field came from) |
| `task settings shared by projects are written once` (a warning) | two or more projects repeat the same task override in `smith.toml`. `smith doctor --fix` writes them once as a `[[groups]]` entry and keeps your comments; see [groups](../reference/configuration.md#groups) |
| `smith.toml uses current key names` | `smith.toml` has a key smith renamed (`[[task_groups]]` is now `[[groups]]`), and every command but `smith doctor` stops. Run `smith doctor --fix`: it shows the rename as a diff and keeps your comments |
| `every group names a project` (a warning) | a `[[groups]]` entry selects no project. Check its `select` against your project names, folders, kinds, languages and tags, or delete it |

### Language checks (owned by each language plugin)

| Language | Checks |
|---|---|
| Go | `go.work` exists and lists exactly the workspace's Go modules (`go work use ./libs/x`, or `smith doctor --fix`); Go is installed and at least the version `go.work` names; `golangci-lint` is installed at the version CI pins (`smith doctor --fix` runs `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@<version>` and nothing else); a package requires in `go.mod` every module it imports (the `deps-check` task, `go mod tidy`) |
| Node | Node.js matches CI's major version (a warning); dependencies are installed (`npm install` at the root); every project is in the root `package.json`'s `workspaces` (add `"libs/*"`, or leave a standalone project out with `exclude`; `smith add` puts a new Node project in a folder the globs already cover and runs this check before it says "Done"); a package imports only what its `package.json` declares (the `deps-check` task); the scripts of the root and of each project call files and tools that exist (a `node ./scripts/x.mjs` whose file is gone, a tool such as `oxfmt` that is not installed), and the packages the ESLint config imports are installed; `tsconfig` `outDir` points into `dist/` |
| Python | the `.venv` exists (`smith doctor --fix` creates it and installs `requirements-dev.txt`, and nothing else); `requirements-dev.txt` exists; the venv's Python matches CI (delete `.venv` and run `smith ci setup`); a package declares in `pyproject.toml` a distribution for every module it imports (the `deps-check` task) |
| Rust | `cargo` is installed; the root `Cargo.toml` is a workspace and lists every crate in `members` |
| .NET | the .NET SDK is installed; `nuget.config` matches `[registries]` (`smith doctor --fix`) |
| Ruby, PHP | the interpreter and Bundler or Composer are installed |
| C and C++ | CMake, Ninja, a compiler and cppcheck are installed; `VCPKG_ROOT` is set when a `vcpkg.json` exists |
| Dart, Flutter | the SDK is installed, and lives outside the workspace |
| JVM | a JDK, Maven, Gradle or the Android SDK, as the projects need |
| Bicep | the Azure CLI and the Bicep CLI |
| Lua | LuaRocks and luacheck are installed; each rockspec is named for its version (a warning) |
| Swift | `swift` is installed |
| Objective-C | `pod` and `xcodebuild` are on PATH (macOS only; warnings elsewhere) |
| AppleScript | `osacompile` is on PATH (macOS only; a warning elsewhere) |
| Docker convention | the container engine (Docker, Podman or nerdctl) is running; image descriptions fit the registry's length limit |

`smith doctor --fix` shows each fix first (diffs, the commands it runs, the
questions it asks) and applies the safe ones once you confirm. `--only "<check>"`
applies one fix by name and `--choose 1,2` answers its questions by option number,
so a script can apply a fix that needs a decision; in the terminal interface the
Doctor tab does the same with the fix wizard (`f` for one check, `x` for every
fix that needs no decision; see [the terminal interface](../manual/tui.md#the-doctor-fix-wizard)
and [`smith doctor`](../manual/doctor.md)). These have a fix
beyond the safe ones, which doctor asks about:

| Check | The fix |
|---|---|
| every build declares the directories it writes as outputs | declares them in `smith.toml` (safe), for all the projects at once |
| CI pipelines match the workspace | regenerates them, keeping your slot contents (safe when no slot would be lost) |
| The MonoSmith agent files are installed and current | writes the missing files and updates the ones smith wrote (safe) |
| tracked files are not generated files | `git rm --cached` on them; asks whether to add the output directory to `.gitignore` |
| `<project> can be verified` (no lint task) | adds a `lint` task running ESLint to `smith.toml`, for every Node project without one |
| `<project>` declares the packages it imports | adds each package to `package.json` at the range the workspace already uses (asks which when projects disagree), then `npm install` |
| internal dependencies use "*" | rewrites each pinned range on a package of the same workspace to `*`, then regenerates `package-lock.json` (asks first) |
| the packages the ESLint config imports are installed | `npm install`, or `npm install -D` for a package nothing declares |
| the scripts of the root or a project call files and tools that exist | asks: install the missing tool, or remove the script that starts it |
| Node dependencies are installed | `npm install` |

A check with no fix (a file a script runs that is gone, a build that writes
outside `dist/`) needs a decision only you can make; its remedy says what.
`smith doctor --json` prints every finding for tools.

## Adding, installing and undoing

Each row is a message you can see, what it means and what to do.

| smith says | What it means and what to do |
|---|---|
| `nobody can confirm this change: there is no terminal and --yes was not given` | A command that changes files asks first. With no terminal nobody can answer. Add `--yes` to apply the plan, or `--dry-run` to read it. |
| `azure-functions needs a choice on the trigger axis, and none is the default: add one of ... to --with` | A function app needs the trigger and the runtime, and smith never picks them. Add one of each to `--with`, for example `--with azure-functions,http-trigger,node24`. |
| `<name> is a project of this workspace (...) and a package on the registry` | The name exists in both places. Run `smith install -p <app> workspace:<name>` for your project, or `smith install -p <app> --registry <name>` for the registry package. |
| the add ended with `exits with 1` and a missing tool | The project exists. Install the tool (`smith tools install`), then run `smith run build test -p <project>`. |
| `Not committed. Review it with git status` | Expected. smith commits only with `--commit`. Run `smith commit` to commit what the last command changed. |
| `smith undo` prints `files changed since smith add ...` | `smith undo` reverts a change that smith committed, and only when nothing touched the same files since. Undo the later changes first, then run `smith undo --dry-run`. A change that was never committed is not undone this way: commit it with `smith commit`, or discard the files with git. |
| `smith cannot choose which files to commit: your own changes are in the work tree too` | `smith commit` found changes that are not the operation's. Name `--only-operation` to commit only the operation's files, or `--all` to commit everything git shows. |
| `smith remove` refuses to delete a folder | The folder holds files git cannot bring back. Pass `--keep-copy` (the folder moves to `.smith/removed/`) or `--delete`. |
| `smith add` asks nothing and picks a build tool you did not choose | The project follows its sibling projects. It says why. `--fresh` gives the stack's default, `--like <project>` copies one project. |
| `release --rehearse` says the registry refused the credential (401) | The token is missing or cannot publish this name. Create a token for the registry and set the variable the message names. |

## Installed dependencies are broken

Do not delete `node_modules`, `.venv` or a lockfile by hand. Run
[`smith deps repair`](../manual/deps-repair.md) (or `H` on the Deps tab of the TUI) and pick the
lightest repair that can clear the problem:

| Symptom | Repair |
|---|---|
| A package is installed that no manifest declares, or a tool warns about extraneous packages | `prune` |
| An install stopped half-way, files of a package are damaged, a binary of a package is missing | `reinstall` (the versions stay) |
| The lockfile is damaged or does not match the manifests, and `reinstall` did not help | `lockfile` (the versions can change: review and commit the new lockfile) |
| A download is corrupt (an integrity or checksum error) | `cache` (other workspaces on the machine download again) |

`smith deps repair --dry-run` shows what each repair deletes and runs. smith deletes a link as a
link, so the workspace packages npm links into `node_modules` keep their files.

## Windows

- **Run smith from PowerShell, Git Bash or Windows Terminal.** Paths smith
  prints use forward slashes (`{workspaceRoot}/.venv/Scripts/python.exe`) on
  every system. That is deliberate and works on Windows.
- **Line endings.** smith keeps the line ending of a file it edits, so a CRLF
  checkout stays CRLF. A file it creates follows an `eol` rule in `.gitattributes`
  (`smith new` writes `eol=lf`), then git's `core.eol` and `core.autocrlf`, then the
  files beside it. The `CRLF will be replaced by LF` warnings git prints on Windows
  are harmless.
- **Long paths.** smith stores cache files with the `\\?\` prefix, so files past
  260 characters are cached correctly. Git itself needs `git config core.longpaths
  true` to check such files out.
- **Ctrl+C** stops every process smith started, through a Job Object.
- **SmartScreen** warns about an unknown publisher the first time a downloaded
  `smith.exe` runs. Choose More info, then Run anyway, or install with the script
  or a package manager. See [installing](../getting-started/installing.md).
- **Plugins written in Python or Node.** Windows cannot execute a `.py` file
  ("%1 is not a valid Win32 application"). Launch it with a `.cmd` file, and write
  that path with backslashes. See [writing a plugin](writing-a-plugin.md).
- **npm prints `EBADENGINE` and `ERESOLVE` warnings** while `smith add` installs
  a Node project. They come from npm (a dependency wants a newer Node patch
  version, or a peer range), not from smith. They do not fail the command.

## CI differs from my machine

- **Everything is affected in CI but not locally**, or the reverse. On a pull
  request smith compares with the pull request's target branch; locally it
  compares with `main`. A shallow clone cannot find the merge base, so smith
  treats everything as affected. Check out with `fetch-depth: 0` (the generated
  pipeline does).
- **The pipeline is out of date.** `smith ci generate` rewrites it; put your own
  steps between the `smith:slot` markers and they survive. `smith ci generate
  --check` fails on drift.
- **Secrets.** `smith ci check` lists the secrets to create and each private
  registry's permissions.
- **Toolchain versions.** The pipeline installs the versions the plugins pin
  (Node 24, Python 3.12, the Go version in `go.work`). `smith doctor` warns when
  yours differ, because different versions mean different cache keys.
- **Slow installs.** Generated pipelines cache each package manager's download
  store (npm, pip, Go modules, cargo, NuGet, Composer, ...), keyed on the
  lockfiles. See [CI pipelines](../reference/ci.md#package-download-stores).
- **Releases do not run on pull requests.** A pull request only comments a
  preview (`smith release --dry-run --comment`). Releases run on pushes to the
  release branch (`[release] branch`, default `main`).

## Private registries

Installs and publishes go to the public registries unless you name a private one.
Declare it once and point installs and releases at it:

```toml
[registries.acme-libs]
npm = "https://pkgs.dev.azure.com/acme/_packaging/libs/npm/registry/"

[workspace]
registry = "acme-libs"      # installs resolve from it
```

smith writes the matching `.npmrc` (and `nuget.config`) between `# smith:registry`
markers and keeps the rest of the file yours. `smith doctor` fails when the file
and `smith.toml` disagree, and `smith doctor --fix` repairs it. Tokens come from
environment variables you name, and `smith ci check` lists what to create as
secrets. The full format is in
[configuration](../reference/configuration.md#private-registries).

## A release stops with `TLOG_CREATE_ENTRY_ERROR`

npm signs a package with a provenance attestation and writes it to a public transparency log
before the registry stores the package. If a publish stops between the two steps (a killed job, a
network error), the attestation exists and the package does not. A second publish of the same
version fails with `TLOG_CREATE_ENTRY_ERROR` and "(409) an equivalent entry already exists in the
transparency log", because the same attestation cannot be written twice. That version cannot be
published with provenance any more.

The way out is the next version of the project. Add an empty commit that names it and push it:

```sh
git commit --allow-empty -m "version(smith)[2.0.0-beta.27]"
git push
```

Replace `smith` with the project and the version with the one after the stuck one. The release
that follows publishes new packages with new attestations. smith prints this advice when it sees the
error.

## The smith launcher cannot install smith

`smith` from npm, PyPI or NuGet is a launcher: on the first run of a version it downloads that version into
`~/.smith/versions` ([installing](../getting-started/installing.md#the-launchers)). Each
message starts with `smith launcher:` and names the cause:

| Message | Cause and remedy |
|---|---|
| `cannot reach github.com (…)` | No network, or a firewall that reaches only your package registry. Set `SMITH_DOWNLOAD_URL` to a mirror of smith's release files. |
| `… answered 404` | The version does not exist (check `[workspace] smith` or `SMITH_VERSION`), or the mirror lacks it. |
| `smith <version> was not installed: the signature of checksums.txt does not match smith's release key` | The file is not the one smith released, or the mirror changed it. Nothing was written. Download again from GitHub or fix the mirror. |
| `… does not match its checksum` | The archive was cut short or changed on the way. Nothing was written; run the command again. |
| `smith is not built for <system> on <processor>` | smith ships for macOS, Linux and Windows on x64 and arm64. |
| `GitHub lists no smith release` | GitHub's rate limit for anonymous requests; set `GITHUB_TOKEN`, or pin a version so no list is needed. |

## An app installed from npm says a platform package is not installed

An app that smith releases to npm as binaries (`[projects.<app>.release] npm`) installs through an
npm launcher. It runs the binary of the package for your system, for example `@acme/cli-win32-x64`,
which npm installs as an optional dependency. If that package is missing,
npm gives no error at install time, and the first run says "`<package>` is not installed". The
launcher then asks npm, with a 5 second limit, whether that package exists at the same version, and
tells you which of three situations you are in. It changes nothing without your yes.

1. The package is on the registry now. The install missed it, for example an interrupted or
   partial install. The launcher prints `npm install -g <package>@<version>` and, in a terminal, asks
   "Install it now? [Y/n]". Enter installs it. Without a terminal it only prints the command. For a
   CI job, set `SMITH_AUTO_FIX=1` and the launcher runs that install itself.
2. The package is not on the registry yet. A release can take 5 to 10 minutes to spread over npm.
   Try again in a few minutes. In a terminal the launcher offers to "Wait and retry every 30
   seconds, for up to 10 minutes? [y/N]". The default is no. When the package appears it offers the
   install of situation 1.
3. npm could not be asked: npm is not in PATH, it did not answer in 5 seconds, or there is no
   network. Run `npm install -g <package>@<version>` when you are online. Do not install with
   `--omit=optional`, which leaves out all platform packages.

For a CI job that installs `@acme/cli@next` right after a release, wait a few minutes or install the
exact version. The release itself does not move `next` before every platform package can be fetched
(`[release] propagation_wait`, see [releasing](../reference/releasing.md)).

## A release did not do what I expected

```sh
smith release --dry-run
```

shows every package, its new version, why, and its status. Packages with no
`feat`, `fix` or breaking commits since their last tag do not release. Only
`package` projects release to registries; libs are released inside the packages
that use them. A release refuses to run off the release branch. A release that
failed half way resumes when you run it again.

## An editor or tool cannot read smith's output

Use the `--json` flag. Output meant for people changes between versions; the
JSON contracts are stable. See [editors](editors.md).

## Still stuck

Open an issue at
[github.com/monosmith-app/monosmith/issues](https://github.com/monosmith-app/monosmith/issues)
with the output of `smith info` and `smith doctor`.
