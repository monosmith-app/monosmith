# ADR 0117: A full conversion applies the standard configuration

- Status: accepted
- Date: 2026-12-11
- Amends: [ADR 0114](0114-smith-standardize-makes-every-project-config-the-stack-standard-plus-recorded-options.md)
  (convert no longer leaves the configuration as it is),
  [ADR 0115](0115-smith-standardize-applies-the-stacks-scaffold-as-an-opinionated-standard.md)
  (the root base and the scripts)

## Context

`smith convert --level full` removed the old tooling and left every project's configuration as it
was. A second command, `smith standardize`, brought it to the standard, and it merged: the root
`tsconfig.base.json` kept its own options and gained keys, and a `package.json` kept every script it
had. A converted workspace therefore never looked like a new one, and the owner had to know about a
second command. Every converted project also got the plain stack `node-jest`, also a function app or
a React app.

## Decision

1. `smith convert --level full` has a fifth choice, `--config smith|keep`, default `smith`. The
   wizard of the TUI asks the same question. With `smith`, after the removals and before the install
   and the checks, the conversion gives each project a stack and applies the standard.
2. The stack comes from the project's files: a `host.json` is an Azure Functions app; `react`, `vue`
   or `svelte` in the project's `package.json` (or at the root, with an `index.html` or a Vite config
   and sources of that framework) is a web app; anything else is plain Node. The test runner is the
   conversion's `--test` choice, and with `keep` the one the project has.
3. The standard is the whole file, not a merge. The root `tsconfig.base.json` becomes the base of a
   new workspace (`extends` of `@monosmith/tsconfig/node.json`), and the `scripts` of a
   `package.json` become the standard's alone. Two options stay in the base because the code needs
   them: `customConditions` when a library exports its source, and `erasableSyntaxOnly: false` when
   the code has an enum or a namespace.
4. Every file replaced, and every `package.json` that loses a script, is kept beside it as
   `<file>.pre-smith`. The owner compares and takes back what is needed. Nothing is lost silently:
   the output names each file and each key that goes.
5. A root file of a tool (`eslint.config.mjs`) is part of the standard only when the workspace lacks
   it. One that exists holds the team's own blocks and stays.
6. The standard is not applied to a project it does not fit: one that is not TypeScript, or one that
   is CommonJS (no `"type": "module"`). The standard builds ES modules with `tsc`, so it would
   replace a build that works with one that fails. Such a project is named in the output and keeps
   its configuration.
7. A set of choices the solver refuses does not stop the conversion. The project is named with the
   reason and with the `smith stack set` command that gives it a stack.

## Consequences

- A converted TypeScript workspace has the configuration of a new one, and its checks (build, test,
  lint, doctor) run on that configuration inside the conversion.
- The conversion changes more files. `--config keep` gives the old behaviour, and git undoes a full
  conversion, which needs a clean tree.
- `smith standardize` drops non-standard scripts too. A team that needs one copies it back from
  `package.json.pre-smith`, or records it as a task in `smith.toml`.
- A wrong guess of the stack is corrected with `smith stack set` or the parts picker of the TUI. The
  wizard does not yet ask for the type of a project it cannot identify: such a project is plain Node.
