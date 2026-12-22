# Rotating secrets

A secret leaked, or it is simply old. Replacing it by hand means finding every copy. envcharter knows them, because you
[linked them](linked-values.md).

## Say how a key may be rotated

| Directive | Use it when |
|---|---|
| `rotatable=self` | Only env files hold it, such as a key that signs sessions. |
| `rotatable=service` | Something else stores it too, such as the database that checks the password. |
| `rotatable=false` | Replacing it destroys something, such as a key that encrypts stored data. |

```env
# @env rotatable=self len=48 policy=alnum
SESSION_SECRET=<CHANGE_ME>

# @env rotatable=service len=32 policy=alnum
POSTGRES_PASSWORD=<CHANGE_ME>

# Encrypts customer data. Without the old key, the data is lost.
# @env rotatable=false len=64 policy=hex
DATA_KEY=<CHANGE_ME>
```

`self` and `service` need `len=`, `min-len=` or `policy=`, so that envcharter can make the next value. A key without
`rotatable=` cannot be rotated: silence is not permission.

List them all:

```console
$ envcharter scan --rotatable
self     api.env SESSION_SECRET
service  db.env POSTGRES_PASSWORD
```

## Rotate

```console
$ envcharter rotate api.env:SESSION_SECRET
api.env SESSION_SECRET: rotated
restart what reads these files
```

Name the **env file**, not the spec. `--dry-run` shows what would change.

In an editor, click **↻ Rotate** above the key.

## When a service stores the secret too

Changing only the files would lock you out, so envcharter stops first:

```console
$ envcharter rotate db.env:POSTGRES_PASSWORD
envcharter: POSTGRES_PASSWORD is rotatable=service: something else stores a copy, and changing only the files would lock you out. Use --files-only if you will change it there too
```

`--files-only` says that you will do the other half:

```console
$ envcharter rotate db.env:POSTGRES_PASSWORD --files-only
db.env POSTGRES_PASSWORD: rotated
api.env DATABASE_URL: updated
worker.env DATABASE_URL: updated
now set the new value in the service that stores it
```

See [Rotate a Postgres password](../recipes/rotate-postgres.md) for the whole procedure.

## What keeps it safe

- **All or nothing.** Every copy must hold the current value. If one does not, nothing is changed, and you are told
  which one.
- **Copies in variants count.** A `.env.local` or `api.env.staging` that holds the secret is updated with the rest.
- **Forgotten copies are named.** A key that holds the old value but has no `same-as` is left alone and reported, so you
  can link it. This looks at secrets of 8 characters or more.
- **A copy cannot be rotated on its own.** Asked to, envcharter names the source.

:::{important}
envcharter does not keep the old value. If you need it for a while, such as to verify sessions signed before the
rotation, save it first.
:::
