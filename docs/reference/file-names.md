# File names

Which files envcharter reads, and as what.

## Env files

`NAME.env`, or `NAME.env` followed by suffixes. `NAME` may be empty.

`.env` · `api.env` · `.env.local` · `api.env.production.local`

## Specs

| Name | Describes |
|---|---|
| `.spec.env` | `.env` |
| `api.spec.env` | `api.env` |
| `api.prod.spec.env` | `api.prod.env` |
| any, with `# @env-file target=PATH` | `PATH` |

## Templates

`.example`, `.sample`, `.template` or `.dist` after an env file's name. A template with at least one `# @env` line is a
spec, unless a `*.spec.env` stands beside it.

## Variants

An env file with one more part in its name overrides the file without that part, and is checked against its spec:

| Name | Looks for a spec of |
|---|---|
| `.env.local` | `.env.local`, then `.env` |
| `.env.production.local` | `.env.production.local`, `.env.production`, then `.env` |
| `api.staging.env` | `api.staging.env`, then `api.env` |

## Not env files

A name with one of these endings after `.env` is ignored:

| | |
|---|---|
| Backups | `.bak`, `.backup`, `.old`, `.orig`, `.save`, `.tmp`, `.rej`, `~`, `.swp` |
| Encrypted | `.vault`, `.enc`, `.gpg`, `.age`, `.asc` |
| Archives | `.zip`, `.gz`, `.tgz`, `.tar` |
| Code and data | `.js`, `.ts`, `.jsx`, `.tsx`, `.json`, `.yaml`, `.toml`, `.ini`, `.py`, `.rb`, `.go`, `.php`, `.sh` |
| Documents | `.md`, `.txt`, `.html`, `.css`, `.map`, `.lock` |

## Folders that are skipped

`.git`, `.hg`, `.svn`, `node_modules`, `.venv`, `venv`, `__pycache__`.
