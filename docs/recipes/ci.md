# Check in CI

CI has no env files, and should not. `lint` needs only the specs, and finds what would break the next `generate` or
`check`.

## GitHub Actions

```yaml
name: env
on: [push, pull_request]

permissions:
  contents: read

jobs:
  specs:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - name: Install envcharter
        run: |
          curl -fsSLo envcharter https://github.com/codeonym-oss/envcharter/releases/latest/download/envcharter-linux-amd64
          sudo install envcharter /usr/local/bin/envcharter
      - run: envcharter lint --format github
```

`--format github` turns each finding into an annotation on the line it is about, in the pull request's diff.

To make builds repeatable, replace `latest/download` in the URL with `download/v<version>`.

## GitLab CI

```yaml
env-specs:
  image: alpine
  script:
    - wget -qO /usr/local/bin/envcharter https://github.com/codeonym-oss/envcharter/releases/latest/download/envcharter-linux-amd64
    - chmod +x /usr/local/bin/envcharter
    - envcharter lint
```

## Prove that a fresh setup works

A stricter job creates the env files as a new teammate would, then checks them. It catches a spec that is valid but
cannot be completed:

```sh
envcharter generate
envcharter check
```

Values marked `user-supplied` are still placeholders at this point. They are warnings, so the job passes. Any other
placeholder that nothing can generate fails it.

## Before a deployment

On a server that has real env files, check them before you start anything:

```sh
envcharter check --strict && docker compose up -d
```

`--strict` fails on warnings too, so a forgotten API key stops the deployment.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | No errors |
| 1 | Errors were found (with `--strict`, warnings too) |
| 2 | The command could not run, for example because there is no spec |

For your own tooling, `--format json` prints the findings as a [list](../reference/cli.md#json-output).
