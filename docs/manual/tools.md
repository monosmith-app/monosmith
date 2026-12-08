# smith tools

`smith tools` lists the programs the workspace needs on this machine (Python, the .NET SDK, Go,
a JDK, Docker, git) and says which are installed. [`smith tools install`](tools-install.md) offers
the ways to get what is missing.

A language plugin declares the tools its projects need. smith runs each tool's version command
(in parallel, with a 3 second limit in all), so the list is quick even when a program hangs. When
the workspace pins a version, smith judges the installed one against it:

| Tool | Pin files smith reads |
|---|---|
| Node.js | `.nvmrc`, `.node-version` |
| Go | `go.mod` (`toolchain`, else `go`) |
| Python | `.python-version`, `requires-python` in `pyproject.toml` |
| .NET SDK | `global.json` (`sdk.version`) |
| Rust | `rust-toolchain.toml`, `rust-toolchain` |
| Ruby | `.ruby-version` |

Gradle and Maven are listed only for a project that holds `build.gradle.kts`, `build.gradle` or
`pom.xml`, because its tasks run `gradle` or `mvn`. Windows has no package for Gradle: smith offers
the official page, and you put `gradle` on your PATH yourself.

Docker is listed only for a project that holds a `Dockerfile`, because only such a project builds an
image. A workspace with no `Dockerfile` is never asked to install Docker.

## The container engine

smith builds, pushes and checks images with a container engine: `docker`, `podman`, `nerdctl`, or
another program you name. They take the same commands. The engine is a choice of the machine, not of
the workspace, so a teammate on Docker and you on Podman share one `smith.toml`.

| What decides | Where |
|---|---|
| `SMITH_CONTAINER_ENGINE` | the variable, for one run or a pipeline; it wins over the rest |
| your choice for this machine | `machine.json` in the smith home (`SMITH_HOME`, or `~/.smith`) |
| nothing set | the first of `docker`, `podman` and `nerdctl` on PATH (this is what CI uses) |

```text
smith tools engine            # shows "container engine: podman (found)", and asks in a terminal
smith tools engine podman     # this machine uses Podman
smith tools engine /opt/finch/bin/finch
smith tools engine auto       # forget the choice: smith finds the engine again
```

In a terminal, `smith tools engine` lists `Find it`, `docker`, `podman`, `nerdctl` (each says
whether it is on PATH) and `Other…`, where you type the program or its path. The terminal interface
has the same list in **Settings › Machine**. The release log and `smith doctor` name the engine they
used, for example `container engine: docker (found)`.

## When to use it

- After `smith adopt` or on a new machine, to see what the workspace needs before the first build.
- When a task says a program "is not installed or not on PATH".
- `smith add`, `smith new` and `smith install` print the same warnings for the tools they need
  (with the command to run), and [`smith doctor`](doctor.md) reports a missing tool as a warning
  whose `--fix` offers the same choice.

## Synopsis

```sh
smith tools [--json]
smith tools install [tool...] [--manager <name>] [--yes] [--with-admin] [--dry-run]
```

## Arguments and flags

<!-- smith:begin tools -->
List the programs the workspace needs and which are installed

Usage: `smith tools <command> [flags]`

| Subcommand | Meaning |
|---|---|
| `smith tools engine` | Show the container engine and choose the one this machine uses (docker, podman, nerdctl) |
| `smith tools install` | Install the programs the workspace needs, asking how for each |
| `smith tools use` | Let smith use a tool from the folder winget put it in, without a change to PATH |

| Flag | Type | Default | Effect |
|---|---|---|---|
| `--json` | boolean | off | print the tools and their state as JSON |

<!-- smith:end tools -->

`smith tools engine`:

<!-- smith:begin tools engine -->
Show the container engine and choose the one this machine uses (docker, podman, nerdctl)

Usage: `smith tools engine [docker|podman|nerdctl|auto|<program>]`

| Argument | Required | Meaning |
|---|---|---|
| `docker\|podman\|nerdctl\|auto\|<program>` | no |  |

No flags.

<!-- smith:end tools engine -->

## Exit codes

0; 1 outside a workspace.

`smith add`, `smith new` and `smith convert` offer the same choices for the tools of the new project, right
after they make it (see [`smith add`](add.md#the-tools-the-project-needs)). Go projects declare golangci-lint at
the version CI pins. For such a tool the first and recommended choice installs the pinned version into
`.smith/bin` of the workspace (`GOBIN=.smith/bin go install ...@v<version>`): the lint task and doctor use it
before PATH, and your other copy stays. The plain `go install` and "Keep mine" stay as choices. A tool with
one wanted version is reported when yours is older or newer. `--manager go-managed` picks the first choice
in a script.

In the interactive shell, `tools install` opens a dialog instead of leaving for the terminal. It asks
how to get each missing tool and shows the exact command of the option under the cursor. When the
command needs administrator rights, it asks a second question: run it yourself, let smith run it,
or skip. The output of the install streams in the dialog, and each tool ends with a result. A
command that asks for a password (`sudo`) is handed over to the terminal, with your answer given.
Esc cancels, and nothing is installed.

## Files and environment

Reads the plugins' tool declarations, and the pin files named above at the workspace root and in
the folders of the projects that use the tool. It runs only version commands (`python3 --version`).
It changes nothing. Git is always listed; the GitHub CLI is listed when the workspace has a
`.github` folder. The tools for running a function app locally (Azure Functions Core Tools, the AWS
SAM CLI, and for a Tauri app Rust, the Xcode Command Line Tools, the Microsoft C++ Build Tools,
WebView2 and the WebKitGTK libraries) are listed only when a project's stack has that choice. A tool
that exists on one system only is listed on that system only.

On Windows, a tool that is not on PATH is also looked for where winget unpacks a portable package
(`%LOCALAPPDATA%\Microsoft\WinGet\Packages`). When it is there, the line says
`not on PATH, found in <folder>`, and `smith tools install` offers to use it from there
([details](tools-install.md#a-tool-that-winget-put-off-path)). The folders you let smith use are in
`~/.smith/tool-folders.json`, and every smith command adds them at the end of its own PATH.

## Examples

```sh
smith tools
```

```text
✓ Git: git 2.41.0
✓ the GitHub CLI: gh 2.94.0
× the Dart SDK: not installed
    If you skip it: smith install, build and test fail for the dart projects.
✓ Node.js: node 24.12.0
✓ Python: python3 3.13.14

To get what is missing: smith tools install
```
