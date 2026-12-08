# CLI reference

Every `smith` command with its usage line, aliases and a table of its flags, grouped as
`smith --help` groups them. For what a command is for, when to use it, its exit codes, files,
environment variables, worked examples and errors, follow the link to its page in
[the manual](../manual/README.md).

> **Keeping this page current.** The usage line and flag table of each command sit between
> `<!-- smith:begin <command> -->` and `<!-- smith:end <command> -->` markers and are
> generated from `smith commands --json`, as are the fuller tables in the manual. Everything
> else is written by hand. After changing a command, build smith and run, from the repository
> root:
>
> ```sh
> node docs/reference/cli-generate.mjs           # rewrite the blocks
> node docs/reference/cli-generate.mjs --check   # fail if a page is out of date
> ```
>
> **One concept, one flag.** The flags that several commands share (`-p, --project`, `--lang`, `--output`, `--yes`,
> `--no-install`) and the other spellings each accepts are listed in [the flag vocabulary](flag-vocabulary.md).
>
> The script names the binary with `SMITH` (default: `smith` on the PATH) and fails when a
> command has no block, here or in the manual, so a new command cannot be forgotten.
> `smith <command> --help` always has the last word.

## Everywhere

```sh
smith --version
```

```text
smith version 1.62.0
```

| Flag | Meaning |
|---|---|
| `-h`, `--help` | help for `smith` or for any command: `smith <command> --help` |
| `-v`, `--version` | print the version |

- **Workspace.** Almost every command works on the workspace it finds by looking for
  `smith.toml` in the current folder and then in each parent. `SMITH_WORKSPACE_ROOT`
  overrides that. Outside one, `smith` says so and suggests `smith new`.
- **`--json`.** Commands that report something print a stable JSON document with `--json`, for
  editors and scripts. See [Editors](../guides/editors.md).
