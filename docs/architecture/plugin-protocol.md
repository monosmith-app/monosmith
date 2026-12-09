# The plugin protocol: roles, handshake, capabilities and contributions

Everything that depends on a language, a tool or a registry in smith is a plugin: a program
that answers JSON-RPC requests on its standard input and output. An external plugin is a separate
process; a built-in plugin is served inside the smith process over in-memory pipes, with the same
protocol (ADR 0103). This page is the architecture of
that protocol: how a plugin is started and identified, what it declares in the handshake, which
methods exist and who calls them, how several plugins are merged into one project, and what
happens when something goes wrong. It is a map of `packages/plugin-sdk/protocol` and
`apps/smith/features/pluginhost`, not a guide to writing a plugin.

Audience: contributors to smith and authors who want to understand why the protocol looks as it
does. To write a plugin, start with [Writing a plugin](../guides/writing-a-plugin.md); for the field
by field reference see [Plugins](../reference/plugins.md). [The plugin system](plugin-system.md)
is the longer, discursive version of the same design.

## Context

```mermaid
flowchart LR
  subgraph smith["smith process"]
    session["session.Open"] --> pluginhost["pluginhost.Start"]
    pluginhost --> hostclient["packages/plugin-sdk/host<br/>Client (one per plugin)"]
    projectgraph["projectgraph.Discover"] --> hostclient
    release["release"] --> hostclient
    cipipeline["cipipeline.Collect"] --> hostclient
    doctor["doctor"] --> hostclient
  end
  hostclient <-->|"stdin/stdout<br/>Content-Length framing"| builtin["built-in plugin<br/>served in the smith process<br/>(in-memory pipes)"]
  hostclient <-->|"stdin/stdout"| external["external plugin<br/>plugin.json command"]
  builtin -.->|"packages/plugin-sdk/serve"| sdk["serve.Main loop"]
  external -.->|"any language"| sdk2["its own loop"]
```

