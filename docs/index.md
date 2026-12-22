---
description: Contracts for env files. Say what each value must be in a comment, then check, generate and rotate from the command line, CI, VS Code and JetBrains IDEs.
---

# envcharter

**Contracts for env files: say what each value must be, next to the value, and check it everywhere.**

An `.env` file says what the values are. Nothing says what they *should* be, so a missing key, a placeholder someone
forgot, or a password that changed in one file and not in another shows up as a crash at startup.

With envcharter you commit a **spec**: an ordinary env file with rules in its comments. One small program then checks
your env files against it, generates the secrets, copies the values that must match, and rotates them together.

```{image} _static/demo.gif
:alt: envcharter generates the env files of a project, asks for the one value a person has to supply, checks them, and rotates a password with its copies
```

The contract behind that demo is a few comments:

```{literalinclude} examples/shop/api.spec.env
:language: env
:caption: api.spec.env, committed
```

## Why envcharter

- **Still plain env files.** The rules are comments, so docker compose and dotenv libraries read the files as before.
- **Checks across files.** The password in `db.env` and the URL that embeds it in `api.env` are
  [linked](guide/linked-values.md), so they cannot drift apart unnoticed.
- **Does the work, not only the complaining.** It [generates](guide/generate-and-fill.md) what a machine can, asks you
  for the rest, and never touches a value you already have.
- **Rotates in one step.** [One command](guide/rotation.md), or one click in the editor, replaces a secret and every
  copy of it. If one copy looks wrong, nothing changes.
- **Knows the usual names.** [`.env.local`, `api.env.staging`](guide/variants.md) and an annotated `.env.example` work
  without configuration.
- **Catches values that change on the way.** docker compose silently rewrites `pa$HOME`. envcharter
  [tells you first](guide/safe-values.md).
- **Never prints a value** in a [finding](reference/findings.md), so its output can go into CI logs and tickets.

## Where to start

::::{grid} 1 2 2 2
:gutter: 3

:::{grid-item-card} Quickstart
:link: getting-started/quickstart
:link-type: doc

Go from two specs to complete, checked env files.
:::

:::{grid-item-card} Add it to an existing project
:link: getting-started/existing-project
:link-type: doc

Draft a spec from the `.env.example` you already have.
:::

:::{grid-item-card} Editors
:link: editors/vscode
:link-type: doc

Findings as you type, completion, and Generate and Rotate buttons.
:::

:::{grid-item-card} Check in CI
:link: recipes/ci
:link-type: doc

Annotate pull requests with the exact line that is wrong.
:::

:::{grid-item-card} Every directive
:link: reference/directives
:link-type: doc

What you can say about a value, with an example of each.
:::

:::{grid-item-card} Every finding
:link: reference/findings
:link-type: doc

You have a code such as `E-SAME`? What it means and how to fix it.
:::

::::

```{toctree}
:hidden:
:caption: Get started

getting-started/installation
getting-started/quickstart
getting-started/concepts
getting-started/existing-project
```

```{toctree}
:hidden:
:caption: Guide

guide/writing-a-spec
guide/generate-and-fill
guide/linked-values
guide/rotation
guide/variants
guide/layers
guide/safe-values
```

```{toctree}
:hidden:
:caption: Editors

editors/vscode
editors/jetbrains
editors/other-editors
```

```{toctree}
:hidden:
:caption: Recipes

recipes/ci
recipes/pre-commit
recipes/docker-compose
recipes/rotate-postgres
recipes/monorepo
```

```{toctree}
:hidden:
:caption: Reference

reference/cli
reference/directives
reference/findings
reference/file-names
reference/language-server
reference/format
```

```{toctree}
:hidden:
:caption: Project

security
troubleshooting
faq
changelog
```
