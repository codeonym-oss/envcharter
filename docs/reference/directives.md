# Directives

Everything you can write on a `# @env` line. A directive with a value is written `name=value`, without spaces. The
others are single words.

```env
# @env rotatable=self len=48 policy=alnum
SESSION_SECRET=<CHANGE_ME>
```

An unknown directive or value is the error [`E-SPEC`](findings.md#e-spec). It is never ignored.

## Presence

### `required`

`required=false`: the key may be absent. Keys are required by default.

```env
# @env required=false type=url
HTTP_PROXY=http://proxy:3128
```

### `nullable`

The value may be empty.

```env
# @env nullable
TABLE_PREFIX=
```

### `user-supplied`

Only a person can provide the value. An unfilled placeholder is a warning instead of an error, an empty value is
accepted, and `fill` hides what you type.

```env
# @env user-supplied min-len=20
STRIPE_KEY=<CHANGE_ME:stripe-dashboard>
```

### `fixed`

The spec's value is the value. Changing it is an error. For structure, such as a container's host name, not for settings.

```env
# @env fixed
POSTGRES_USER=shop
```

## Shape

### `type`

| Value | Accepts |
|---|---|
| `string` | Anything. The default |
| `int` | `42`, `-1` |
| `float` | `0.5`, `1e-3`, `42` |
| `boolean` | `true`, `false`, `1`, `0`, `yes`, `no`, in upper or lower case |
| `email` | `name@example.com` |
| `url` | A URL with a scheme: `redis://cache:6379` |
| `base-url` | A URL that does not end in `/` |
| `path` | An absolute path: `/var/lib/shop`, `C:\data` |

```env
# @env type=base-url
APP_URL=http://localhost:3000
```

### `one-of`

The allowed values, separated by commas, without spaces. Upper and lower case differ.

```env
# @env one-of=debug,info,warn,error
LOG_LEVEL=info
```

### `len`

`len=N`: exactly N characters. Cannot be combined with `min-len` or `max-len`.

### `min-len`

`min-len=N`: at least N characters.

### `max-len`

`max-len=N`: at most N characters.

```env
# @env min-len=16 max-len=64
API_TOKEN=<CHANGE_ME>
```

### `policy`

| Value | Accepts |
|---|---|
| `alnum` | `A-Z a-z 0-9` |
| `hex` | `0-9 a-f A-F` |
| `strong-password` | 10 characters or more, with at least 2 uppercase letters, 2 lowercase letters, 2 digits and 2 symbols |

`len`, `min-len` and `policy` also tell [`generate`](../guide/generate-and-fill.md#how-secrets-are-made) what to make.

## Relations

`FILE` is the path of an env file, relative to the folder of the env file being described. Leave it out for the same
file: `:KEY`. See [Linking values across files](../guide/linked-values.md).

### `same-as`

`same-as=FILE:KEY`: must equal that value. When the placeholder is only a part of the spec's value, must contain it.

```env
# @env same-as=db.env:POSTGRES_PASSWORD
DATABASE_URL=postgresql://shop:<CHANGE_ME>@db:5432/shop
```

### `differs-from`

`differs-from=FILE:KEY`: must not equal that value.

```env
# @env policy=strong-password differs-from=:POSTGRES_PASSWORD
REPLICATION_PASSWORD=<CHANGE_ME>
```

## Rotation

### `rotatable`

| Value | Meaning |
|---|---|
| `self` | Only env files hold it. Rotate freely |
| `service` | Something else stores a copy that must change too |
| `false` | Never rotate it automatically |

`self` and `service` need `len`, `min-len` or `policy`. The directive never changes how a value is checked. See
[Rotating secrets](../guide/rotation.md).

## The file line

One `# @env-file` line may stand before the first key. See [Layers and targets](../guide/layers.md).

### `target`

`target=PATH`: the env file this spec describes, relative to the spec. By default, the same name without `.spec`.

### `layer-on`

`layer-on=PATH`: the env file loaded before the target, relative to the target. A key that only repeats it is an error.

```env
# @env-file target=../deploy/api.env layer-on=common.env
```

## What cannot be combined

| | With | Because |
|---|---|---|
| `fixed` | `user-supplied`, `same-as`, `differs-from`, `nullable`, a placeholder | The value is already decided |
| `fixed` | `rotatable=self` or `service` | Rotating changes it |
| `user-supplied` | `same-as` | A copy is not supplied by a person |
| `user-supplied` | `rotatable=self` or `service` | The next value is issued elsewhere |
| `same-as` | `rotatable=self` or `service` | Rotate the source instead |
| `rotatable=self` or `service` | `one-of`, or a `type` other than `string` | Random characters would not fit |
| `len` | `min-len`, `max-len` | The length is already exact |

Each is an [`E-SPEC`](findings.md#e-spec) error that says which two contradict each other.
