# Quickstart

You will describe the env files of a small shop: a database and an API that connects to it. Then envcharter creates
them.

You need the [command line](installation.md#command-line).

## 1. Write two specs

A spec is named after the env file it describes, with `.spec` added: `db.spec.env` describes `db.env`.

```{literalinclude} ../examples/shop/db.spec.env
:language: env
:caption: db.spec.env
```

```{literalinclude} ../examples/shop/api.spec.env
:language: env
:caption: api.spec.env
```

Each `# @env` line holds the rules of the key below it. `<CHANGE_ME>` marks what is still to be filled in. The part
after the colon in `<CHANGE_ME:stripe-dashboard>` tells a person where to find the value.

## 2. Generate the env files

```console
$ envcharter generate
api.env: created
api.env SESSION_SECRET: generated
db.env: created
db.env POSTGRES_PASSWORD: generated
api.env DATABASE_URL: copied from db.env:POSTGRES_PASSWORD
1 value(s) need a person: run envcharter fill
```

Both secrets are random, and the database password is already inside `DATABASE_URL`. New files can be read by you only.

## 3. Fill in the rest

Only one value is left: a key that Stripe issues, so nothing can generate it.

```console
$ envcharter fill
1 value(s) to fill. Leave an answer empty to skip it.

[1/1] STRIPE_KEY (stripe-dashboard)
  api.env STRIPE_KEY
> 
  ✗ STRIPE_KEY must be at least 20 characters, is 17
> 
```

An answer is checked before it is saved, and a secret is not shown while you type it.

## 4. Check

```console
$ envcharter check
2 spec(s) and 2 env file(s) checked: 0 error(s), 0 warning(s)
```

Now break something. Change the password in `db.env` by hand and check again:

```console
$ envcharter check
api.env:17: E-SAME DATABASE_URL: does not contain the value of db.env:POSTGRES_PASSWORD
2 spec(s) and 2 env file(s) checked: 1 error(s), 0 warning(s)
```

That is the error you would otherwise meet as "password authentication failed" at startup.

## 5. Commit the specs, ignore the env files

```{literalinclude} ../examples/shop/.gitignore
:language: text
:caption: .gitignore
```

A teammate who clones the project runs `envcharter generate` and `envcharter fill`, and has working env files.

## Next

- [Concepts](concepts.md): the five ideas behind all of this.
- [Writing a spec](../guide/writing-a-spec.md): the rules you can use.
- [Rotation](../guide/rotation.md): replace that password everywhere, with one command.
