# Command line

```text
envcharter <command> [flags] [paths]
```

| Command | |
|---|---|
| [`check`](#check) | Check the specs, and the env files against them |
| [`lint`](#lint) | Check the specs alone |
| [`generate`](#generate) | Create or complete env files |
| [`fill`](#fill) | Ask for the values nothing can generate |
| [`rotate`](#rotate) | Replace a secret and its copies |
| [`scan`](#scan) | List specs, env files, and env files without a spec |
| [`secret`](#secret) | Print a random secret |
| [`init`](#init) | Draft a spec from an existing env file |
| [`lsp`](#lsp) | Run the language server, for editors |
| `version`, `help` | Print the version, or the list of commands |

**Paths** are folders, specs or env files, and default to the current folder. A folder means every spec below it. An env
file means its spec, and `check` then looks at that file only. Flags may stand before or after the paths, with one dash
or two. `envcharter <command> -h` lists them.

**Exit codes:** 0 when there are no errors, 1 when errors were found, 2 when the command could not run.

## check

Checks the specs, then each env file and its [variants](../guide/variants.md).

| Flag | |
|---|---|
| `--strict` | Exit with 1 on warnings too |
| `--skip-absent` | Do not report env files that do not exist |
| `--format text\|json\|github` | `text` by default |

```console
$ envcharter check
api.env:20: W-SUPPLY STRIPE_KEY: still the placeholder, and only you can supply it
3 spec(s) and 3 env file(s) checked: 0 error(s), 1 warning(s)
```

## lint

Checks the specs without looking at any env file. For [CI](../recipes/ci.md). Takes `--strict` and `--format`.

## generate

Creates missing env files, adds missing required keys, generates secrets and copies `same-as` values. Never changes a
value that is not a placeholder. See [Generating and filling values](../guide/generate-and-fill.md).

| Flag | |
|---|---|
| `--dry-run` | Show what would change, and write nothing |

## fill

Asks for each value that is still a placeholder and that nothing can generate. Saves after every answer. Has no flags.

## rotate

```text
envcharter rotate [flags] FILE:KEY
```

Replaces one secret and every `same-as` copy of it. `FILE` is the env file. See
[Rotating secrets](../guide/rotation.md).

| Flag | |
|---|---|
| `--dry-run` | Show what would change, and write nothing |
| `--files-only` | Go ahead with a `rotatable=service` key: you change it in the service yourself |

## scan

Lists each spec with its env file and how many placeholders are left, the variants, and the env files that have no spec.
Takes folders only.

| Flag | |
|---|---|
| `--rotatable` | List the keys with a `rotatable=` directive instead |

## secret

```text
envcharter secret [flags] [SPEC:KEY]
```

Prints a random secret, and writes nothing. With `SPEC:KEY`, it follows the rules of that key. Without, it takes them
from the flags:

| Flag | |
|---|---|
| `--len N` | Number of characters. 40 by default |
| `--policy strong-password\|alnum\|hex` | Which characters |

## init

```text
envcharter init [flags] [files]
```

Drafts a spec from an env file or a template: `.env.example`, or `.env` when there is none. Never overwrites a spec. See
[Add it to an existing project](../getting-started/existing-project.md).

| Flag | |
|---|---|
| `--stdout` | Print the draft, and write nothing |

## lsp

Runs the [language server](language-server.md) on standard input and output. Editors start it. You never need to.

## JSON output

`check` and `lint` with `--format json` print a list, which is empty when there is nothing to report:

```json
[
  {
    "code": "E-TYPE",
    "severity": "error",
    "file": "api.env.local",
    "line": 2,
    "key": "PORT",
    "detail": "not an integer"
  }
]
```

| Field | |
|---|---|
| `code` | A [finding code](findings.md). Codes are stable, so scripts can rely on them. |
| `severity` | `error` or `warning` |
| `file` | Relative to the current folder when it is inside it |
| `line` | Counted from 1. Absent when the finding is about the whole file |
| `key` | Absent when the finding is not about a key |
| `detail` | For people. The wording may change |

For example, the number of errors per file:

```sh
envcharter check --format json | jq 'map(select(.severity == "error")) | group_by(.file) | map({(.[0].file): length}) | add'
```
