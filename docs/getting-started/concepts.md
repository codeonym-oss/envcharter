# Concepts

Five ideas explain everything envcharter does.

## Spec and target

A **spec** says what the values must be, and is committed. Its **target** is the env file it describes, which holds the
real values and usually is not committed.

| Spec | Target |
|---|---|
| `.spec.env` | `.env` |
| `api.spec.env` | `api.env` |
| `.env.example` with `# @env` lines | `.env` |

A spec is itself a valid env file. That is why a target can start as a copy of it, comments included, and why the rules
are still next to the value when you open the file months later.

## Directive

A `# @env` line holds the rules of the next key. Each word is a **directive**:

```env
# @env rotatable=self len=48 policy=alnum
SESSION_SECRET=<CHANGE_ME>
```

A misspelled directive is an error, never ignored: a typo must not switch a check off. See
[all directives](../reference/directives.md).

## Placeholder and default

What stands after `=` in a spec is one of two things:

- A **placeholder**, `<CHANGE_ME>` or `<CHANGE_ME:hint>`: someone or something has to fill this in.
- A **default**: any other value. An env file may change it, which gives a warning, unless the key is `fixed`.

A placeholder can be a part of a value. What surrounds it is already right:

```env
DATABASE_URL=postgresql://shop:<CHANGE_ME>@db:5432/shop
```

## Who fills a value

Every placeholder is filled by exactly one of three:

| Rules | Filled by |
|---|---|
| `len=`, `min-len=` or `policy=` | `envcharter generate`, with random characters |
| `same-as=FILE:KEY` | `envcharter generate`, with a copy |
| `user-supplied`, or none of the above | You, with `envcharter fill` or in an editor |

## Finding

A **finding** is one problem at one place, with a stable code. `E-` codes are errors and make `check` fail. `W-` codes
are warnings. A finding never shows the value itself.

```text
api.env:17: E-SAME DATABASE_URL: does not contain the value of db.env:POSTGRES_PASSWORD
```

See [all findings](../reference/findings.md).

## How the commands fit together

```text
 api.spec.env ──lint──▶ is the contract itself sound?          CI, no secrets needed
      │
   generate ──▶ api.env ──fill──▶ api.env, complete            your machine, a server
                   │
                 check ──▶ does the file keep the contract?    before every start
                   │
                 rotate ──▶ a new secret, in every copy        when a secret leaks or ages
```
