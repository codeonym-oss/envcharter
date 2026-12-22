# Linking values across files

The same password often lives in two files: once for the database, once inside a connection string. Nothing keeps them
equal, until you say that they must be.

## Equal to another value

```env
# worker.spec.env
# @env same-as=api.env:SESSION_SECRET
SESSION_SECRET=<CHANGE_ME>
```

The reference is `FILE:KEY`. `FILE` is the **env file**, not its spec, and its path starts from the folder of the env
file you are describing. For a key in the same file, leave it out: `same-as=:OTHER_KEY`.

## Part of a larger value

When the placeholder is only a part of the value, the rule means *contains*:

```env
# api.spec.env
# @env same-as=db.env:POSTGRES_PASSWORD
DATABASE_URL=postgresql://shop:<CHANGE_ME>@db:5432/shop
```

`generate` puts the password where the placeholder is. `check` then verifies that the URL still contains it, and leaves
you free to change the host or the database name.

## What you get

`````{list-table}
:header-rows: 1

* - Command
  - With `same-as`
* - `generate`
  - Copies the value, and follows a chain of copies to its source.
* - `check`
  - Reports `E-SAME` when the copy and the source differ.
* - `rotate`
  - Changes the source and all of its copies together.
* - Editors
  - Complete the reference, jump to the source, and offer to copy the value.
`````

## Point the copy at the source

Always write `same-as` on the copy. The source does not know who copies it, so a new service that needs the password is
one more line in its own spec, and nothing else changes.

A copy can have copies of its own. When a worker needs the same connection string as the API, copy the whole value:

```env
# worker.spec.env
# @env same-as=api.env:DATABASE_URL
DATABASE_URL=<CHANGE_ME>
```

A rotation of the password then changes `api.env`, and `worker.env` with it.

## Must be different

```env
# @env policy=strong-password differs-from=:POSTGRES_PASSWORD
REPLICATION_PASSWORD=<CHANGE_ME>
```

Use it where reusing a secret would be a mistake, such as two databases or two environments. A match is `E-DIFF`.

## When a reference cannot be followed

A check that cannot be made is never reported as passed:

| Finding | Why |
|---|---|
| `E-REF` | The other spec does not declare that key. Usually a typo. |
| `W-REF` | No spec describes the other file, so `lint` cannot tell whether the key exists. |
| `E-SAME`, "cannot read" | The other env file, or the key in it, does not exist on this machine. |
| `E-SPEC` | The references form a circle, so the value has no source. |
