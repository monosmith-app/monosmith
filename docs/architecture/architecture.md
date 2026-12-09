# Architecture

How smith is built today. The decisions behind it are in
[decisions](decisions/README.md); the plugin protocol in detail is in
[plugins.md](../reference/plugins.md).

This page is the overview. The deep dives:

| Page | Answers |
|---|---|
| [The plugin system](plugin-system.md) | what a plugin is, the handshake, roles and levels, who speaks in what order when a project is assembled, how plugins interact (and why they never call each other), failure modes |
| [How tasks run, and how the cache decides](execution-and-cache.md) | task graph, scheduler, process-tree cancellation, serving an app, the exact cache key, the store, the signed remote cache, affected, why-miss |
| [Releases and CI](release-and-ci-internals.md) | the release plan, lineage and preflight, one project's release step by step, assets and distribution, the provider-neutral pipeline model, slots, the phases |
| [Technology](technology.md) | why Go and a single binary, libraries, process boundaries, cross-platform handling, the security model, the test layers |
| [Recipes and CI](recipes-and-ci.md), [TUI and IDE](tui-and-ide.md) | the design notes for those features |
| [System context and containers](system-context.md) | who and what smith talks to, and the programs it is made of |
| [Discovery](project-discovery.md), [project graph](project-graph.md), [task graph](task-graph.md), [cache](cache.md), [affected](affected.md) | how projects are found and ordered, how a task's result is keyed, and what a change touches |
| [The repository's slice architecture](slice-architecture.md) | how the Go code is organised and which way the dependencies point |
| [Decision records](decisions/README.md) | each major decision, with its context and sources |

## The repository

One Go workspace (`go.work`), one module per project. smith builds, tests and
releases this repository itself.

| Path | What it is |
|---|---|
| `apps/smith` | the `smith` command: the core, the CLI, the TUI, and every built-in plugin linked in |
| `libs/plugin-<name>` | one built-in plugin each: `node`, `node-toolchains` (typescript, eslint, jest, vitest, playwright, vite, angular, astro, vscode, tauri), `python`, `go` (which also holds `pluginkit`, the plugin that scaffolds plugins), `dart`, `dotnet`, `rust`, `ruby`, `php`, `jvm`, `cpp`, `bicep`, `lua`, `applescript`, `vba`, `swift`, `objc`, `bundle` (projects with no language), `docker`, `recipe`, `vertical-slices`, `architectures` (the other architectures, such as hexagonal and clean) |
| `libs/actions` | the one catalogue of what smith can do (`catalog`), read by the command line, the shell, the MCP server and the engine server ([ADR 0029](decisions/0029-one-list-of-actions.md)) |
| `packages/plugin-sdk` | the protocol types (`protocol`), a server loop for plugins (`serve`), a client for hosts (`host`), framing (`transport`), the conformance suite (`conformance`), and helpers for templates (`templating`), tool runs (`toolrun`), JSON, TOML and XML documents (`jsondoc`, `tomltext`, `xmltext`), line endings (`lineendings`), file edits (`fileedits`), project kinds (`projectkind`), the catalogue of the programs plugins need (`toolcatalog`, with `tooldefaults` for a linter's default configuration), the local tool each cloud function host needs (`functionhost`), release archives (`releaseassets`), moved-project references (`pathrefs`), files of a git revision (`gitrevision`) and the JSON Schema of the protocol (`protocolschema`, `schema`). Published as its own Go module (`packages/plugin-sdk/vX.Y.Z` tags) |
| `packages/eslint-config` | `@monosmith/eslint-config`, the shared ESLint config with the vertical-slice rules (an npm package) |
| `packages/jest-preset` | `@monosmith/jest-preset`, the Jest preset (values, TypeScript-aware resolver, React asset transform) that `smith convert` adds in place of Nx's Jest plugins (an npm package) |
| `apps/vscode` | the VS Code extension, a client of `smith serve` ([VS Code architecture](vscode-architecture.md)) |
| `docs/` | the user documentation, these notes, and the research the project started from (`docs/architecture/research/`) |
| `install.sh`, `install.ps1` | install the newest `smith@` GitHub Release |

## The core

`apps/smith` is organised by vertical slices: one Go package per outcome, its
exported identifiers as its API. The slices sit in three zones
([ADR 0100](decisions/0100-apps-keep-their-slices-in-features-integrations-and-shared.md)):
`features/` for outcomes, `integrations/` for one external system each (`githubrelease`,
`gitclient`, `pypiwheels`, `nugettool`, `rubygems`, `smithreleases` and others) and `shared/` for
building blocks with no business knowledge (`semver`, `statuspaint` and others). `shared` and
`integrations` never import a feature. `commandline` assembles the commands from
each slice's handler; most commands start by opening a `session`.

| Slice | Owns |
|---|---|
| `workspace` | finding the root and loading `smith.toml` (TOML, every setting optional); task overrides, each recorded with its source for `smith explain` |
| `session` | opening a workspace for a command: root, config, plugins started, project graph built; plugins shut down at the end |
| `pluginhost` | starting plugins and routing requests to them; built-in plugins, the plugin search path, stacks and their validation |
| `projectgraph` | the project graph: projects from the language plugins' `discover`, edges from what each project imports matched to what others export, stacks and conventions applied, `smith.toml` overrides on top; cycle detection and project selection |
| `taskgraph` | expanding the requested tasks into every task they depend on (`build` in the same project, `^build` in every project imported) |
| `taskrun` | running a task graph: dependencies first, cache replay on a hit, otherwise a child process whose whole tree is killed on cancel (Windows included); a failure skips its dependents |
| `taskcache` | the cache key (SHA-256 over a versioned, canonical encoding of command, env, input files, upstream sources, dependency keys, OS/arch, smith and plugin versions, and the toolchain version when the plugin reports one), the local store (`ac/` entries and `cas/` blobs) behind a `Storage` interface, pruning, and what `smith why-miss` compares |
| `cachemaintenance`, `cachecommand` | looking after the local store: pruning it to `[cache] max_size_mb` after a run (a state file keeps the check cheap), measuring it, verifying it, clearing it; and `smith cache status/prune/clear/verify`. Neither touches the remote tier |
| `remotecache` | a remote tier behind the local store (HTTP object store, S3, Azure Blob); every object signed with HMAC-SHA256; a failed check or an unreachable store is a miss |
| `affected` | which projects a change can break: owners of changed files, their dependents, everything when a workspace file changed |
| `release` | conventional commits to versions, in dependency order: stamp manifests, publish through the language plugin, distribute an app's binaries to registries, tag, push, GitHub Release; resumable and previewable (`--dry-run` is the same path) |
| `releaselineage`, `releasepreview`, `releaserehearsal`, `releaseassets` | refusing tags that would give wrong versions; posting the release preview on a pull request; `smith release --rehearse`, which asks every registry read-only questions before a first release; `smith release assets`, which builds an app's release files with its own build command, one runner per platform. `release` also holds the release channels of `[[release.channels]]` and the public API check ([release design](release-design.md)) |
| `npmbinaries`, `pypiwheels`, `nugettool`, `rubygems` | re-packing an app's release archives as npm packages, PyPI wheels, a .NET tool and platform gems, and uploading them |
| `packagemanifests` | Homebrew, Scoop, winget and AUR manifests and a Nix flake, attached to a GitHub Release |
| `githubrelease`, `gitclient` | the only doors to the GitHub Releases API and to git |
| `cipipeline` | generating pipelines and running their phases (`smith ci <phase>`) |
| `nativebuild` | `smith ci native`: projects built on their own OS runner |
| `doctor` | the workspace's health: smith's invariants plus each plugin's checks, with remedies and safe fixes |
| `tui` | the interactive front end of a bare `smith` |
| `scaffold`, `upgrade` | `smith new` and `smith add`; bringing a workspace up to a newer smith |
| `convert`, `convertplan`, `nxworkspace`, `adoption` | converting an Nx (or old-mnci) workspace, and adopting a repository that has no tool yet |
| `convertchoices`, `legacyinventory`, `removalplan`, `fullconversion` | the full level of `smith convert`: the choices (lint, test runner, build, CI), the scan for old tooling nothing uses any more, the removals as doctor fixes asked one group at a time, and the run that applies them |
| `derive`, `derivefile`, `derivelock` | `smith derive`: files written from facts and the project graph; the three ownership modes (whole file, region, keys); and the ownership record `smith.lock` ([ADR 0046](decisions/0046-derived-files-have-an-owner-and-a-record.md), [derived files, facts and siblings](derived-files-facts-and-siblings.md)) |
| `factmerge`, `dialect`, `choiceselect`, `choiceview` | shared facts merged across layers with their origin ([ADR 0042](decisions/0042-plugins-publish-shared-facts-the-core-merges.md)); a new project following its siblings ([ADR 0041](decisions/0041-smith-add-follows-the-dialect-of-sibling-projects.md)); a selection of choices turned into a stack, and `smith choices` ([ADR 0045](decisions/0045-frameworks-tests-and-styles-are-choices-shipped-as-data.md)) |
| `plugindraft` | `smith plugin draft`: the facts of a sample project a language plugin needs ([ADR 0061](decisions/0061-teach-by-example-drafts-the-facts-not-the-plugin.md)) |
| `divergences` | `smith divergences`: overrides, ejected files, drift and differing files, each with why and undo ([ADR 0064](decisions/0064-reasons-and-exceptions-are-data-before-they-are-screens.md)) |
| `copymeasure` | `smith copies`: files that projects keep as exact copies, and what they cost ([ADR 0059](decisions/0059-measure-the-copies-before-removing-them.md)) |
| `sandbox` | `smith try`: a command run in a temporary git worktree, with checks, before it touches the tree ([ADR 0057](decisions/0057-try-a-change-in-a-sandbox-before-it-touches-the-tree.md)) |
| `overridelearn` | what repeated per-project task overrides say about the workspace defaults, reported by `smith doctor` ([ADR 0056](decisions/0056-repeated-overrides-say-what-the-default-should-be.md)) |
| `compose`, `composeview` | `smith compose`: one layered catalogue of everything a project can be made from (languages, frameworks, desktop shells, cloud function hosts, test, lint and style tools), a search over it, the check of the picks, and the plan they end in (the `smith add` line, the files, the tools); `composeview` prints it as JSON or runs the terminal screen `tui/composer` ([ADR 0076](decisions/0076-one-composer-for-the-stack-of-a-project.md)) |
| `toolinstall` | finds the programs a workspace needs, says which are missing and offers ways to install them; plugins declare the tools as data (`protocol.ToolNeed`), the install runs only after a choice ([ADR 0077](decisions/0077-smith-offers-to-install-the-tools-a-stack-needs.md)) |
| `internallink` | `smith install` of a library of the same workspace: tells a workspace library from a registry package, refuses links that cannot work, and has the language plugin write the dependency through the `link` capability ([ADR 0071](decisions/0071-smith-install-links-a-library-of-the-workspace.md)) |
| `adoptmove`, `adoptsplit`, `adoptdecision` | `smith adopt --init`: moving the one project at the repository root into a folder the person chooses ([ADR 0070](decisions/0070-adopt-asks-where-to-move-the-project-at-the-root.md)), splitting what belongs to the workspace from what belongs to the project, per language ([ADR 0090](decisions/0090-adopt-splits-the-workspace-from-the-project.md)), and the choices adopt used to make in silence (line endings, agent files, CI provider, an existing pipeline) |
| `swapchoice` | `smith swap`: changing one choice of an existing project with the choice solver ([ADR 0065](decisions/0065-smith-swap-changes-one-choice-of-a-project.md)) |
| `choiceprompt`, `guardedwrite`, `nearmatch`, `textdiff`, `problem`, `commandargs` | small shared doors for what smith prints and asks: one numbered question in a terminal, writing a file named with `-o` without silent replacement (with the diff of what is lost), the name a person probably meant, a unified diff, the "problem and remedy" form, and checks of positional arguments ([ADR 0072](decisions/0072-smith-presents-every-decision-that-changes-something.md)) |
| `boundaries`, `eject`, `pluginusage`, `pipelinetemplate`, `dockerdescription`, `declarationspecifiers` | `smith boundaries`; `smith eject` (copy a default configuration into the repository); counting the projects a built-in plugin discovers before it is switched off; `smith pipeline` (ready-made pipeline files, written once); `smith docker description`; `smith declaration-specifiers` |
| `bootstrap` | the committed launcher that runs the smith version `[workspace] smith` pins ([ADR 0055](decisions/0055-a-committed-launcher-runs-the-pinned-smith.md)) |
| `shellenv`, `shellcompletion`, `completioncommand` | tab completion on request: the machine port (shells, files, variables, the parent program), a script file smith owns in `<smith home>/completions` plus one guarded, marked line in the profile, which install writes and uninstall removes exactly, and `smith completion` with its one-time offer, whose answer lives in `tui.json` in the smith home. Nothing is written without a shown plan and a yes; a file a package ships or the person wrote is left alone |
| `operation`, `operationplan` | the plan a mutating command prints before it writes, and `smith undo` with `[workspace] commit_operations` ([ADR 0047](decisions/0047-mutating-commands-show-a-plan-and-can-be-undone.md)) |
| `pluginmarket`, `plugininstall`, `pluginpack`, `pluginarchive`, `plugintrust`, `pluginadmit`, `pluginenv` | external plugins: finding one by name in the marketplace index, packing and installing the checksummed archive without running it, remembering and checking trust, and the minimal environment it starts with |
| `agentfiles`, `kindchange`, `lockfilesync`, `lockcarry`, `taskfolding`, `languageserver`, `tauriadd`, `tauriprepare`, `updatenotice` | the agent files a workspace carries (`.claude/agents/smith.md`, `.mcp.json`); `smith kind`; keeping `package-lock.json` in step after smith edits manifests; keeping the versions an imported project's npm lockfile locked; folding repeated task overrides into `[[groups]]`; `smith lsp` for `smith.toml`; `smith tauri`; the quiet note that a newer smith exists |
| `dependencies`, `devservers`, `explain`, `why`, `whymiss`, `report`, `agentdoc`, `graphview`, `stackview`, `configedit`, `clicontract`, `mcpserver`, `slicecheck` | the remaining commands: install/uninstall, `smith dev`, explain, why (file ownership), why-miss, report (the HTML page), agent file (AGENTS.md), graph, stacks, config edits, the `--json` contracts for editors, `smith mcp`, slice checks |
| `engineserver`, `runevents` | `smith serve`: the engine as JSON-RPC on stdio, and the event stream of a run (`--json-events`) |
| `doctorfix`, `corefixes` | applying the fixes doctor's findings carry: folding, questions, diffs, steps |
| `adoptflow`, `turboplan`, `turboworkspace` | the adopt/convert wizard's steps, and converting Turborepo workspaces |
| `recipe`, `recipecatalog`, `recipechoice`, `recipestack`, `recipewizard`, `recipedrift`, `recipereleases` | recipes: reading and resolving them, their choices and stacks, `smith recipe new`, drift checks, recipe releases |
| `sbom`, `linuxpackages`, `pubpackage`, `pubrelease`, `splitrepo` | release outputs: CycloneDX SBOMs, `.deb`/`.rpm`, pub.dev packages, mirroring a package to its own repository |
| `buildoutputs`, `shiplink`, `cachecredentials`, `toolchainpin`, `npm*`, `pypolicy`, `rustpolicy` | smaller pieces: where builds write, the link of what a tool builds in its work folder into the shipped folder (ADR 0092), remote-cache secrets for pipelines, tool version pins, per-ecosystem audit and pack policies |
| `goldenpath` | the end-to-end tests: new workspace, every kind in every language, build, test, release |

## Plugins

Everything language-specific is a plugin: discovery, tasks, scaffolding,
version writing, publishing, CI needs, health checks. The core knows no
language.

A plugin speaks JSON-RPC 2.0, framed like the Language Server Protocol. An
external plugin is a separate process talking over stdio. Built-in plugins ship
inside the `smith` binary and run inside the smith process, over in-memory pipes
with the same protocol (ADR 0103), so they speak exactly the protocol an
external plugin does. A plugin declares its roles in `initialize`, and the host only
calls the methods it advertised.

```mermaid
flowchart LR
  cli["smith command"] --> session
  session --> ws["workspace<br/>smith.toml"]
  session --> host["pluginhost"]
  host -- "JSON-RPC over stdio" --> lang["language plugins<br/>node, go, python, …"]
  host -- "JSON-RPC over stdio" --> tool["toolchain / structure / deploy plugins<br/>eslint, jest, vertical-slices, docker, …"]
  lang -- "discover" --> pgraph["projectgraph"]
  tool -- "contribute" --> pgraph
  ws -- "overrides" --> pgraph
  pgraph --> tasks["taskgraph"] --> run["taskrun"]
  run <--> cache["taskcache<br/>.smith/cache/v1"]
  cache <--> remote["remotecache"]
```

The methods, roles and stacks are described in [plugins.md](../reference/plugins.md) and
[stacks.md](../reference/stacks.md). How plugins are distributed, installed by name and
where they live is decided in [ADR 0038](decisions/0038-a-plugin-is-packed-as-a-checksummed-archive-and-installed-without-running-it.md)
(packed archives), [ADR 0040](decisions/0040-plugins-are-found-by-name-in-a-marketplace-index.md) (the marketplace index) and
[ADR 0036](decisions/0036-external-plugins-are-trusted-and-get-a-minimal-environment.md) (trust and the environment).

## Data flow

### `smith run lint test -p api`

1. `session` loads `smith.toml`, starts the plugins, and asks each language
   plugin to `discover` its projects; toolchain and structure plugins
   `contribute` tasks for the projects whose stack or conventions include
   them; `smith.toml` overrides apply last.
2. `projectgraph` turns imports and exports into edges; `--affected` narrows
   the selection with `affected`.
3. `taskgraph` expands `lint` and `test` into the tasks they depend on.
4. `taskrun` runs them in dependency order, in parallel where it can. For each
   task `taskcache` computes the key: on a hit the outputs are restored and
   the log replayed, on a miss the task runs and a success is stored. A task
   that names files in `ship` has them linked into `dist/<project dir>`
   (`shiplink`) before the store.

### `smith release`

1. `release` reads the conventional commits since each project's last tag and
   plans the versions (a `version(<project>)[x.y.z]` commit forces one); a
   released dependency gives its dependents a patch.
2. In dependency order, for each project: preflight (credentials, clean tree),
   stamp the version into the manifests through the language plugin's
   `version/write`, build, `publish`. For an app with release assets, the
   plugin builds the per-platform archives into `dist/release/<app>`, and the
   app is distributed from them to npm, PyPI, NuGet and RubyGems.
3. Manifests are restored, the tag is created and pushed, and the GitHub
   Release is created with the archives, `checksums.txt` and the package
   manager manifests attached.

Nothing is committed back: the tag is the record of the release. A re-run
after a failure resumes, since what is tagged is done and a version a registry
already has is skipped.

### `smith ci <phase>`

`smith ci generate` collects each plugin's `ci` contribution (toolchains,
setup and audit steps, credentials), builds one provider-neutral model, and
renders it as GitHub Actions, Azure Pipelines, GitLab CI, CircleCI or Bitbucket Pipelines. The YAML stays
thin: each job calls a phase, so a laptop runs what CI runs.

```mermaid
flowchart LR
  setup["ci setup"] --> audit["ci audit"] --> verify["ci verify<br/>lint, typecheck, test, build"]
  verify --> pack["ci pack<br/>dist/drop"]
  verify --> native["ci native<br/>per OS"]
  pack --> release["ci release"]
  native --> release
```

`pack` and `release` run on a push to the release branch only. Steps a team
adds between `smith:slot` markers survive regeneration.

## Where things go

| Path | Holds |
|---|---|
| `dist/<project dir>/` | the build of a project in another language, a VS Code extension's build, and the deploy folders of `smith func package` and `smith run prune`; every other Node project builds into its own `dist/` (ADR 0102, ADR 0116) |
| `dist/drop/` | what `smith ci pack` keeps |
| `dist/release/<app>/` | an app's release archives and the packages made from them |
| `.smith/cache/v1/` | the local cache: `ac/`, `cas/`, `last/` |
| `.smith/plugins/` | plugins installed for this workspace (with `SMITH_PLUGIN_PATH` and `$SMITH_HOME/plugins`) |

## How smith builds and releases itself

The repository was bootstrapped by the old, Nx-based mnci, then converted to
smith. Since then smith runs its own CI: `.github/workflows/ci.yml` is generated
by `smith ci generate`, and `golden-path.yml` (written by hand) runs the unit
tests on every pull request and the end-to-end suites once a day, on Linux,
macOS and Windows. A merge to `main`
releases: the `smith` app as `smith@<version>` (archives for six platforms on the GitHub
Release, with signed checksums), the launchers on npm, PyPI and NuGet
(`packages/launcher-*`, ADR 0101) and the plugin SDK as `packages/plugin-sdk/v<version>`.