The decision to use out-of-process plugins over a pipe is [ADR 0002](decisions/0002-out-of-process-plugins.md);
the Why-not list at the end of [the plugin system](plugin-system.md#why-not-) records the alternatives
that were considered (shared libraries, WASM, gRPC). Where the decision log is silent the reasons
given there are the design notes' own.

## Transport and framing

| Aspect | Value | Source |
|---|---|---|
| Messages | JSON-RPC 2.0 requests, responses and notifications | `protocol/message_contract.go` |
| Framing | `Content-Length: N`, a blank line, N bytes of JSON, as the Language Server Protocol frames | `transport/stream_client.go` |
| Largest message | 64 MiB (`MaxMessageSize = 64 << 20`); a larger header closes the stream | `transport` |
| Channel | the child's stdin and stdout; stderr is forwarded to the user's terminal, so a plugin logs there | `host.Options.Stderr` |
| Error codes | the JSON-RPC ones, plus `-32000` (`CodePluginFailure`) for a failure the user must act on and `-32800` (`CodeRequestCancelled`) for a request stopped by `cancel` | `protocol` |
| Requests in flight | at most the `concurrency` the plugin declared in `initialize` (absent: 1, one request at a time); responses may come in any order, matched by `id` | `protocol/initialize_contract.go`, `protocol/concurrency_policy.go` |
| Cancel | the notification `cancel` `{id}`, sent only to a plugin that advertised the `cancel` capability ([ADR 0037](decisions/0037-cancel-and-concurrency-in-the-plugin-protocol.md)) | `protocol/cancel_contract.go` |
| Version | one integer, `protocol.Version = 1`; additive changes use capabilities, a breaking change raises it | `protocol/message_contract.go` |

The client never has more calls in flight to one plugin than the plugin declared, so a plugin that
declares nothing is called one request at a time and the next call waits for the answer to the previous
one; calls to different plugins run in parallel. The default call timeout is two minutes (`host.DefaultTimeout`); `initialize` is given 30 seconds;
the core passes its own timeout on some calls (`ci` and `version/write` one minute), and longer ones
for `generate` and `publish`, which run toolchains. When a call runs out of time, or its context ends
(Ctrl+C, a cancelled command), the host stops waiting: a plugin that advertised `cancel` is sent the
notification and has five seconds to answer, with its result or `-32800`; one that cannot be asked is
killed at once on a timeout and after the same five seconds on a cancel. A plugin that does not answer
in time is killed, because its stream can no longer be trusted, and so are the other calls in flight to
it. At the end of a command `shutdown` is sent and the process is killed if it does not exit within five
seconds. [Cancel and concurrency](#cancel-and-concurrency) has the whole rule.

## The schema is the contract

The Go types in `packages/plugin-sdk/protocol` are the source of truth of the protocol, and a JSON
Schema (draft 2020-12) generated from them,
[`packages/plugin-sdk/schema/protocol.schema.json`](../../packages/plugin-sdk/schema/protocol.schema.json),
is the contract for every other language. It has one definition per message (a member is required
when its Go field has no `omitempty`; the doc comments are the descriptions), and next to the
definitions `x-methods` (each of the 21 methods with its params, its result and the capability it needs,
`null` for `initialize` and `shutdown`, and `notification: true` with no result for `cancel`), `x-errorCodes`, `x-roles` (with each role's cardinality and the
kinds that default to it), `x-protocolVersion` and `x-transport` (the framing and the largest message).

| Step | Where | Fails when |
|---|---|---|
| reflect over the types and read the package's source for comments and enumerations | `packages/plugin-sdk/protocolschema`, run by `go run ./schemagen` (`smith run schema -p plugin-sdk`) | the protocol has a method, an error code or a capability that `protocolschema`'s tables do not describe |
| compare the committed file with what the generator writes | the Go test `TestCommittedSchemaIsCurrent` | someone changed `protocol` and not the schema |
| generate each SDK's types from the schema | the TypeScript SDK: `packages/plugin-sdk-ts/tools/generate-protocol` (`smith run generate -p plugin-sdk-ts`); the Python SDK: `packages/plugin-sdk-py/tools/generate_protocol` (`smith run generate -p plugin-sdk-py`); the C# SDK: `packages/plugin-sdk-dotnet/Generator` (`smith run generate -p plugin-sdk-dotnet`) | its test finds the generated files stale; another test finds a method the SDK cannot serve |
| check that the SDKs agree on the wire | `packages/plugin-sdk-ts/integration` (a TypeScript and a Go plugin) `packages/plugin-sdk-py/tests/integration` (a Go, a TypeScript and a Python plugin) and `packages/plugin-sdk-dotnet/tests/Integration` (those and a C# plugin): the same logic answers the same requests with the same bytes, compared by response id where requests run together | an SDK writes members in another order, leaves out different zero values, or escapes differently |

Three things about the wire that the schema cannot say, and that a new SDK must do (the Go SDK does
them and the host relies on them):

- A required array or object that is empty in Go is written as `null` when the Go value is nil, so a
  receiver treats `null` as empty.
- Optional members follow `omitempty`: a zero value (`""`, `0`, `false`, an empty array or map) and a
  nil pointer are left out, a struct is not, and a required member is always written, `false` included.
- Maps are written with their keys sorted, and Go escapes `<`, `>` and `&` in strings; both are only
  needed to make the bytes of two SDKs equal.

## Who is started, and how

`pluginhost.Start` (`apps/smith/features/pluginhost/start_plugins_use_case.go`) builds a list of launches
and starts them in parallel, each with the workspace root in `initialize`. An external plugin's
process also gets `SMITH_PLUGIN=1` in its environment:

| Plugin | Command | Notes |
|---|---|---|
| a built-in language plugin in `Builtins` (`node`, `go`, `python`, `rust`, `dotnet`, `ruby`, `php`, `cpp`, `dart`, `jvm`, `bicep`, `lua`, `applescript`, `vba`, `swift`, `objc`, `bundle`, `recipe`) | served inside the smith process over in-memory pipes (`smith plugin serve <name>` serves it as a process for `smith plugin check` and tests) | all of them unless `[plugins] enabled` lists some; skipped when `[plugins.external.<name>]` replaces it |
| a built-in addon in `BuiltinAddons` (`vertical-slices`, `eslint`, `jest`, `vitest`, `playwright`, `typescript`, `vite`, `angular`, `astro`, `vscode`, `tauri`, `go-smith-plugin`, `docker`, and one for each architecture beyond vertical slices) | the same | always started unless replaced |
| an external plugin, `[plugins.external.<name>]` | the `command` of the `plugin.json` found on the search path, or the command in `smith.toml` | the name it answers to and its version are checked (`checkExternal`) |

The search path (`pluginhost.SearchPath`) is the workspace's `.smith/plugins`, each directory of
`SMITH_PLUGIN_PATH`, then `$SMITH_HOME/plugins` (`SMITH_HOME` defaults to `~/.smith`); the first
directory holding `<name>/plugin.json` wins. `plugin.json` has `name`, `version`, `description` and
`command`; `./` paths are relative to the plugin directory and `{os}`, `{arch}`, `{exe}` are
filled in (`plugin_manifest_contract.go`). A plugin that fails to start stops the command, naming it.

Built-in plugins use the same protocol on purpose: they are its first users, and an external plugin
can replace one by name without the core noticing. A plugin is packed as a checksummed archive and installed by path, URL or name
([ADR 0038](decisions/0038-a-plugin-is-packed-as-a-checksummed-archive-and-installed-without-running-it.md),
[ADR 0040](decisions/0040-plugins-are-found-by-name-in-a-marketplace-index.md)); an external plugin starts only
once the user trusts it, and gets a minimal environment ([ADR 0036](decisions/0036-external-plugins-are-trusted-and-get-a-minimal-environment.md)).

## The handshake

The host sends `initialize` first (`InitializeParams`): the protocol versions it speaks, its name
and version, and the absolute workspace root. The plugin answers `InitializeResult`:

| Field | Meaning |
|---|---|
| `protocolVersion` | the version the plugin picked from the host's list; one the host does not speak ends the connection |
| `plugin` | name and version; the version enters every cache key of the projects it shapes |
| `kind` | `language` or `convention`. It only sets the default roles |
| `capabilities` | the optional methods the plugin implements (below) |
| `languages` | values of `--lang` that reach this plugin |
| `manifests` | file names or patterns (`package.json`, `*.csproj`) that may make a directory a project of this plugin |
| `sources` | patterns of source file names (`*.ts`, `*.py`, `*.cs`) the plugin recognises in a folder without its manifest, so smith can offer one ([ADR 0108](decisions/0108-smith-offers-a-manifest-for-a-source-without-one.md)) |
| `ignores` | gitignore patterns, relative to a project folder, of what the language's tools write into it (`bin/`, `obj/`, `node_modules/`). `smith import` makes sure git ignores them in the folder of the imported project |
| `roles` | the levels the plugin can be chosen for; empty means `DefaultRoles(kind)` |
| `provides` | slots: task names the plugin owns (`test`, `lint`) |
| `requires`, `conflicts` | plugins that must or must not share a project |
| `stacks` | ready-made stacks the plugin publishes |
| `kinds` | the project kinds `generate` can scaffold (`app`, `lib`, `package`); absent or empty means all three ([ADR 0039](decisions/0039-a-plugin-declares-the-project-kinds-it-scaffolds.md)) |
| `choices` | the options on an axis (framework, test, style) the plugin owns; `Stack.choices` makes a stack a saved selection, and `generate` is given the full list as `choices` ([ADR 0045](decisions/0045-frameworks-tests-and-styles-are-choices-shipped-as-data.md)) |
| `tools` | the programs the plugin needs on the machine, each with how to detect it and how each package manager gets it (`smith tools`, [ADR 0077](decisions/0077-smith-offers-to-install-the-tools-a-stack-needs.md)) |
| `follows` | the project shape keys `generate` applies when it is given `shape`; `discover` reports `shape`, the dialect of each project ([ADR 0041](decisions/0041-smith-add-follows-the-dialect-of-sibling-projects.md)) |
| `concurrency` | how many requests the plugin can work on at once: absent or `0` is 1, `N` is N, `-1` leaves the number to the host (which keeps 32 in flight) |

### Capabilities

The host calls a method only if the plugin advertised it; an unadvertised method means "nothing to
say here", not an error. The Go SDK derives the flags from the interfaces a plugin implements
(`packages/plugin-sdk/serve/plugin_contract.go`), and the TypeScript and Python SDKs from the members of the plugin
object, and the C# SDK from the interfaces the class implements. A plugin without an SDK sets the booleans by hand. The schema's methods table (below) says
which capability each method needs.

| Capability flag | Methods | Go interface | Called by |
|---|---|---|---|
| `discover` | `discover` | `Discoverer` | `projectgraph.Discover`, every session |
| `contribute` | `contribute` | `Contributor` | `projectgraph`, for stacks and conventions |
| `generate` | `generate` | `Generator` | `smith new`, `smith add` |
| `remove` | `remove` | `Remover` | `smith remove` |
| `changeKind` | `project/kind` | `KindChanger` | `smith kind` |
| `components` | `sbom/components` | `ComponentLister` | `release`, for the SBOM it attaches |
| `derive` | `derive` | `Deriver` | `smith derive`, `smith doctor`, `smith ci verify` (when `[derive] enabled`) |
| `apiSurface` | `api/surface` | `APISurfaceReader` | `release`, for the version check against the public API (optional) |
| `packs` | (none: it changes `publish`) | `PackPublisher` | `release`, for a package with `registry = "github-release"`: with `PublishParams.packDir` set, `publish` writes the package file (npm tarball, wheel and sdist, `.nupkg`, `.gem`, `.crate`), returns it in `assets` and publishes nowhere. The host never calls `publish` with the setting on a plugin without it. The built-in Node, Python, .NET, Ruby and Rust plugins declare it |
| `channels` | (none: it changes `publish`) | `ChannelPublisher` | `release`, to publish a package of a release channel: under `PublishParams.tag` without moving the stable pointer (npm's `latest`), or with no tag when the registry orders a prerelease below the release (PyPI, NuGet). The built-in Node, Python and .NET plugins declare it through the Go SDK; the TypeScript, Python and C# SDKs have no way to yet |
| `manifestOnly` | (none: it changes `generate`) | `ManifestWriter` | `smith import` and `smith adopt --init`, for a folder of sources without a manifest: with `GenerateParams.manifestOnly` set, `generate` writes only the manifest and its configuration from the plugin's templates into the folder that exists, never a starter file. The host never sends it to a plugin without the capability. The built-in Node, typescript, Python and .NET plugins declare it ([ADR 0108](decisions/0108-smith-offers-a-manifest-for-a-source-without-one.md)) |
| `declared` | (none: it changes `discover`) | `DeclaredDescriber` | `projectgraph.Discover`, to describe the projects `smith.toml` declares for the plugin's language (`DiscoverParams.declared`): folders with no manifest of their own. A plugin without it finds a project by its manifest only, and the host refuses a declaration for its language with a message that says so |
| `version` | `version/write` | `Versioner` | `release` |
| `publish` | `publish` | `Publisher` | `release` (registry or release archives; deploy plugins too) |
| `published` | `published` | `RegistryReader` | release lineage checks, doctor |
| `ci` | `ci` | `CIContributor` | `cipipeline.Collect`, release preflight |
| `doctor` | `doctor` | `DoctorContributor` | `smith doctor` |
| `dependencies` | `dependencies/install`, `dependencies/uninstall` | `DependencyManager` | `smith install`, `uninstall` |
| `link` | `dependencies/link`, `dependencies/unlink` | `Linker` | `smith install -p <project> <library>`, `smith uninstall` (`internallink`); a plugin without it is refused with one sentence that names the manifest to edit by hand |
| `repair` | `dependencies/repair` | `DependencyRepairer` | `smith deps repair`, the Deps tab (`depsrepair`): the plugin answers one plan per repair kind and never deletes; the host checks the paths, deletes links as links, runs, installs ([ADR 0093](decisions/0093-plugins-describe-dependency-repairs-and-smith-carries-them-out.md)) |
| `join` | `workspace/join` | `WorkspaceJoiner` | `smith doctor`, for the check "<folder> is joined to its language's workspace" and its fix; `smith import` ([ADR 0105](decisions/0105-a-plugin-joins-a-project-to-its-language-workspace.md)) |
| `standard` | `project/standard` | `Standardizer` | `smith standardize` only ([ADR 0115](decisions/0115-smith-standardize-applies-the-stacks-scaffold-as-an-opinionated-standard.md)) |
| `declarations` | `dependencies/declared`, `dependencies/rewrite` | `DeclarationEditor` | `smith sync`, `smith up --align` |
| `latest` | `dependencies/latest` | `LatestReader` | `smith up` |
| `cancel` | `cancel` (a notification) | `Cancellable` | the host, when a call's context ends or its time runs out |

`initialize` and `shutdown` are always available.

## Roles, levels and slots

A role is a level at which a plugin can take part in a project (`protocol/plugin_role_enum.go`):

| Role | Question it answers | Cardinality in a project |
|---|---|---|
| `language` | what is here, what does it import, how is it versioned and published | exactly one |
| `scaffold` | what files does a new project start with | at most one |
| `toolchain` | how are lint, test, build and typecheck run | one plugin per slot (task name) |
| `structure` | how must the source be laid out | any number, additive |
| `deploy` | what is built and shipped from it | any number, additive |

`pluginhost.ValidateMembers` (`stack_validator.go`) checks every stack and recipe: each plugin plays
only a role it declared and applies to the project's language, two toolchains may not provide the
same slot, every `requires` is met, no two plugins `conflict`. A stack is a named list of plugins a
project uses; a recipe is data that chooses stacks by answers ([ADR 0021](decisions/0021-plugin-roles-and-per-project-stacks.md),
[ADR 0023](decisions/0023-recipes-with-levels-and-slots.md)).

## The methods at a glance

All payload types live in `packages/plugin-sdk/protocol`.

| Method | Request | Response | Contribution to the whole |
|---|---|---|---|
| `discover` | `DiscoverParams{manifests, declared, settings}` (paths whose base name matches; the projects `smith.toml` declares for the plugin's language: a name, a root and a kind, sent to a plugin with the `declared` capability; the plugin's own `[projects.<name>.settings.<plugin>]` tables by project name, such as the Go build tags) | `DiscoverResult{projects}` | one `Project` per manifest the plugin owns: name, root, language, kind, exports, imports, version, tasks, tags, stack, settings |
| `contribute` | `ContributeParams{projects}` | `ContributeResult{projects: name -> Contribution}` | `Contribution{tasks, replace, dependsOn, release, facts}`: add tasks, replace tasks, append dependencies, default the project's release-from-a-command settings (`build`, `assets`, `platforms`, `assetName`, `checksums`) that its `[projects.<name>.release]` table leaves out, publish default [shared facts](#shared-facts) |
| `generate` | `GenerateParams{kind, name, directory, workspace, stack, settings, facts}` | `GenerateResult{files, notes}` | writes a new project's files |
| `remove` | `RemoveParams` | `RemoveResult` | cleans traces outside the project directory |
| `project/kind` | `ChangeKindParams` | `ChangeKindResult` | the edits that make a project another kind: its manifest and the references to its directory |
| `derive` | `DeriveParams{projects, graph, owned}` | `DeriveResult{files, diverging}` (`DerivedFile{project, path, mode, renderer, version, content, comment, format, table, keys}`; `DivergentFile{project, path, renderer, detail}` for a file left alone because it differs from its siblings) | the content of the files the plugin derives from facts and the project graph, as a whole file, a region between markers or owned keys; the plugin writes nothing, the host keeps `smith.lock` and decides ([ADR 0046](decisions/0046-derived-files-have-an-owner-and-a-record.md)) |
| `sbom/components` | `ComponentsParams{project}` | `ComponentsResult{components, source, purl}` (`components` are `Component{name, version, purl}`) | the dependencies the project ships, read from its lockfile where the ecosystem has one and from its manifest otherwise, as package URLs; `purl` is the project's own, without a version. An empty list is an answer |
| `api/surface` | `APISurfaceParams{project, ref}` | `APISurfaceResult{names, unreadable}` | the names the project exports at a git revision (empty `ref` = working tree), sorted; a name of a subpath entry is prefixed `./sub:`. `unreadable` says why no list exists, and the host then skips the project. The host compares two lists and reads no meaning from the names |
| `version/write` | `VersionParams{project, version, dependencies, dryRun}` | `VersionResult{files}` | stamps the manifests; the release restores them. Asked of the project's language plugin and of every other plugin that serves the project and advertises `version` (a convention such as `tauri`, for the files it keeps a version in) |
| `publish` | `PublishParams{project, version, dryRun, assets, platform, tagged, commit, branch, tag, packDir}` (`tag` is the release channel's name, sent only to a plugin with `channels`; `packDir` asks for the package file only, sent only to a plugin with `packs`) | `PublishResult{published, skipped, registry, assets, assetPlatforms, binary, images}` | uploads; for an app builds release archives (`AssetSpec`); for a deploy plugin reports pushed images |
| `published` | `PublishedParams{project}` | `PublishedResult{version, registry, unreachable, detail}` | what the registry already has |
| `ci` | `CIParams{projects, audit}` | `CIResult{toolchains, authenticate, setup, audit, postRelease, credentials, permissions, stores}` | see [CI generation](ci-generation.md) |
| `doctor` | `DoctorParams{projects}` | `DoctorResult{findings}` | `Finding{check, ok, detail, remedy, warning, fix}`; a `Fix` has `files`, `steps`, `choices`, `safe` |
| `dependencies/install`, `uninstall` | `InstallParams`, `UninstallParams` | `DependencyResult` | adds or removes packages in one project |
| `dependencies/link`, `unlink` | `LinkParams{project, library, quiet, plan, spec}`, `UnlinkParams{project, library}` | `LinkResult{files, notes, manifest, line, options}`, `DependencyResult` | makes a project depend on a library of the same workspace in the ecosystem's own form, and takes it out; `plan` writes nothing and answers what would be written, with the range `options` ([ADR 0071](decisions/0071-smith-install-links-a-library-of-the-workspace.md)) |
| `project/standard` | `StandardParams{projects, choices}` | `StandardResult{files, scripts, configs, devDependencies}` | `StandardFileContent{project, path, mode, content, format, table, keys, recordable, reason}`; `StandardScripts{project, path, scripts}` sets the standard scripts of a manifest and keeps the others; `StandardConfigs{project, patterns}` names the config files of the project's language, so the host removes one the standard has not; `StandardDependencies{project, path, packages}` are packages the standard's tools need in a manifest's `devDependencies`, and the host adds each one the manifest lacks; `recordable` (`compilerOptions.paths`) are the keys the project keeps: a whole file (`file`, the host keeps the one it replaces as `<path>.pre-smith`) or whole values of top-level keys of a JSON or TOML file (`keys`, raw JSON that keeps its order); `project` is empty for a workspace file; the plugin writes and compares nothing ([ADR 0110](decisions/0110-a-plugin-gives-the-standard-configuration-of-a-converted-project.md), [ADR 0115](decisions/0115-smith-standardize-applies-the-stacks-scaffold-as-an-opinionated-standard.md)) |
| `workspace/join` | `JoinParams{projects}` | `JoinResult{projects}` | `JoinState{project, joined, workspace, problem, fix}` for each project the language's workspace (npm workspaces, uv members, a .NET solution) is about; a project left out is joined; the plugin writes nothing, the host applies `fix` ([ADR 0105](decisions/0105-a-plugin-joins-a-project-to-its-language-workspace.md)) |
| `dependencies/repair` | `RepairParams{projects}` | `RepairResult{plans}` | `RepairPlan{kind, summary, delete, commands, install, machineWide, changesVersions, notes}`; kinds `prune`, `reinstall`, `lockfile`, `cache`; delete paths are workspace-relative with forward slashes |
| `dependencies/declared`, `rewrite` | `DeclaredParams`, `RewriteParams` | `DeclaredResult`, `DependencyResult` | reads and edits declared specs |
| `dependencies/latest` | `LatestParams` | `LatestResult{latest, unreachable, tools}` (`tools` are `ToolPin`s) | newest releases and pinned tools |
| `cancel` | `CancelParams{id}`, a notification | none | stops the in-flight request with that id |

### Tasks

A `Task` (`project_contract.go`) is a command plus what the cache needs: `command` (argv, no shell),
`cwd`, `env`, `inputs`, `outputs`, `ship` (files in a tool's work folder that the host links into
the project's shipped folder after the task, ADR 0092), `release` (the `command` and `ship` that
`--release` runs instead, ADR 0092), `fix` (a lint task's fix: the `command` that `smith lint --fix`
runs in place of the lint, an optional `probe` and a `count` format; nil when the tool has no fix mode), `dependsOn`, `cache`, `description`, and two flags for the
runner: `verify` (run it in `smith ci verify` besides lint, typecheck, test and build) and `serve`,
`serveUrl`, `serveTimeout` (start an app for an end-to-end task). Plugins never talk to the cache;
they have to be honest and deterministic in what they put in a task. The key is described in
[the cache page](cache.md).

### Doctor fixes

A fix is data, not code: whole new file contents (`FileEdit`, so the host can show a diff), ordered
`steps` (argv, no shell) and `choices` (questions whose options are fixes). The host applies it, which
is why a plugin in any language only describes the change
([ADR 0033](decisions/0033-doctor-fixes-with-steps-and-choices.md)).

## Assembling a project

```mermaid
sequenceDiagram
  participant S as session
  participant H as pluginhost
  participant L as language plugin
  participant G as projectgraph
  participant T as toolchain, structure, deploy plugins
  participant C as convention plugins
  participant W as smith.toml
  S->>H: Start(config)
  H->>L: initialize
  L-->>H: kind, capabilities, manifests, roles
  H->>T: initialize
  H->>C: initialize
  S->>G: Discover(files)
  G->>L: discover(matching manifests)
  L-->>G: Project{exports, imports, tasks}
  G->>G: edges: import equals or is under an export
  G->>T: contribute(projects whose stack names you)
  T-->>G: Contribution{tasks, replace, dependsOn}
  G->>C: contribute(projects you apply to)
  C-->>G: Contribution
  W-->>G: ApplyOverrides (task fields, tags, kinds)
  G->>G: cycles, order, selection
```

The merge rule for a task field is: language plugin, then the stack's plugins in order, then
conventions, then `[tasks.<name>]`, then `[projects.<p>.tasks.<name>]`; later wins, and each merge
records its source for `smith explain`. The code is `projectgraph.Discover` and
`projectgraph.ApplyOverrides` (`task_overrides_mapper.go`). Plugins never call or read each other:
what they share goes through the project (`exports`, `imports`, `tags`, `settings`) and through task
names. The result therefore depends on the set of plugins and the stack's order, not on timing.
How the edges are found is the subject of [the project graph page](project-graph.md).

## Shared facts

A fact is a typed value under a namespaced key (`module.aliases`, `source.roots`). It is how
several tools agree on one value without calling each other
([ADR 0042](decisions/0042-plugins-publish-shared-facts-the-core-merges.md)). The change is
additive; the protocol version stays 1.

| Where | Field | Meaning |
|---|---|---|
| plugin to host | `Contribution.facts` | the plugin's default facts for a project (the lowest scope) |
| host to plugin | `Project.facts` | the merged facts of the project, in every request that carries a project |
| host to plugin | `GenerateParams.facts` | the facts `smith.toml` sets for the project being generated |

Well-known keys, whose value type the protocol checks: `module.aliases` (object of strings),
`source.roots`, `test.patterns`, `build.outputs` (arrays of strings), `runtime.node` (string). A
plugin may publish any other namespaced key with any JSON value.

The core merges the layers per project and key (`apps/smith/features/factmerge`). The narrowest scope that
sets a key wins: `[projects.<name>.facts]`, then `[facts]`, then a recipe, then the plugin defaults.
Two plugin defaults that differ for one key are an error that names both plugins; a `smith.toml`
fact decides it. A plugin never sees who set a fact; an absent key means no one set it and the
plugin uses its own default. `smith explain <project> --facts` shows each value and its source.
How to publish and read facts is in [the plugin author guide](../plugins/creating/shared-facts.md).

## Cancel and concurrency

Two features of the handshake, both additive: the protocol version stays 1, and a plugin that knows
neither is called as it always was ([ADR 0037](decisions/0037-cancel-and-concurrency-in-the-plugin-protocol.md)).

**Concurrency.** The `concurrency` member of the `initialize` result says how many requests the plugin can
work on at once. Absent or `0` is 1: every plugin that says nothing is sent the next request after
the previous is answered, which is what they all did. `N` above 1 allows N; `-1` leaves the number to the
host, which keeps 32 in flight. Any other negative value is invalid, is read as 1, and is reported by
the conformance suite. The host waits for a free place before it sends, so it never exceeds the
declaration; `shutdown` does not wait. Responses may come in any order and are matched by `id`; a
plugin starts requests in the order they arrive. The Go `serve.Serve` runs them on a bounded pool
of that many workers, keeps up to 1024 more waiting, and refuses with `-32600` an id that is already
in flight and a host that sends more than the queue holds.

**Cancel.** The host sends the notification `cancel` with the id of an in-flight request to a plugin that
advertised the `cancel` capability, and only to one. The plugin stops that request's work and answers
the request with its result, if it had finished, or with the error `-32800`. An unknown or answered
id is ignored, and a request that had not started is answered `-32800` without running. When a
cancelled request fails with any error, the SDKs answer `-32800` rather than `-32000`. In the Go SDK
the capability comes from implementing `serve.Cancellable` (`WithContext(ctx)`, the plugin as it serves
one request); in the TypeScript SDK from `cancellable: true`, with an `AbortSignal` as the second argument
of every method; in the Python SDK from `cancellable = True`, with a `CancelToken` as the optional second parameter
of a method (the SDK runs requests on a bounded pool of worker threads); in the C# SDK from `Cancellable => true`, with the
`CancellationToken` of every method (requests run on a bounded pool of tasks). `shutdown` is answered after everything read before it, running or waiting, has been answered with its result (only a `cancel` stops a request); the end of the input, the host being gone, cancels what is in flight.

What the host does when it gives up on a call (`host.Client.CallContext`, `PluginSet.CallContext`):

| Event | The plugin advertised `cancel` | The plugin did not |
|---|---|---|
| the context ends (Ctrl+C, a cancelled command) | send `cancel`; wait 5 seconds for the answer; kill the process only if none comes | wait 5 seconds for the answer; then kill the process |
| the call's timeout runs out | the same | kill the process at once |
| the answer comes in time | a result is the call's result; an error is returned, and `errors.Is` sees the context error and the plugin's `-32800` | the same |

Killing the process fails every other call in flight to that plugin. `smith release` and the native
builds pass their context to the plugin calls; the other commands call without one, and a cancelled
command ends them with the process, as before. `taskrun` does not call plugins at all: tasks are
processes smith starts and kills itself.

## Failure modes

| What goes wrong | What the host does |
|---|---|
| plugin missing or failing to start | the command stops, naming the plugin and its command |
| a protocol version the host does not speak | the connection is refused |
| a call exceeds its timeout | a plugin that advertised `cancel` is asked to stop and has five seconds; any other plugin, or one that does not answer, is killed. The call fails; other plugins are unaffected |
| the command is cancelled (Ctrl+C) during a call | the same, with the five seconds for every plugin: it is sent `cancel` if it can be, and killed if it has not answered by then |
| the plugin returns an error | the command stops with the plugin's name and message (`-32000` means act on it) |
| two plugins provide one slot, or conflict | the stack or recipe is refused, naming both |
| an external plugin's name or version differs from `smith.toml` | refused at start-up, with both versions |
| stray output on stdout | the stream is corrupt and the call fails; log to stderr |

## The conformance suite

`packages/plugin-sdk/conformance.Check` starts a plugin as the host would and verifies that it
identifies itself, that its roles match what it implements, that its stacks are complete, that
every advertised method answers a well-formed request, that requests sent together are answered
(one at a time unless it declared a concurrency, and that many at once if it did), that a plugin which
advertised `cancel` stops a cancelled request within a bound and ignores a cancel for a request it
does not know, and, with generation enabled, that the
projects it generates are found again by its own `discover`. Authors call it from their tests;
`smith plugin check <name|path>` runs it against any plugin ([`smith plugin check`](../manual/plugin-check.md)).
The checks and their output are shown in that page.

## Where in the code

| Concern | Path |
|---|---|
| Message types, methods, roles, contracts | `packages/plugin-sdk/protocol` |
| Framing | `packages/plugin-sdk/transport` |
| Host client (spawn, call, timeout, kill) | `packages/plugin-sdk/host` |
| Plugin-side loop and interfaces | `packages/plugin-sdk/serve` |
| Conformance | `packages/plugin-sdk/conformance` |
| The JSON Schema, and what writes it | `packages/plugin-sdk/schema`, `protocolschema`, `schemagen` |
| The TypeScript SDK | `packages/plugin-sdk-ts` |
| The Python SDK | `packages/plugin-sdk-py` |
| The C# SDK | `packages/plugin-sdk-dotnet` |
| Starting, search path, `plugin.json`, stacks | `apps/smith/features/pluginhost` |
| Built-in list | `apps/smith/features/pluginhost/builtin_plugins_config.go`; plugins in `libs/plugin-*` |
| Assembling projects | `apps/smith/features/projectgraph` |

## Decisions

| Decision | Record |
|---|---|
| Plugins are processes speaking JSON-RPC over stdio | [ADR 0002](decisions/0002-out-of-process-plugins.md) |
| Roles and per-project stacks | [ADR 0021](decisions/0021-plugin-roles-and-per-project-stacks.md) |
| Recipes with levels and slots | [ADR 0023](decisions/0023-recipes-with-levels-and-slots.md) |
| Doctor fixes with steps and choices | [ADR 0033](decisions/0033-doctor-fixes-with-steps-and-choices.md) |
| Graph edges from shared schemas | [ADR 0028](decisions/0028-graph-edges-from-shared-schemas.md) |

No record explains the choice of Content-Length framing over newline-delimited JSON; the design
note gives its reasons (no escaping, large payloads) and the decision log does not cite them.
