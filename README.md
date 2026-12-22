<p align="center">
  <a href="https://docs.codeonym.work/projects/envcharter/">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="docs/_static/logo-dark.svg">
      <img src="docs/_static/logo-light.svg" alt="envcharter" width="380">
    </picture>
  </a>
</p>

<p align="center"><strong>Contracts for env files: say what each value must be, next to the value, and check it everywhere.</strong></p>

<p align="center">
  <a href="https://github.com/codeonym-oss/envcharter/actions/workflows/ci.yml"><img src="https://github.com/codeonym-oss/envcharter/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/codeonym-oss/envcharter/releases/latest"><img src="https://img.shields.io/github/v/release/codeonym-oss/envcharter?color=6d3fe0" alt="Latest release"></a>
  <a href="https://docs.codeonym.work/projects/envcharter/"><img src="https://img.shields.io/badge/docs-docs.codeonym.work-6d3fe0" alt="Documentation"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue" alt="License: MIT"></a>
</p>

![envcharter generates the env files of a project, asks for the one value a person has to supply, checks them, and rotates a password with its copies](docs/_static/demo.gif)

An `.env` file says what the values are. Nothing says what they *should* be, so a missing key, a forgotten placeholder, or a password that changed in one file and not in another shows up as a crash at startup.

With envcharter you commit a **spec**: an ordinary env file with rules in its comments.

```bash
# api.spec.env, committed

# @env type=base-url
APP_URL=http://localhost:3000

# @env rotatable=self len=48 policy=alnum
SESSION_SECRET=<CHANGE_ME>

# @env same-as=db.env:POSTGRES_PASSWORD
DATABASE_URL=postgresql://shop:<CHANGE_ME>@db:5432/shop

# @env user-supplied min-len=20
STRIPE_KEY=<CHANGE_ME:stripe-dashboard>
```

- **Still plain env files.** The rules are comments, so docker compose and dotenv libraries read the files as before.
- **Checks across files.** A password in `db.env` and the URL that embeds it in `api.env` cannot drift apart unnoticed.
- **Generates what a machine can**, asks for the rest, and never touches a value you already have.
- **Rotates a secret in one step**, together with every copy of it.
- **Knows the usual names**: `.env.local`, `api.env.staging`, and an annotated `.env.example` as the spec.
- **Catches values that change on the way**, such as `pa$HOME`, which docker compose silently replaces.
- **Never prints a value** in a finding.

📖 **Documentation: [docs.codeonym.work/projects/envcharter](https://docs.codeonym.work/projects/envcharter/)**

## Install

**VS Code:** install [envcharter](https://marketplace.visualstudio.com/items?itemName=codeonym-oss.envcharter) from the Marketplace. The program is included.

```sh
code --install-extension codeonym-oss.envcharter
```

**JetBrains IDEs** (2026.2 or later): install [envcharter](https://plugins.jetbrains.com/plugin/37594-envcharter) from the Marketplace. The program is included.

**Everything else** is in the [latest release](https://github.com/codeonym-oss/envcharter/releases/latest):

| File | Install |
|---|---|
| `envcharter-<os>-<arch>` | The command line. Put it on your `PATH` as `envcharter`, and make it executable. |
| `envcharter-jetbrains-<version>.zip` | JetBrains IDEs without the Marketplace: Settings, Plugins, ⚙, "Install Plugin from Disk". |
| `envcharter-<platform>.vsix` | VS Code without the Marketplace: `code --install-extension <file>`. |

Or build the program with Go 1.26 or later:

```sh
go install github.com/codeonym-oss/envcharter/cmd/envcharter@latest
```

## Start

```sh
envcharter init .env.example   # drafts .spec.env, with likely secrets replaced by placeholders
envcharter generate            # creates .env
envcharter fill                # asks for what is left
envcharter check
```

Read the draft before you commit it. Many projects ignore `*.env`, which also hides specs, so add `!*.spec.env` to `.gitignore`.

| Command | |
|---|---|
| `check` | Check the specs, and the env files against them |
| `lint` | Check the specs alone, for CI |
| `generate` | Create or complete env files |
| `fill` | Ask for the values nothing can generate |
| `rotate` | Replace a secret and its copies |
| `scan` | List specs, their env files, and env files without a spec |
| `secret` | Print a random secret |
| `init` | Draft a spec from an existing env file |

## In your editor

Findings as you type, completion, hover, go to definition and quick fixes, with **Generate** at the top of a file and **Rotate** above each rotatable key.

![Completion after same-as= lists the keys of db.env](docs/_static/vscode-completion.png)

Any other editor with LSP support can [run `envcharter lsp`](https://docs.codeonym.work/projects/envcharter/en/latest/editors/other-editors/).

## Learn more

- [Quickstart](https://docs.codeonym.work/projects/envcharter/en/latest/getting-started/quickstart/)
- [Every directive](https://docs.codeonym.work/projects/envcharter/en/latest/reference/directives/) and [every finding](https://docs.codeonym.work/projects/envcharter/en/latest/reference/findings/)
- [Check in CI](https://docs.codeonym.work/projects/envcharter/en/latest/recipes/ci/)
- [SPEC.md](SPEC.md), the definition of the format
- [CONTRIBUTING.md](CONTRIBUTING.md)

[varlock](https://github.com/dmno-dev/varlock) also describes env files with comments, and loads the values into your program from secret managers. envcharter does not load anything: it checks and completes the files that other tools read.

## License

MIT
