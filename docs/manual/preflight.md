# smith preflight

`smith preflight` runs on your machine the gates CI runs before a release, in the same
order, and stops at the first one that fails. It names the phase that failed and the
command that repeats it.

| Step | Command | What it checks |
|---|---|---|
| audit | `smith ci audit --no-cache` | known vulnerabilities in every dependency of the lock files, asked again each time: a result from earlier the same day is never replayed |
| verify | `smith verify` | boundaries, lint, typecheck, test and build |
| release preview | `smith release --dry-run` | what the release would version; nothing changes |

## When to use it

- Before you push. [`smith verify`](verify.md) alone does not run the audit, so a change can
  pass it here and then fail in CI.
- With `--setup --no-cache` to come as close as you can to a clean CI agent: it installs
  every dependency first and runs every verify task again.

The generated pipelines keep the phases apart, and preflight does not change that: the audit
reads an outside advisory database and checks the whole lock file, while verify checks the
affected projects.

In the interface, `G` runs it, and it is the first row of the Health view's "Checks doctor
does not run itself".

## Synopsis

```sh
smith preflight [--setup] [--no-cache]
```

## Arguments and flags

<!-- smith:begin preflight -->
Run the CI gates before you push: audit, verify and the release preview

Usage: `smith preflight [flags]`

| Flag | Type | Default | Effect |
|---|---|---|---|
| `--no-cache` | boolean | off | run every verify task even if a cached result exists, as a clean CI agent does |
| `--setup` | boolean | off | run smith ci setup first, as a clean CI agent does |

<!-- smith:end preflight -->

## See also

[`smith verify`](verify.md), [`smith ci`](ci.md), [`smith release`](release.md).