- **Environment variables** are listed in [configuration](configuration.md#environment-variables).
- **Exit codes.** 0 on success; 1 on any failure (a failed check or task, a refusal, an invalid
  flag).
- **Project selection** (`-p`): a name, a glob over names or directories (`apps/*`),
  `kind:app`, `lang:go`, `tag:x`, and a leading `!` to exclude. Comma-separated or repeated.
- **Bare `smith`** in a terminal opens [the terminal interface](../manual/tui.md); `smith
  completion install` sets up tab completion in your shell after it shows the files and asks
  ([manual](../manual/completion.md)).

## Create

### smith new

[Manual page](../manual/new.md)

<!-- smith:begin new -->
Create a monorepo: configuration, git, CI pipelines and a first commit

Usage: `smith new <name> [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--agent` | add the MonoSmith agent: .claude/agents/smith.md, .mcp.json and .vscode/mcp.json (default) | on |
| `--architecture <architecture>` | the code layout smith checks: vertical-slices, hexagonal, clean, ddd, modular-monolith, mvc, package-by-layer, none (default vertical-slices) | `vertical-slices` |
| `--cache-dir <cache-dir>` | the task cache folder inside the workspace (default .smith/cache) | `.smith/cache` |
| `--cache-max-mb <cache-max-mb>` | the largest the task cache may grow, in MB; 0 for no limit (default 2048) | `2048` |
| `--ci <ci>` | pipelines to generate: github, azure, gitlab, circleci, bitbucket (default github) (repeatable) | `github` |
| `--default-stack <default-stack>` | the stack Node projects get, as node=<stack>: node-jest (default), node-vitest or node-ts (repeatable) | `node=node-jest` |
| `--devcontainer` | add .devcontainer/devcontainer.json and set [ci] devcontainer = true | off |
| `--dir <dir>` | directory to create the workspace in (default ./<name>) | `./<name>` |
| `--dry-run` | show the files smith would create and the first commit, and change nothing | off |
| `--first-commit <first-commit>` | what the first commit holds in a folder that has files and no git repository: smith (only smith's files), all (everything), none (asked when omitted) |  |
| `--github-releases` | create a GitHub Release for every release tag | off |
| `--here` | create the workspace in the current folder, which must be empty; the name defaults to the folder's | off |
| `--include-secrets` | let --first-commit all commit files whose names look like secrets (.env, keys) | off |
| `--json` | with --questions: print them as JSON | off |
| `-l, --lang <lang>` | the main language: node, python, go, jvm, dotnet, rust, or later (default later) (also --language) | later |
| `--module-prefix <module-prefix>` | Go module prefix (default from the origin remote, else example.com/<namespace>) | from the `origin` remote, else `example.com/<name>` |
| `--namespace <namespace>` | the word every language puts before a new project's name, as in acme-core and @acme/core (default the workspace name) | the workspace name |
| `--no-agent` | leave the MonoSmith agent out; smith agent install adds it later | off |
| `--no-commit` | write the files and commit nothing | off |
| `--no-devcontainer` | leave the dev container out (the default); sets [ci] devcontainer = false | off |
| `--questions` | print the questions smith new asks, with their answers, defaults and flags, and change nothing (needs --json) | off |
| `--recipe <recipe>` | the recipe smith add creates projects from: a path relative to smith.toml or an https URL (docs/reference/recipes.md) |  |
| `--recipe-file <recipe-file>` | a recipe file on this machine (one saved by another workspace): copied to recipes/ and used as the recipe; its answers are not asked |  |
| `--release-branch <release-branch>` | the branch releases run from (default main) | `main` |
| `--release-remote <release-remote>` | the git remote that receives release tags (default origin) | `origin` |
| `--save-recipe <save-recipe>` | save the answers as recipes/<name>.recipe.toml in the workspace, to reuse on others (needs a main language) |  |
| `--scope <scope>` | npm scope for packages (default @ and the namespace) | `@<name>` |
| `-y, --yes` | take the default for every question that has no flag, and print each | off |

<!-- smith:end new -->

### smith adopt

[Manual page](../manual/adopt.md)

<!-- smith:begin adopt -->
Bring an existing repository under smith: report what it involves; --init takes the steps (start here)

Usage: `smith adopt [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--agent <agent>` | with --init, add the MonoSmith agent files (and merge .mcp.json), skip them for now, or never (records [agent] enabled = false) |  |
| `--ci <ci>` | with --init, the CI providers to write pipelines for (github, azure, gitlab, circleci, bitbucket), or none (repeatable) |  |
| `--ci-existing <ci-existing>` | with --init, replace a pipeline of yours (kept as <file>.pre-smith) or keep it and write none for that provider |  |
| `--commit` | with --init, commit the change as one operation, so smith undo can revert it | off |
| `--dry-run` | only report (this is the default; the flag makes it explicit) | off |
| `--eslint` | with --init, write the two-line root eslint.config.mjs and add @monosmith/eslint-config to the root devDependencies | off |
| `--eslint-setup <eslint-setup>` | with --init and --move, what happens to the project's own ESLint setup: shared (the shared config replaces it, the old file is kept as .pre-smith) or keep (it stays in the project) |  |
| `--gitattributes <gitattributes>` | with --init, add or skip the .gitattributes that sets `* text=auto eol=lf` (a repository that has one keeps it) |  |
| `--hoist <hoist>` | with --init and --move, development dependencies to move to the workspace package.json without asking (the known tools move anyway) (repeatable) |  |
| `--init` | write smith.toml and the pipelines (nothing is committed unless --commit) | off |
| `--install` | with --init, also run npm install for the Node projects and create the Python .venv | off |
| `--json` | print the report as JSON | off |
| `--level <level>` | how far to go: conservative (keep the build and lint setup) or full (smith's tooling for every project; smith convert's for Nx and Turborepo workspaces) | `conservative` |
| `--manifest <manifest>` | with --init, a root of sources without a manifest: the language whose default manifest smith writes before the move (node, python, dotnet), or none; asked in a terminal |  |
| `--move <move>` | with --init (or --dry-run), the folder to move the project at the repository root into (apps/web); none keeps it where it is |  |
| `--project-config <project-config>` | with --init, what happens to project configuration files that differ from smith's standard (tsconfig.json, a library's package.json entry points): replace (smith's standard, a replaced file kept as <file>.pre-smith) or keep |  |
| `--tags` | create the baseline release tags the report asks for, locally | off |
| `--tooling <tooling>` | with --init, the build and lint tools of the Node projects: smith (smith's build and ESLint config, then the old tools go) or keep, for all, or <project>=smith\|keep for one (repeatable) |  |
| `-y, --yes` | do not ask: a project at the root moves only when --move says where, and every other open choice of --init takes its safe default and prints it | off |

<!-- smith:end adopt -->

### smith import

[Manual page](../manual/import.md)

<!-- smith:begin import -->
Bring an existing project into this workspace, from a git repository or a folder

Usage: `smith import <git-url|folder> [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--as <as>` | the project's kind: app, lib or package (default: what the project looks like, shown in the plan) |  what the project looks like, shown in the plan |
| `--commit` | commit the change as one operation so smith undo can revert it (nothing is committed without it) | off |
| `--dry-run` | show the plan and change nothing | off |
| `--eslint-setup <eslint-setup>` | what happens to a Node project's own ESLint setup: shared (the workspace's replaces it) or keep (default without a terminal) | without a terminal |
| `--history <history>` | keep (every commit, under the folder), squash (one commit) or copy (the files only); default keep for a git source, copy for a plain folder |  |
| `--hoist <hoist>` | development dependencies to move to the workspace without asking (the known tools move anyway) (repeatable) |  |
| `--into <into>` | the project's folder, from the workspace root (default: <kind folder>/<name>, asked in a terminal) |  <kind folder>/<name>, asked in a terminal |
| `--manifest <manifest>` | a source with no manifest: the language whose default stack's manifest smith writes (node, python, dotnet), or none; asked in a terminal |  |
| `--name <name>` | the project's name (default: the name in its manifest) |  the name in its manifest |
| `--outside-files <outside-files>` | with --path, the files the project uses outside its sub-folder (..\LICENSE, a signing key): copy (into the project folder, with the new path in the file that names it) or leave, and Left to do names each (default with --yes) | with --yes |
| `--path <path>` | the sub-folder of the source that holds the project (src/MyLib); a git source keeps the commits of that folder |  |
| `--ref <ref>` | the branch, tag or commit of a git source to import (default: its default branch) |  its default branch |
| `--tooling <tooling>` | a Node project's build and lint tools: smith (smith's build and ESLint config, then the old tools go) or keep (default with --yes) (repeatable) | with --yes |
| `-y, --yes` | do not ask: apply the plan (--as or --into must say where the project goes) | off |

<!-- smith:end import -->

### smith convert

[Manual page](../manual/convert.md)

<!-- smith:begin convert -->
Convert an Nx, Turborepo or mnci workspace to smith (adopt sends you here when it recognises one)

Usage: `smith convert [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--allow-dirty` | convert even with uncommitted changes (not with --level full) | off |
| `--build <build>` | full level: build with smith's stack build (smith) or keep the current build setup (keep) | `smith` |
| `--ci <ci>` | full level: the pipeline smith generates (smith) or keep the current one (keep) | `smith` |
| `--commit` | commit the conversion as one operation when it is done, so smith undo can revert it (nothing is committed without it) | off |
| `--dry-run` | report the plan without changing anything | off |
| `--json` | print the plan as JSON (with --questions, the questions) | off |
| `--level <level>` | how far to go: conservative (keep what works, list the rest) or full (make smith the only tool, deleting the old tooling after asking) | `conservative` |
| `--lint <lint>` | full level: lint with smith's ESLint config (smith) or keep the current setup (keep) | `smith` when the ESLint config imports a shared config smith replaces, else `keep` |
| `--no-install` | do not run npm install afterwards (also --skip-install) | off |
| `--outputs <outputs>` | the outputs to cache for a build task whose declared outputs differ from what its build writes: <project>:<task>=detected (what the build writes, the suggestion) or <project>:<task>=declared (as Nx or Turborepo declared them); repeat it for each task. A terminal asks the ones not given (repeatable) |  |
| `--project-config <project-config>` | what happens to project configuration files that differ from smith's standard (tsconfig.json, a library's package.json entry points): replace (the default: smith's standard, a replaced file kept as <file>.pre-smith) or keep |  |
| `--questions` | print the questions smith convert asks, with their answers, defaults and flags, and change nothing (needs --json) | off |
| `--skip-verify` | full level: install, but do not build, test, lint and run doctor afterwards | off |
| `--strict` | refuse to convert while anything needs manual work or is unsupported | off |
| `--test <test>` | full level: the test runner to keep, jest or vitest (the other's configs and packages go), or keep | the runner the workspace uses, else `keep` |
| `--verbose` | name every project a finding applies to, not just a few | off |
| `-y, --yes` | apply without asking (required without a terminal), and install an Nx workspace's packages first (a terminal asks before changing anything) | off |

<!-- smith:end convert -->

### smith add

[Manual page](../manual/add.md)

<!-- smith:begin add -->
Add a project: an app, an internal lib or a publishable package (to add a dependency, use smith install)

Usage: `smith add <kind> <name> [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--choice <choice>` | answer a choice of the workspace's recipe, name=answer (repeatable); the rest are asked in a terminal (repeatable) |  |
| `--commit` | commit the change as one operation so smith undo can revert it (nothing is committed without it) | off |
| `--commit-anyway` | with --commit, commit even when the check of the new project fails (the files exist, a tool is missing) | off |
| `--default-environment <default-environment>` | a web app: the environment the task build builds, which CI and releases use (default: prd, else the last) |  prd, else the last |
| `--dry-run` | show the plan and change nothing | off |
| `--env-files <env-files>` | a web app: commit the .env.<env> files (commit, default) or only an .env.example (example) |  |
| `--environment-output <environment-output>` | a web app: where the builds go, workspace (dist/apps/<app>/<env>, default) or project (dist/<env> in the app) |  |
| `--environments <environments>` | a web app: the environments it is built for, comma separated (lcl,dev,uat,prd), or none for one build; asked in a terminal, required without one (repeatable) |  |
| `--fresh` | give the project the built-in default of its stack, without following the sibling projects | off |
| `-l, --lang <lang>` | language: node, go, python, rust, dotnet, ruby, php, cpp, dart, jvm, bicep, lua, applescript, vba, swift, objc, bundle, recipe (default: the stack's, or the workspace's only language) (also --language) | the stack's, or the workspace's only language |
| `--like <like>` | copy the build, test, layout and lint of this project instead of what most siblings share; the plan and the output show what was taken |  |
| `--package-name <package-name>` | the name the project is published or imported under (npm package, Cargo crate, Python distribution, last part of the Go module path), checked against the language's rules (default: built from the workspace and the project name) |  built from the workspace and the project name |
| `-s, --stack <stack>` | stack the project is built with, bypassing the workspace's recipe (default: the recipe, else [default_stacks] in smith.toml; smith stacks lists them; none: the language plugin alone) | the recipe, else `[default_stacks]` in `smith.toml` |
| `--verbose` | show the package manager's output as it runs (it is shown only if it fails otherwise) | off |
| `--with <with>` | the choices the project is built from, comma separated: smith choices lists them (react,vitest,bootstrap); an axis left out takes its default (repeatable) |  |
| `-y, --yes` | do not ask for confirmation; without a terminal the change is made only with --yes | off |

<!-- smith:end add -->

### smith remove

[Manual page](../manual/remove.md)

<!-- smith:begin remove -->
Remove a project: its directory, its traces in the workspace, its CI

Usage: `smith remove <project> [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--commit` | commit the change as one operation so smith undo can revert it (nothing is committed without it) | off |
| `--delete` | delete the folder for good, including files git cannot bring back | off |
| `--dry-run` | show what would change; change nothing | off |
| `--force` | remove a project other projects still import | off |
| `--json` | print what changed as JSON | off |
| `--keep-copy` | move the project folder to .smith/removed/<name>-<time>/ instead of deleting it | off |
| `-y, --yes` | do not ask for confirmation | off |

<!-- smith:end remove -->

### smith swap

[Manual page](../manual/swap.md)

<!-- smith:begin swap -->
Change one decision of a project, such as its test runner or linter

Usage: `smith swap <project> <axis> <choice> [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--commit` | commit the change as one operation so smith undo can revert it (nothing is committed without it) | off |
| `--dry-run` | show the plan and change nothing | off |
| `-y, --yes` | do not ask for confirmation; without a terminal the change is made only with --yes | off |

<!-- smith:end swap -->

### smith environments

[Manual page](../manual/environments.md)

<!-- smith:begin environments -->
List, add or remove the environments a web app is built for

Usage: `smith environments <command>`

| Subcommand | Meaning |
|---|---|
| `smith environments add` | Add environments to a web app |
| `smith environments list` | List the environments of the web apps and the task that builds each |
| `smith environments remove` | Remove environments from a web app (its .env files stay) |

No flags.

<!-- smith:end environments -->

### smith kind

[Manual page](../manual/kind.md)

<!-- smith:begin kind -->
Make a project an app, an internal lib or a published package

Usage: `smith kind <project> <kind> [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--allow-dirty` | go ahead although the work tree has uncommitted changes | off |
| `--commit` | commit the change as one operation so smith undo can revert it (nothing is committed without it) | off |
| `--dry-run` | list every file edit and the move; change nothing | off |
| `--force` | go ahead although other projects import it or it was already released | off |
| `--json` | print the plan and what was done as JSON | off |
| `-y, --yes` | do not ask for confirmation; without a terminal the change is made only with --yes | off |

<!-- smith:end kind -->

### smith standardize

[Manual page](../manual/standardize.md)

<!-- smith:begin standardize -->
Bring projects' configuration files to smith's standard, keeping their own options in smith.toml

Usage: `smith standardize [project...] [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--commit` | commit the change as one operation so smith undo can revert it (nothing is committed without it) | off |
| `--commit-anyway` | with --commit, commit even when the check of the new project fails (the files exist, a tool is missing) | off |
| `--dry-run` | show the plan with a diff of every file; write nothing | off |
| `-y, --yes` | do not ask for confirmation; without a terminal the change is made only with --yes | off |

<!-- smith:end standardize -->

### smith tauri

[Manual page](../manual/tauri.md)

<!-- smith:begin tauri -->
Add Tauri to a Node app, or make its icons

Usage: `smith tauri <command>`

| Subcommand | Meaning |
|---|---|
| `smith tauri add` | Make an existing Node app a Tauri desktop app |
| `smith tauri icon` | Make the app's icons from a square PNG |

No flags.

<!-- smith:end tauri -->

### smith config

[Manual page](../manual/config.md)

<!-- smith:begin config -->
Read and change settings of smith.toml

Usage: `smith config <command>`

| Subcommand | Meaning |
|---|---|
| `smith config get` | Print one setting's value as written in smith.toml |
| `smith config list` | List the settings, their values and what they do |
| `smith config set` | Change one setting (a list takes several values, or one comma-separated) |
| `smith config unset` | Remove one setting, so it takes its default |

No flags.

<!-- smith:end config -->

### smith architecture

[Manual page](../manual/architecture.md)

<!-- smith:begin architecture -->
Show the architecture of the workspace, or choose another

Usage: `smith architecture [name] [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--commit` | commit the change as one operation so smith undo can revert it (nothing is committed without it) | off |

<!-- smith:end architecture -->

### smith upgrade

[Manual page](../manual/upgrade.md)

<!-- smith:begin upgrade -->
Bring the workspace up to this smith and its recipes: migrate smith.toml, regenerate the files smith owns

Usage: `smith upgrade [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--check` | change nothing; fail when something would change | off |
| `--commit` | commit the change as one operation so smith undo can revert it (nothing is committed without it) | off |
| `--defaults` | move the workspace to the latest defaults vintage (smith doctor says which it uses) | off |
| `--dry-run` | show the plan, with the change to smith.toml, and change nothing | off |
| `--json` | print the result as JSON | off |
| `-y, --yes` | do not ask for confirmation; without a terminal the change is made only with --yes | off |

<!-- smith:end upgrade -->

## Work

### smith run

[Manual page](../manual/run.md)

<!-- smith:begin run -->
Run tasks on projects, in dependency order, from cache when nothing changed

Usage: `smith run <task>... [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--affected` | only projects affected by changes since --base | off |
| `--bail` | stop starting tasks after the first failure | off |
| `--base <base>` | base branch for --affected (default: the PR target, else the release branch) | the pull request target, else the release branch |
| `--fix` | fix what each linter can fix, without the cache, then report what is left (lint only); a language whose linter has no fix runs its plain lint | off |
| `--json` | print the summary as JSON | off |
| `--json-events` | print the run as JSON lines, one event each (see docs/reference/serve.md), and nothing else | off |
| `--no-cache` | run every task even if a cached result exists | off |
| `--parallel <parallel>` | tasks to run at once (default: CPU count) | the number of CPUs |
| `-p, --project <project>` | projects to run: names, globs, kind:app, lang:go, tag:x, !exclude (also -w, --workspace, --projects) (repeatable) |  |
| `--release` | build the optimised profile (cargo --release, dotnet -c Release, Android release); other tools ignore it | off |
| `--verbose` | show the log of every project, not only the ones that fail | off |

<!-- smith:end run -->

### smith preflight

[Manual page](../manual/preflight.md)

<!-- smith:begin preflight -->
Run the CI gates before you push: audit, verify and the release preview

Usage: `smith preflight [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--no-cache` | run every verify task even if a cached result exists, as a clean CI agent does | off |
| `--setup` | run smith ci setup first, as a clean CI agent does | off |

<!-- smith:end preflight -->

### smith verify

[Manual page](../manual/verify.md)

<!-- smith:begin verify -->
Check the workspace as CI does: boundaries, lint, typecheck, test and build

Usage: `smith verify [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--no-cache` | run every task even if a cached result exists, as a clean CI agent does | off |

<!-- smith:end verify -->

### smith build

[Manual page](../manual/build.md)

<!-- smith:begin build -->
Run the build task (same as `smith run build`)

Usage: `smith build [project]... [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--affected` | only projects affected by changes since --base | off |
| `--bail` | stop starting tasks after the first failure | off |
| `--base <base>` | base branch for --affected (default: the PR target, else the release branch) | the pull request target, else the release branch |
| `--fix` | fix what each linter can fix, without the cache, then report what is left (lint only); a language whose linter has no fix runs its plain lint | off |
| `--json` | print the summary as JSON | off |
| `--json-events` | print the run as JSON lines, one event each (see docs/reference/serve.md), and nothing else | off |
| `--no-cache` | run every task even if a cached result exists | off |
| `--parallel <parallel>` | tasks to run at once (default: CPU count) | the number of CPUs |
| `-p, --project <project>` | projects to run: names, globs, kind:app, lang:go, tag:x, !exclude (also -w, --workspace, --projects) (repeatable) |  |
| `--release` | build the optimised profile (cargo --release, dotnet -c Release, Android release); other tools ignore it | off |
| `--verbose` | show the log of every project, not only the ones that fail | off |

<!-- smith:end build -->

### smith test

[Manual page](../manual/test.md)

<!-- smith:begin test -->
Run the test task (same as `smith run test`)

Usage: `smith test [project]... [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--affected` | only projects affected by changes since --base | off |
| `--bail` | stop starting tasks after the first failure | off |
| `--base <base>` | base branch for --affected (default: the PR target, else the release branch) | the pull request target, else the release branch |
| `--fix` | fix what each linter can fix, without the cache, then report what is left (lint only); a language whose linter has no fix runs its plain lint | off |
| `--json` | print the summary as JSON | off |
| `--json-events` | print the run as JSON lines, one event each (see docs/reference/serve.md), and nothing else | off |
| `--no-cache` | run every task even if a cached result exists | off |
| `--parallel <parallel>` | tasks to run at once (default: CPU count) | the number of CPUs |
| `-p, --project <project>` | projects to run: names, globs, kind:app, lang:go, tag:x, !exclude (also -w, --workspace, --projects) (repeatable) |  |
| `--release` | build the optimised profile (cargo --release, dotnet -c Release, Android release); other tools ignore it | off |
| `--verbose` | show the log of every project, not only the ones that fail | off |

<!-- smith:end test -->

### smith lint

[Manual page](../manual/lint.md)

<!-- smith:begin lint -->
Run the lint task (same as `smith run lint`)

Usage: `smith lint [project]... [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--affected` | only projects affected by changes since --base | off |
| `--bail` | stop starting tasks after the first failure | off |
| `--base <base>` | base branch for --affected (default: the PR target, else the release branch) | the pull request target, else the release branch |
| `--fix` | fix what each linter can fix, without the cache, then report what is left (lint only); a language whose linter has no fix runs its plain lint | off |
| `--json` | print the summary as JSON | off |
| `--json-events` | print the run as JSON lines, one event each (see docs/reference/serve.md), and nothing else | off |
| `--no-cache` | run every task even if a cached result exists | off |
| `--parallel <parallel>` | tasks to run at once (default: CPU count) | the number of CPUs |
| `-p, --project <project>` | projects to run: names, globs, kind:app, lang:go, tag:x, !exclude (also -w, --workspace, --projects) (repeatable) |  |
| `--release` | build the optimised profile (cargo --release, dotnet -c Release, Android release); other tools ignore it | off |
| `--verbose` | show the log of every project, not only the ones that fail | off |

<!-- smith:end lint -->

### smith typecheck

[Manual page](../manual/typecheck.md)

<!-- smith:begin typecheck -->
Run the typecheck task (same as `smith run typecheck`)

Usage: `smith typecheck [project]... [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--affected` | only projects affected by changes since --base | off |
| `--bail` | stop starting tasks after the first failure | off |
| `--base <base>` | base branch for --affected (default: the PR target, else the release branch) | the pull request target, else the release branch |
| `--fix` | fix what each linter can fix, without the cache, then report what is left (lint only); a language whose linter has no fix runs its plain lint | off |
| `--json` | print the summary as JSON | off |
| `--json-events` | print the run as JSON lines, one event each (see docs/reference/serve.md), and nothing else | off |
| `--no-cache` | run every task even if a cached result exists | off |
| `--parallel <parallel>` | tasks to run at once (default: CPU count) | the number of CPUs |
| `-p, --project <project>` | projects to run: names, globs, kind:app, lang:go, tag:x, !exclude (also -w, --workspace, --projects) (repeatable) |  |
| `--release` | build the optimised profile (cargo --release, dotnet -c Release, Android release); other tools ignore it | off |
| `--verbose` | show the log of every project, not only the ones that fail | off |

<!-- smith:end typecheck -->

### smith derive

[Manual page](../manual/derive.md)

<!-- smith:begin derive -->
Write the files that follow from facts and the project graph, and report hand edits

Usage: `smith derive [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--adopt <adopt>` | take the hand edit of this keys-mode file as the new baseline (repeatable) |  |
| `--check` | write nothing; fail when a derived file or the record is out of date | off |
| `--commit` | commit the change as one operation so smith undo can revert it (nothing is committed without it) | off |
| `--dry-run` | show the plan and change nothing | off |
| `--eject <eject>` | own this file: smith stops touching it (repeatable) |  |
| `--explain <explain>` | say who owns this file and why it is in its state (repeatable) |  |
| `--reclaim <reclaim>` | give this ejected or drifted file back to smith: shows the diff, asks, rewrites it and records smith as the owner (repeatable) |  |
| `--replace <replace>` | overwrite this drifted or diverged file with the derived content (repeatable) |  |
| `-y, --yes` | do not ask for confirmation; without a terminal the change is made only with --yes | off |

<!-- smith:end derive -->

### smith undo

[Manual page](../manual/undo.md)

<!-- smith:begin undo -->
Revert the last operation smith committed (add, remove, upgrade, derive, sync)

Usage: `smith undo [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--clean` | also delete the generated folders the project left behind (node_modules, dist), which git ignores | off |
| `--dry-run` | show what would be reverted and change nothing | off |
| `-y, --yes` | do not ask for confirmation | off |

<!-- smith:end undo -->

### smith commit

[Manual page](../manual/commit.md)

<!-- smith:begin commit -->
Commit the changes of an operation as one commit that smith undo can revert

Usage: `smith commit [operation words] [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--all` | commit everything git shows as changed, your own changes included | off |
| `--dry-run` | list the files that would be committed and change nothing | off |
| `--only-operation` | commit only the files the last operation changed; the other changes stay in the work tree | off |
| `-y, --yes` | do not ask for the final confirmation (the choice of files still needs --only-operation or --all) | off |

<!-- smith:end commit -->

### smith eject

[Manual page](../manual/eject.md)

<!-- smith:begin eject -->
Copy smith's default configuration of a tool into the repository, to own and edit it

Usage: `smith eject [tool...] [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--all` | eject every default that applies | off |
| `--dry-run` | show what would be copied and what would be replaced; change nothing | off |
| `--force` | replace a file that exists already (the diff of what is lost is printed first) | off |
| `-y, --yes` | do not ask; without a terminal the files are copied only with --yes | off |

<!-- smith:end eject -->

### smith dev

[Manual page](../manual/dev.md)

<!-- smith:begin dev -->
Start several projects together, such as a frontend and the API it calls

Usage: `smith dev [projects...] [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--all` | start every project that has a start task | off |
| `--dry-run` | print the equivalent smith run command and start nothing | off |

<!-- smith:end dev -->

### smith install

[Manual page](../manual/install.md)

<!-- smith:begin install -->
Add a package to the project you are in (or -p), or with none install everything the workspace declares (up updates, sync aligns versions)

Usage: `smith install [packages...] [flags]`

Alias: `smith i`

| Flag | Meaning | Default |
|---|---|---|
| `--commit` | commit the change as one operation so smith undo can revert it (nothing is committed without it) | off |
| `--dry-run` | show where each package goes and its latest release, and change nothing | off |
| `-p, --project <project>` | target project, by name or directory; repeat it or separate them with commas (also -w, --workspace, --projects) (repeatable) |  |
| `--range <range>` | the version range written for a library of the workspace (for example '*' or '^1.2.0'); without it smith follows the workspace or asks |  |
| `--registry` | install the names from the registry, even when a name is also a project of this workspace | off |
| `-D, --save-dev` | add as a development dependency (npm devDependencies, the Python dev extra, a Go tool) | off |
| `--verbose` | show the package manager's own output and warnings (otherwise warnings fold into one line) | off |
| `-y, --yes` | never ask: accept the defaults, and refuse a name that could be a project or a registry package | off |

<!-- smith:end install -->

### smith uninstall

[Manual page](../manual/uninstall.md)

<!-- smith:begin uninstall -->
Remove packages from a project (the opposite of install)

Usage: `smith uninstall <packages...> [flags]`

Alias: `smith un`

| Flag | Meaning | Default |
|---|---|---|
| `--commit` | commit the change as one operation so smith undo can revert it (nothing is committed without it) | off |
| `-p, --project <project>` | target project, by name or directory; repeat it or separate them with commas (also -w, --workspace, --projects) (repeatable) |  |
| `--registry` | remove the names as registry packages, even when a name is also a project of this workspace | off |
| `-y, --yes` | do not ask; without a terminal the packages are removed only with --yes | off |

<!-- smith:end uninstall -->

### smith sync

[Manual page](../manual/sync.md)

<!-- smith:begin sync -->
Make every project declare a shared dependency at the same version (same as up --align)

Usage: `smith sync [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--check` | report only; fail when declarations disagree | off |
| `--commit` | commit the change as one operation so smith undo can revert it (nothing is committed without it) | off |
| `--dry-run` | show the plan and change nothing | off |
| `--json` | print the report as JSON | off |
| `--major` | also rewrite declarations whose major version differs from the target | off |
| `--no-install` | rewrite the manifests without installing (also --skip-install) | off |
| `--prefer <prefer>` | which version wins when projects disagree: highest, lowest or installed (default: the installed one, else the highest) |  the installed one, else the highest |
| `--to <to>` | the version of one dependency, as <name>=<version> (repeatable) |  |
| `-y, --yes` | write the plan without asking | off |

<!-- smith:end sync -->

### smith up

[Manual page](../manual/up.md)

<!-- smith:begin up -->
Show dependencies with newer releases and update the ones you pick (same as deps up; --align is sync)

Usage: `smith up [packages...] [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--align` | bring dependencies declared at different versions to one (the named ones, or all); with --check, fail when any differ | off |
| `--check` | report only; never prompt, never write | off |
| `--commit` | commit the change as one operation so smith undo can revert it (nothing is committed without it) | off |
| `--dry-run` | show what the update would change (each declaration it rewrites) and write nothing; with --align, the plan | off |
| `--json` | print the updates and tools as JSON; never write | off |
| `--major` | also take major updates (with --yes or named packages), and with --align let a declaration move to another major version | off |
| `--no-install` | rewrite the manifests without installing (also --skip-install) | off |
| `--prefer <prefer>` | with --align: which version wins when projects disagree: highest, lowest or installed (default: the installed one, else the highest) |  the installed one, else the highest |
| `--to <to>` | with --align: the version of one dependency, as <name>=<version> (repeatable) |  |
| `-y, --yes` | take every patch and minor update without prompting; major updates stay out unless --major is given | off |

<!-- smith:end up -->

### smith deps

[Manual page](../manual/deps.md)

<!-- smith:begin deps -->
Group for dependency work across projects; deps up is the same as up

Usage: `smith deps <command>`

| Subcommand | Meaning |
|---|---|
| `smith deps repair` | Repair broken installed dependencies: prune, clean reinstall, rebuild the lockfile or clear the download cache |
| `smith deps up` | Show dependencies with newer releases and update the ones you pick (same as deps up; --align is sync) |

No flags.

<!-- smith:end deps -->

## Ship

### smith ci

[Manual page](../manual/ci.md)

<!-- smith:begin ci -->
Install what a clean checkout needs, run a CI phase, or regenerate the pipelines

Usage: `smith ci <command>`

| Subcommand | Meaning |
|---|---|
| `smith ci assets` | Run the assets phase |
| `smith ci audit` | Run the audit phase |
| `smith ci check` | List what to set up by hand for the pipelines: secrets, and each private registry's permissions |
| `smith ci generate` | Rewrite the CI pipelines from the workspace's projects (--check only reports drift, --dry-run shows a diff) |
| `smith ci native` | Run the native phase |
| `smith ci pack` | Run the pack phase |
| `smith ci release` | Run the release phase |
| `smith ci setup` | Run the setup phase |
| `smith ci verify` | Run the verify phase |

No flags.

<!-- smith:end ci -->

### smith pipeline

[Manual page](../manual/pipeline.md)

<!-- smith:begin pipeline -->
Add a ready-made pipeline: e2e, package-zip, deploy-pages, deploy-azure-function

Usage: `smith pipeline [template] [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--ci <ci>` | github, azure or both (default: the workspace's providers) | the workspace's providers |
| `--dry-run` | show the files that would be written and change nothing | off |
| `--force` | replace a pipeline file that exists | off |
| `-p, --project <project>` | the app a deploy template builds (also -w, --workspace, --projects) |  |
| `-y, --yes` | do not ask; without a terminal the files are written only with --yes | off |

<!-- smith:end pipeline -->

### smith docker

[Manual page](../manual/docker.md)

<!-- smith:begin docker -->
Docker image commands

Usage: `smith docker <command>`

| Subcommand | Meaning |
|---|---|
| `smith docker description` | Set the Docker Hub descriptions of the apps' images |

No flags.

<!-- smith:end docker -->

### smith release

[Manual page](../manual/release.md)

<!-- smith:begin release -->
Version, publish and tag every package with releasable commits

Usage: `smith release <command> [flags]`

| Subcommand | Meaning |
|---|---|
| `smith release assets` | Build a release's files with its build command and upload them to its GitHub Release |
| `smith release pub` | Publish a released app to pub.dev from its GitHub Release (the generated pub workflow runs it) |

| Flag | Meaning | Default |
|---|---|---|
| `--bump <bump>` | release a package with this bump instead of the one its commits ask for: <project>=patch\|minor\|major (repeatable) |  |
| `--comment` | with --dry-run in a pull request build, post the preview on the pull request (GitHub, Azure Repos), updating smith's earlier comment | off |
| `--dry-run` | show what would be released; change nothing | off |
| `--force` | with --bump <project>=<level>: release a package although no commit releases it (the same code under a new version); needs --yes without a terminal | off |
| `--format <format>` | how the result is printed: text, or markdown (what the CI job summary and --comment use) | `text` |
| `--hold <hold>` | do not release this package this time (repeat it, or separate names with commas); a package that releases only because of it is held back too (repeatable) |  |
| `--json` | print the release report as JSON | off |
| `--no-push` | create tags locally only | off |
| `--notes` | also print each release's notes (what its GitHub Release says) | off |
| `--rehearse` | check every registry the release publishes to (it resolves, which credential it expects, that yours is accepted, that the CI identity may publish) with read-only requests; publish nothing | off |
| `--status` | show the release journal: what was published where (dist/release/<project>/journal.json) | off |
| `--verbose` | name every unchanged package | off |
| `-y, --yes` | do not ask for confirmation | off |

<!-- smith:end release -->

## Inspect

### smith projects

[Manual page](../manual/projects.md)

<!-- smith:begin projects -->
List the workspace's projects

Usage: `smith projects [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--json` | print JSON | off |

<!-- smith:end projects -->

### smith graph

[Manual page](../manual/graph.md)

<!-- smith:begin graph -->
Show how projects depend on each other

Usage: `smith graph [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--affected` | keep the projects affected by changes since --base; mark the changed ones | off |
| `--base <base>` | base branch for --affected (default: the PR target, else the release branch) | the pull request target, else the release branch |
| `--blast-radius <blast-radius>` | list everything a change to a project or a file reaches, across languages and through shared schemas; text or json |  |
| `--diff <diff>` | show how the graph changed since a revision (a branch, tag or commit): projects and imports added and removed, kinds and stacks changed; text or json |  |
| `--focus <focus>` | keep these projects and everything connected to them (names, globs, tag:x) (repeatable) |  |
| `--force` | replace the -o file when it exists with other content (the diff is printed) | off |
| `--format <format>` | text, json, dot, html or tui | `text` |
| `-o, --output <output>` | write to a file (also --out) |  |

<!-- smith:end graph -->

### smith affected

[Manual page](../manual/affected.md)

<!-- smith:begin affected -->
List the projects affected by changes since a base branch

Usage: `smith affected [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--base <base>` | base branch (default: the PR target, else the release branch) | the pull request target, else the release branch |
| `--json` | print JSON, with the directories to watch for each app | off |
| `--paths` | print each app and the directories a deployment platform should watch | off |

<!-- smith:end affected -->

### smith explain

[Manual page](../manual/explain.md)

<!-- smith:begin explain -->
Show how a project's tasks resolved, and where each setting came from (why-miss says why one reran)

Usage: `smith explain <project>[:<task>] [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--fact <fact>` | print one shared fact (module.aliases) and where its value came from |  |
| `--facts` | print the project's shared facts and where each value came from | off |
| `--json` | print JSON | off |
| `--recipe` | print only what the project's recipe decided, and where | off |
| `--task <task>` | explain only this task (same as <project>:<task>) |  |

<!-- smith:end explain -->

### smith prompt

[Manual page](../manual/prompt.md)

<!-- smith:begin prompt -->
Print a one-line status for a shell prompt, from the last doctor run

Usage: `smith prompt [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--json` | print the facts as JSON for a custom prompt segment | off |

<!-- smith:end prompt -->

### smith why

[Manual page](../manual/why.md)

<!-- smith:begin why -->
Say who owns a file, what produced it and how to change it (why-miss says why a task reran)

Usage: `smith why <file> [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--json` | print JSON | off |

<!-- smith:end why -->

### smith why-miss

[Manual page](../manual/why-miss.md)

<!-- smith:begin why-miss -->
Say why a task would run again instead of coming from the cache (a cache miss; explain shows its settings)

Usage: `smith why-miss <project>:<task> [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--json` | print JSON | off |

<!-- smith:end why-miss -->

### smith report

[Manual page](../manual/report.md)

<!-- smith:begin report -->
Write one HTML page: the workspace map, health, derived-file drift, choices and release plan

Usage: `smith report [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--force` | replace the file when it exists with other content (the diff is printed) | off |
| `-o, --output <output>` | write the page to a file (also --out) |  |

<!-- smith:end report -->

### smith cache

[Manual page](../manual/cache.md)

<!-- smith:begin cache -->
Look after the local task cache and set up the remote one

Usage: `smith cache <command>`

| Subcommand | Meaning |
|---|---|
| `smith cache clear` | Delete the local cache; --remote deletes this workspace's remote cache, --all both |
| `smith cache key` | Make a key (SMITH_CACHE_KEY) for the remote cache and copy it, unseen |
| `smith cache prune` | Trim the local cache to its limit now, removing the least recently used entries |
| `smith cache push` | Upload every local cache entry the remote cache does not hold |
| `smith cache setup` | Set up the remote cache step by step: where, the key, and each CI provider's secrets |
| `smith cache status` | Show the local cache: where it is, how big, how full, and the largest entries |
| `smith cache verify` | Check the local cache for damage; --fix removes what is broken |

No flags.

<!-- smith:end cache -->

### smith tools

[Manual page](../manual/tools.md)

<!-- smith:begin tools -->
List the programs the workspace needs and which are installed

Usage: `smith tools <command> [flags]`

| Subcommand | Meaning |
|---|---|
| `smith tools engine` | Show the container engine and choose the one this machine uses (docker, podman, nerdctl) |
| `smith tools install` | Install the programs the workspace needs, asking how for each |
| `smith tools use` | Let smith use a tool from the folder winget put it in, without a change to PATH |

| Flag | Meaning | Default |
|---|---|---|
| `--json` | print the tools and their state as JSON | off |

<!-- smith:end tools -->

### smith doctor

[Manual page](../manual/doctor.md)

<!-- smith:begin doctor -->
Check the workspace's health; every problem names its remedy

Usage: `smith doctor [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--choose <choose>` | with --fix and --only, answer the fix's questions by option number, in order (1,2) |  |
| `--commit` | commit the change as one operation so smith undo can revert it (nothing is committed without it) | off |
| `--fix` | show the fixes doctor can make as diffs, and apply the safe ones | off |
| `--json` | print the report as JSON | off |
| `--only <only>` | with --fix, fix only the named check, as doctor prints it (repeatable) (repeatable) |  |
| `--strict` | exit non-zero on a warning too, for a pipeline that allows none | off |
| `--verbose` | list every passed check, not one line for each check that repeats per project | off |
| `-y, --yes` | with --fix, apply without asking | off |

<!-- smith:end doctor -->

### smith info

[Manual page](../manual/info.md)

<!-- smith:begin info -->
Show the installed smith, the newest released one, and this workspace's settings

Usage: `smith info [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--json` | print the report as one JSON document | off |

<!-- smith:end info -->

### smith kinds

[Manual page](../manual/kinds.md)

<!-- smith:begin kinds -->
List the project kinds smith add accepts (--json for editors)

Usage: `smith kinds [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--json` | print the kinds as one JSON document | off |

<!-- smith:end kinds -->

### smith stacks

[Manual page](../manual/stacks.md)

<!-- smith:begin stacks -->
List the stacks projects can be built with, and who uses each

Usage: `smith stacks [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--json` | print JSON | off |

<!-- smith:end stacks -->

### smith choices

[Manual page](../manual/choices.md)

<!-- smith:begin choices -->
List the choices a project can be built from, by axis (framework, test, style)

Usage: `smith choices [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--json` | print JSON | off |

<!-- smith:end choices -->

### smith compose

[Manual page](../manual/compose.md)

<!-- smith:begin compose -->
Search everything smith can build a project from, and compose the stack

Usage: `smith compose [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--json` | print JSON: the catalogue, and with --with the check and the plan | off |
| `--kind <kind>` | the kind of project the plan is for: app, lib or package |  |
| `-l, --lang <lang>` | show only this language's items, and check --with for it (also --language) |  |
| `--name <name>` | the project name the plan uses (<name> when not given) |  |
| `--search <search>` | find items by words: name, title, alias (desktop, serverless, web) or description |  |
| `--with <with>` | check this selection and print its plan, comma separated (react,vitest) (repeatable) |  |

<!-- smith:end compose -->

### smith plugin

[Manual page](../manual/plugin.md)

<!-- smith:begin plugin -->
Inspect plugins, or serve a built-in plugin

Usage: `smith plugin <command>`

| Subcommand | Meaning |
|---|---|
| `smith plugin check` | Check that a plugin keeps the protocol's promises |
| `smith plugin disable` | Disable built-in plugins in smith.toml |
| `smith plugin draft` | Draft what a language plugin needs from a sample project: manifests, version line, tasks, publish step |
| `smith plugin enable` | Enable built-in plugins in smith.toml |
| `smith plugin install` | Install a packaged plugin, checked against its sha256 |
| `smith plugin list` | List the built-in plugins, the external ones the workspace uses (trusted or not) and the ones installed on the plugin search path |
| `smith plugin pack` | Pack a plugin directory into an archive `smith plugin install` accepts |
| `smith plugin search` | Search the plugin marketplace |
| `smith plugin set` | Enable exactly these built-in plugins in smith.toml |
| `smith plugin trust` | Review an external plugin and trust it, so smith may start it |
| `smith plugin untrust` | Forget that you trust an external plugin |

No flags.

<!-- smith:end plugin -->

### smith recipe

[Manual page](../manual/recipe.md)

<!-- smith:begin recipe -->
Check recipes: a team's choice of plugins and settings

Usage: `smith recipe <command>`

| Subcommand | Meaning |
|---|---|
| `smith recipe check` | Resolve and validate a recipe, showing what it would use and where each value came from |
| `smith recipe new` | Write a recipe by answering questions |

No flags.

<!-- smith:end recipe -->

### smith boundaries

[Manual page](../manual/boundaries.md)

<!-- smith:begin boundaries -->
Check which projects depend on which against your rules

Usage: `smith boundaries [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--json` | print the violations as JSON | off |

<!-- smith:end boundaries -->

### smith slices

[Manual page](../manual/slices.md)

<!-- smith:begin slices -->
Check the vertical-slice layout of projects

Usage: `smith slices <command>`

| Subcommand | Meaning |
|---|---|
| `smith slices check` | Check that files are role-named and no folder or file name is a junk drawer |

No flags.

<!-- smith:end slices -->

### smith schema

[Manual page](../manual/schema.md)

<!-- smith:begin schema -->
Print the JSON Schema of smith.toml, for editors

Usage: `smith schema`

No flags.

<!-- smith:end schema -->

### smith commands

[Manual page](../manual/commands.md)

<!-- smith:begin commands -->
List smith's commands with their arguments and options (--json for editors)

Usage: `smith commands [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--json` | print the commands as one JSON document | off |

<!-- smith:end commands -->

### smith serve

[Manual page](../manual/serve.md)

<!-- smith:begin serve -->
Serve the engine to an editor or a terminal interface over JSON-RPC (stdio)

Usage: `smith serve`

No flags.

<!-- smith:end serve -->

### smith lsp

[Manual page](../manual/lsp.md)

<!-- smith:begin lsp -->
Serve smith.toml to an editor over the Language Server Protocol (stdio)

Usage: `smith lsp`

No flags.

<!-- smith:end lsp -->

### smith agent

[Manual page](../manual/agent.md)

<!-- smith:begin agent -->
Start the MonoSmith agent in Claude Code; agent install adds it to a workspace

Usage: `smith agent <command>`

| Subcommand | Meaning |
|---|---|
| `smith agent file` | Write AGENTS.md (and a CLAUDE.md that points to it) from the workspace's rules |
| `smith agent install` | Install the MonoSmith agent and the smith MCP server in this workspace |

No flags.

<!-- smith:end agent -->

### smith mcp

[Manual page](../manual/mcp.md)

<!-- smith:begin mcp -->
Serve the workspace to an AI assistant over the Model Context Protocol (stdio)

Usage: `smith mcp <command>`

| Subcommand | Meaning |
|---|---|
| `smith mcp install` | Install the smith MCP server for Claude Code and VS Code |

No flags.

<!-- smith:end mcp -->

### smith bootstrap

[Manual page](../manual/bootstrap.md)

<!-- smith:begin bootstrap -->
Write the launcher that runs the smith version the workspace pins

Usage: `smith bootstrap [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--check` | change nothing; fail when the launcher is missing or out of date | off |
| `--commit` | commit the change as one operation so smith undo can revert it (nothing is committed without it) | off |
| `--dry-run` | show what would be written, with a diff of a launcher that exists, and change nothing | off |
| `-y, --yes` | do not ask for confirmation; without a terminal the change is made only with --yes | off |

<!-- smith:end bootstrap -->

### smith link

[Manual page](../manual/link.md)

<!-- smith:begin link -->
Make the smith command start the program directly: faster to start, less memory

Usage: `smith link [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--status` | show how smith starts now and change nothing | off |
| `--undo` | give the entries back as the package manager wrote them | off |

<!-- smith:end link -->

### smith update

[Manual page](../manual/update.md)

<!-- smith:begin update -->
Update smith itself to the newest release, the way it was installed

Usage: `smith update [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--check` | only say whether a newer smith exists and what would run; change nothing | off |
| `-y, --yes` | update without asking | off |

<!-- smith:end update -->

### smith copies

[Manual page](../manual/copies.md)

<!-- smith:begin copies -->
Count the files that projects keep as exact copies of each other, and the lines they cost

Usage: `smith copies [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--json` | print the result as JSON | off |

<!-- smith:end copies -->

### smith divergences

[Manual page](../manual/divergences.md)

<!-- smith:begin divergences -->
List where the workspace differs from smith's defaults, each with why and how to undo it

Usage: `smith divergences [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--json` | print the list as JSON | off |

<!-- smith:end divergences -->

### smith try

[Manual page](../manual/try.md)

<!-- smith:begin try -->
Try a command that changes files in a temporary copy, check the result, then offer to run it for real

Usage: `smith try <command> [flags]`

| Flag | Meaning | Default |
|---|---|---|
| `--checks <checks>` | checks to run in the copy after the command: doctor, build, test, lint, typecheck (repeatable) |  |
| `--json` | print the result as JSON and do not apply | off |
| `--keep` | leave the copy on disk and print its folder | off |
| `-y, --yes` | run the command for real when the try passed, without asking | off |

<!-- smith:end try -->
