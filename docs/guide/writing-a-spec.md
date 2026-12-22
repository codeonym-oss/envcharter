# Writing a spec

A spec is an env file with a `# @env` line above each key. This page goes through the rules by what you want to say.
For the exact definition of each, see the [directives reference](../reference/directives.md).

## The basics

```env
# Shown to whoever opens the file. Write what the value is for.
# @env type=int
PORT=3000
```

- The `# @env` line applies to the **next key**. Other comments and blank lines may stand between them.
- A key has at most one `# @env` line, with as many directives as you need, separated by spaces.
- A key without one is still declared: it must be present, and must not be empty.

## "It has this shape"

::::{grid} 1 1 2 2
:gutter: 2

:::{grid-item}
```env
# @env type=int
PORT=3000

# @env type=boolean
DEBUG=false

# @env type=email
ADMIN_EMAIL=admin@example.com
```
:::

:::{grid-item}
```env
# @env type=base-url
APP_URL=http://localhost:3000

# @env type=path
DATA_DIR=/var/lib/shop

# @env one-of=debug,info,warn,error
LOG_LEVEL=info
```
:::

::::

Use `base-url` instead of `url` when your code appends paths: it refuses a trailing slash, the usual cause of
`https://example.com//api`.

## "It is a secret"

Say how it should look, and envcharter can make it:

```env
# @env len=48 policy=alnum
SESSION_SECRET=<CHANGE_ME>

# @env min-len=32 policy=hex
ENCRYPTION_KEY=<CHANGE_ME>

# @env policy=strong-password
ADMIN_PASSWORD=<CHANGE_ME>
```

Add `rotatable=` when it is also safe to [replace later](rotation.md).

## "Only a person can get it"

```env
# @env user-supplied min-len=20
STRIPE_KEY=<CHANGE_ME:stripe-dashboard>
```

`user-supplied` changes two things. An unfilled value is a warning instead of an error, so a teammate without a Stripe
account can still work. An empty value is accepted too: it means "not using this".

Put a **hint** in the placeholder: where to get the value, not what it looks like. `fill` shows it.

## "It may be missing or empty"

These answer different questions:

| | The key may be absent | The value may be empty |
|---|---|---|
| (no directive) | no | no |
| `required=false` | **yes** | no |
| `nullable` | no | **yes** |
| `required=false nullable` | **yes** | **yes** |

```env
# @env required=false type=url
HTTP_PROXY=http://proxy:3128

# @env nullable
TABLE_PREFIX=
```

## "Do not change this"

A default is only a suggestion: a different value gives the warning `W-DRIFT`. When a change would break the system
instead of configuring it, pin the value:

```env
# @env fixed
POSTGRES_USER=shop
```

Now a change is the error `E-FIXED`.

## "It depends on another value"

`same-as=` and `differs-from=` compare with a key in this or another file. See
[Linking values across files](linked-values.md).

```env
# @env same-as=db.env:POSTGRES_PASSWORD
DATABASE_URL=postgresql://shop:<CHANGE_ME>@db:5432/shop
```

## Check your work

```console
$ envcharter lint
2 spec(s) checked: 0 error(s), 0 warning(s)
```

`lint` reads only the specs. It finds typos, defaults that break their own rules, references that lead nowhere, and
rules that contradict each other:

```console
$ envcharter lint
.spec.env:1: E-SPEC PORT: unknown directive "tpye"
.spec.env:4: E-SPEC DB_USER: fixed contradicts user-supplied: the spec already holds the value
```

In an [editor](../editors/vscode.md) you see the same while you type.
