# Contributing to envcharter

You need Go 1.26 or later. The editors also need Node 22 with pnpm, and a JDK (Gradle downloads the version it needs).

```sh
make test         # every Go test
make vscode       # build and package the VS Code extension
make jetbrains    # build the JetBrains plugin; IDEA_HOME=/opt/pycharm uses an installed IDE
make docs         # build the docs site into docs/_build/html; needs uv
```

| Folder | Owns |
|---|---|
| `internal/contract` | The format: parsing, directives, rules about one value. No I/O. |
| `internal/project` | Files together: discovery, references, layers, `lint` and `check`. |
| `internal/fill` | Writing env files: secrets, copies, answers, and the `init` draft. |
| `internal/cli`, `internal/lsp` | The two ways in. They hold no rules. |
| `conformance` | The format's cases: a folder of files, and the findings in `expected.json`. |
| `editors` | The VS Code extension and the JetBrains plugin. They only start the server and add colors. |
| `docs` | The site at [docs.codeonym.work](https://docs.codeonym.work/projects/envcharter/), and the specs it shows. |

A change to the format changes `SPEC.md` and a conformance case with it. `go test ./conformance -update` rewrites the expected findings; read the diff.

A new directive, finding or command needs its place in `docs/reference`, and a test fails without it. `docs/tapes/record.sh` records the demo again, with Docker.

Optionally, `pre-commit install --install-hooks` runs the checks of CI's `lint` and `conventions` jobs before each commit and push.

## Workflow

1. **Start from an issue.** Open one first if none exists.
2. **Branch** from `main` using the [branch convention](#branches).
3. **Commit** using [Conventional Commits](#commits).
4. **Open a PR** whose [title](#pull-requests) ends with the issue key and whose body says `Fixes #N`.
5. CI must be green. PRs are **squash-merged**, so the PR title becomes the commit on `main`.

`main` is protected: no direct pushes, no force-pushes, linear history, and these required checks:
`ci-ok`, `branch-name`, `commits`, `pr-title`.

## Conventions

The allowed types are the same everywhere:

| Type       | Use for                                          | In changelog |
|------------|--------------------------------------------------|--------------|
| `feat`     | a new feature                                    | Features     |
| `fix`      | a bug fix                                        | Bug Fixes    |
| `perf`     | a performance improvement                        | Performance  |
| `docs`     | documentation only                               | Documentation|
| `build`    | packaging, dependencies, build tooling           | Build        |
| `refactor` | code change that neither fixes nor adds          | hidden       |
| `test`     | tests only                                       | hidden       |
| `ci`       | CI and release workflows                         | hidden       |
| `chore`    | repo maintenance                                 | hidden       |
| `revert`   | reverting a previous commit                      | shown        |

### Branches

`<type>/<issue>-<slug>`: a type from the table, the GitHub issue number, and a short lowercase
hyphenated slug.

```text
feat/5-rotate-secrets
fix/23-windows-paths
docs/12-readme-start
```

Branches opened by bots (`release-please--*`, `dependabot/*`) are exempt.

### Commits

Every commit follows [Conventional Commits 1.0](https://www.conventionalcommits.org/en/v1.0.0/):

```text
<type>(<optional scope>)<optional !>: <summary>

<optional body>

<optional footer(s)>
```

```text
feat(lsp): rotate a key from the editor
fix: report every contradiction at once
feat!: rename differs-from to not-same-as

BREAKING CHANGE: differs-from is no longer a directive.
```

- Summary in the imperative, lowercase, no trailing period.
- `!` or a `BREAKING CHANGE:` footer marks a breaking change.
- The issue key is **not** required in commit messages; the branch and PR carry it.

### Pull requests

The title is a conventional commit summary **ending with the issue key**, and the body links the
issue:

```text
feat: rotate a secret with its copies (#5)
```

```text
Fixes #5
```

Keep a PR to one issue. Fill in the PR template's checklist.

## Releases

[release-please](https://github.com/googleapis/release-please) keeps a `chore(main): release X.Y.Z` PR up to date. Merging it tags the release, updates `CHANGELOG.md`, and attaches the program and the editor plugins to the GitHub release. Never edit a version by hand.

By participating you agree to the [Code of Conduct](CODE_OF_CONDUCT.md). Report vulnerabilities as [SECURITY.md](SECURITY.md) says.
