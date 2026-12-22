# The envcharter format, version 1 (draft)

An env file says what the values are. A **spec** says what they must be. This document defines the spec's format, independently of the `envcharter` program. The cases in [`conformance/`](https://github.com/codeonym-oss/envcharter/tree/main/conformance) show the findings each rule produces.

## Files

A spec is a file named `*.spec.env`. It describes one env file, its **target**:

| Spec | Target |
|---|---|
| `.spec.env` | `.env` |
| `ui.spec.env` | `ui.env` |
| `ui.prod.spec.env` | `ui.prod.env` |

The spec is committed. The target usually is not.

### Env files

An env file is named `NAME.env`, or `NAME.env` with suffixes: `.env`, `ui.env`, `.env.local`, `ui.env.production.local`. `NAME` can be empty. Endings that say the file is something else do not count, such as `.env.bak`, `.env.vault` or `vite.env.ts`.

### Variants

A variant overrides some keys of another env file. Its name has one more part, before or after `.env`:

| Variant | Overrides |
|---|---|
| `.env.local`, `.local.env` | `.env` |
| `ui.env.staging`, `ui.staging.env` | `ui.env` |
| `.env.production.local` | `.env.production`, or `.env` when that has no spec |

A variant without a spec of its own is checked against the spec of the file it overrides. Every key it holds must follow the rules. It may leave keys out, and it may change defaults. A reference to a key of the same file that the variant does not hold reads the overridden file.

### Templates

`.example`, `.sample`, `.template` and `.dist` after an env file's name mark a template. A template with at least one directive line is a spec: `.env.example` describes `.env`, and `ui.env.local.example` describes `ui.env.local`. A `*.spec.env` for the same file replaces it. A template without directives is ignored.

A spec is itself a valid env file, so a target can start as a copy of it, comments included.

## Lines

- A line is blank, a comment (`#` first), or `KEY=value`, optionally after `export`.
- `KEY` matches `[A-Za-z_][A-Za-z0-9_]*`. There are no spaces around `=`.
- A value may be bare, in single quotes or in double quotes. The quotes are not part of the value.
- A value stays on one line.
- When a key is assigned twice, the last one wins (`W-DUPLICATE`).

Env file readers disagree on some values. These are `E-PARSE` errors, because the program would receive something other than what the file says:

| Written | What goes wrong |
|---|---|
| `A=pa$HOME`, `A="pa${HOME}"` | docker compose replaces it from the shell. Use single quotes. |
| `A=value # note` | The value ends at ` #` for some readers. |
| `A=#value` | Some readers see a comment. |
| `A="a"b` | docker compose drops the `b`. |
| `A="a\nb"` | docker compose reads an escape. Use single quotes. |
| `A="a` | docker compose refuses the whole file, or reads on into the next lines. |

`$$` is allowed: it is how docker compose spells a literal `$`.

## Placeholders

`<CHANGE_ME>` or `<CHANGE_ME:hint>` marks what is still to be filled in. It disappears when someone does the work. The hint says where to get the value, not what it must look like.

It can be a part of a value. What is around it is already correct:

```
DATABASE_URL=postgresql://ui:<CHANGE_ME:db-password>@db:5432/app
```

## Directives

A `# @env` line applies to the next key. Blank lines and comments may stand between them. A directive has its own line, never the end of a value's line. A key has at most one.

```
# @env rotatable=self min-len=32
SESSION_SECRET=<CHANGE_ME>
```

| Directive | Meaning |
|---|---|
| `required=false` | The key may be absent. Declared keys are required by default. |
| `nullable` | An empty value is valid. |
| `user-supplied` | Only a person can provide the value, such as a vendor's API key. |
| `fixed` | The spec's value is the value. |
| `len=N`, `min-len=N`, `max-len=N` | Length in characters. |
| `type=T` | `string`, `int`, `float`, `boolean`, `email`, `url`, `base-url` (no slash at the end) or `path` (absolute). |
| `one-of=a,b,c` | The allowed values. |
| `policy=P` | `alnum`, `hex`, or `strong-password` (10 characters or more, with 2 uppercase letters, 2 lowercase letters, 2 digits and 2 symbols). |
| `same-as=FILE:KEY` | Must equal that value. |
| `differs-from=FILE:KEY` | Must not equal that value. |
| `rotatable=M` | How the value may be rotated. |

