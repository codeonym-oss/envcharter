# envcharter

[![CI](https://github.com/codeonym-oss/envcharter/actions/workflows/ci.yml/badge.svg)](https://github.com/codeonym-oss/envcharter/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

Contracts for env files: say what each value must be, next to the value, and check it everywhere.

```
# ui.spec.env, committed

# @env type=base-url
APP_URL=http://localhost:3000

# @env rotatable=self len=48 policy=alnum
SESSION_SECRET=<CHANGE_ME>

# @env same-as=db.env:UI_PASSWORD
DATABASE_URL=postgresql://ui:<CHANGE_ME>@db:5432/app

# @env user-supplied min-len=20
STRIPE_KEY=<CHANGE_ME:stripe-dashboard>
```

```console
$ envcharter generate ui.spec.env
ui.env: created
ui.env SESSION_SECRET: generated
ui.env DATABASE_URL: copied from db.env:UI_PASSWORD
1 value(s) need a person: run envcharter fill

$ envcharter check ui.env
ui.env:13: W-SUPPLY STRIPE_KEY: still the placeholder, and only you can supply it
1 spec(s) and 1 env file(s) checked: 0 error(s), 1 warning(s)
```

- **Plain env files.** The rules are comments, so docker compose and every dotenv library still read the file.
- **Checks across files.** A password in `db.env` and the URL that embeds it in `ui.env` cannot drift apart.
- **Rotates a secret in one step**, together with every copy of it.
- **Knows the usual names**: `.env.local`, `ui.env.staging`, and an annotated `.env.example` as the spec.
- **Generates what a machine can**, asks for the rest, and never touches a value you already have.
- **Catches values that change on the way**, such as `pa$HOME`, which docker compose silently replaces.
- **Never prints a value** in a finding.
- **One program** for the command line, CI, VS Code and JetBrains IDEs.

The format is defined in [SPEC.md](SPEC.md).

## Install

**VS Code:** install [envcharter](https://marketplace.visualstudio.com/items?itemName=codeonym-oss.envcharter) from the Marketplace. The program is included.

```sh
code --install-extension codeonym-oss.envcharter
```

**Command line, JetBrains IDEs, and VS Code without the Marketplace:** get the files from the [latest release](https://github.com/codeonym-oss/envcharter/releases/latest):

| File | Install |
|---|---|
| `envcharter-<os>-<arch>` | Put it on your `PATH` as `envcharter`, and make it executable. |
| `envcharter-<platform>.vsix` | `code --install-extension <file>` |
| `envcharter-jetbrains-<version>.zip` | Settings, Plugins, ⚙, "Install Plugin from Disk" |

Or build the program with Go 1.26 or later:

```sh
go install github.com/codeonym-oss/envcharter/cmd/envcharter@latest
```

To build the plugins from a clone, see [CONTRIBUTING.md](CONTRIBUTING.md).

## Start

```sh
envcharter init .env.example   # drafts .spec.env, with likely secrets replaced by placeholders
envcharter generate            # creates .env
envcharter fill                # asks for what is left
envcharter check
```

Read the draft before you commit it. Many projects ignore `*.env`, which also hides specs, so add this to `.gitignore`:

```
*.env
!*.spec.env
```

Already have an `.env.example`? You can also keep it and add `# @env` lines: it becomes the spec.

## Commands

| Command | |
|---|---|
| `check` | Check the specs, and the env files against them. `--skip-absent` allows missing env files, `--strict` fails on warnings. |
| `lint` | Check the specs alone. For CI, where there are no env files. |
| `generate` | Create or complete env files. `--dry-run` writes nothing. |
| `fill` | Ask for the values nothing can generate. One answer goes to every place that needs it. |
| `rotate` | Replace a secret and its copies: `envcharter rotate db.env:DB_PASSWORD`. A `rotatable=service` key needs `--files-only`, because you must change the service yourself. |
| `scan` | List specs, their env files, and env files without a spec. `--rotatable` lists the secrets that can be rotated. |
| `secret` | Print a random secret: `envcharter secret ui.spec.env:SESSION_SECRET`. |
| `init` | Draft a spec from an existing env file. |
| `lsp` | The language server, for editors. |

`check` and `lint` print text, `--format json`, or `--format github` for annotations on a pull request. They exit with 0 when there are no errors, 1 when there are, and 2 when they could not run.

## Editors

The VS Code extension and the JetBrains plugin (2026.2 or later) both bundle the program. They show **Generate** at the top of a file and **Rotate** above each rotatable key, and give findings as you type, completion, hover, go to definition, and quick fixes that generate a secret or copy a `same-as` value. Any other editor with LSP support can run `envcharter lsp` for env files.

## Related

[varlock](https://github.com/dmno-dev/varlock) also describes env files with comments, in its own `@env-spec` format, and loads the values into your program from secret managers. envcharter does not load anything: it checks and completes the files that other tools read.

## License

MIT
