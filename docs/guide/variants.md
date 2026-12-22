# Variants and templates

Projects rarely have only one env file. envcharter understands the usual names without any configuration.

## Variants override some keys

A **variant** has one more part in its name, before or after `.env`:

| Variant | Overrides |
|---|---|
| `.env.local`, `.local.env` | `.env` |
| `api.env.staging`, `api.staging.env` | `api.env` |
| `.env.production.local` | `.env.production`, or `.env` when that has no spec |

A variant is checked against the spec of the file it overrides, with two differences: it **may leave keys out**, and it
**may change defaults** without a warning. Every key it does hold must follow the rules.

```env
# .env.local
PORT=eighty
EXTRA=1
```

```console
$ envcharter check
.env.local:2: E-TYPE PORT: not an integer
.env.local:3: W-ORPHAN EXTRA: not declared in the spec
1 spec(s) and 2 env file(s) checked: 1 error(s), 1 warning(s)
```

`scan` shows which file overrides which:

```console
$ envcharter scan
.spec.env -> .env: 4 key(s), 0 without a directive, 0 placeholder(s) left
.env.local: overrides .env
```

`generate` creates the main env file only. You write variants yourself, because only you know what they override.

## Give a variant its own spec

When an environment has different rules, not only different values, give it a spec: `api.prod.spec.env` describes
`api.prod.env`. That file is then a target like any other. It must be complete, and is no longer compared with
`api.spec.env`.

If it is loaded *on top of* another file, say so with [`layer-on`](layers.md).

## Templates are specs, once they have rules

`.example`, `.sample`, `.template` and `.dist` mark a template. With at least one `# @env` line, a template is a spec:

| Template | Describes |
|---|---|
| `.env.example` | `.env` |
| `api.env.sample` | `api.env` |
| `.env.local.example` | `.env.local` |

A template without `# @env` lines is ignored. When a `*.spec.env` describes the same file, the template is ignored too.

## Names that are not env files

Backups, encrypted files and code are left alone: `.env.bak`, `.env~`, `.env.vault`, `.env.gpg`, `vite.env.ts`. See
[File names](../reference/file-names.md) for the full list.