An unknown directive or value is an error (`E-SPEC`), never ignored: a typo must not switch a check off.

### The state of a key

| In the target | Finding |
|---|---|
| absent | `E-MISSING`, unless `required=false` |
| empty | `E-EMPTY`, unless `nullable` or `user-supplied` |
| still a placeholder | `E-TOKEN`; with `user-supplied`, or a `same-as` that leads to such a key, `W-SUPPLY` |
| not in the spec | `W-ORPHAN` |

A placeholder is reported once, without its length or type.

`required=false` asks whether the key may be absent. `user-supplied` asks who can fill it. A key can be either, both or neither.

### `fixed` and defaults

A value in the spec without a placeholder is a default. Changing it gives `W-DRIFT`, which is only advice. With `fixed` it gives `E-FIXED`. Use `fixed` for structure, such as a container's hostname, where a change breaks the system instead of configuring it.

### References

`FILE` is the path of an env file, not of its spec, relative to the folder of the target. An empty `FILE` means the same file: `same-as=:KEY`.

When the spec's value is only a placeholder, `same-as` means *equal*. When the placeholder is a part of the value, it means *contains*:

```
# @env same-as=db.env:UI_PASSWORD
DATABASE_URL=postgresql://ui:<CHANGE_ME>@db:5432/app
```

The copy names its source, never the other way round, so a new copy never needs a change at the source. A reference that cannot be read is an error, not a pass.

### `rotatable`

| Mode | Meaning |
|---|---|
| `self` | This file holds the only copy. |
| `service` | Something else, such as a database, stores a copy that must change too. |
| `false` | Never rotate it automatically. |

A rotation changes the key and every `same-as` copy of it together. If one copy does not hold the current value, the tool must change nothing. For `service`, it must say that the service needs the new value too, before it changes a file.

`rotatable` never changes how a value is judged. `self` and `service` need `len`, `min-len` or `policy`, so that a tool can make the next value.

### Contradictions

These combinations are `E-SPEC`:

- `fixed` with `user-supplied`, `same-as`, `differs-from`, `nullable`, `rotatable=self|service`, or a placeholder
- `user-supplied` with `same-as` or `rotatable=self|service`
- `rotatable=self|service` with `same-as`, `one-of`, or a type other than `string`
- lengths that exclude each other or the policy
- a `same-as` that leads back to itself
- an empty default without `nullable` or `user-supplied`

## The file line

One `# @env-file` line, before the first key, relates the spec to other files:

| Directive | Meaning |
|---|---|
| `target=PATH` | The env file this spec describes, relative to the spec. |
| `layer-on=PATH` | The env file loaded before the target, relative to the target. |

With `layer-on`, a key that repeats the base's value is `E-LAYER`: a copy has no reason to stay equal, and nothing would notice when it stops. Remove it, or say that the two must differ with `differs-from=BASE:KEY`.

## Findings

`E-` codes fail a run. `W-` codes do not. **A finding never shows a value**, because findings end up in logs and tickets.

| Code | Meaning |
|---|---|
| `E-MISSING` | Declared in the spec, absent from the env file |
| `E-NOFILE` | The env file a spec describes does not exist |
| `E-TOKEN` | Still holds a `<CHANGE_ME>` placeholder |
| `E-EMPTY` | Empty, and not marked nullable |
| `E-LEN` | Wrong length |
| `E-TYPE` | Wrong type |
| `E-ONE-OF` | Not one of the allowed values |
| `E-POLICY` | Fails a named policy |
| `E-SAME` | Does not match the value it must equal |
| `E-DIFF` | Matches a value it must differ from |
| `E-FIXED` | Changed from the spec's value, which is not a setting |
| `E-SPEC` | The spec itself is malformed or contradicts itself |
| `E-REF` | A reference names a key its spec does not declare |
| `E-LAYER` | Repeats its base file verbatim |
| `E-PARSE` | Env file readers disagree about what this line means |
| `W-SUPPLY` | Still the placeholder, and only a person can supply it |
| `W-ORPHAN` | Present in the env file, not declared in the spec |
| `W-DRIFT` | Differs from the spec's default |
| `W-DUPLICATE` | Assigned more than once; the last one wins |
| `W-SYNTAX` | Not a KEY=value line; ignored |
| `W-REF` | A reference names a file no spec describes |
