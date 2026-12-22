# Use it in a monorepo

envcharter finds every spec below the folder you run it in, so there is nothing to register.

```text
shop/
├── infra/db.spec.env
├── apps/api/.spec.env
└── apps/web/.env.example
```

```console
$ envcharter scan
apps/api/.spec.env -> apps/api/.env: 6 key(s), 0 without a directive, 0 placeholder(s) left
apps/web/.env.example -> apps/web/.env: 3 key(s), 0 without a directive, env file missing
infra/db.spec.env -> infra/db.env: 3 key(s), 0 without a directive, 0 placeholder(s) left
```

It skips `.git`, `.hg`, `.svn`, `node_modules`, `.venv`, `venv` and `__pycache__`.

## Refer to a file in another folder

Paths start from the folder of the env file:

```env
# apps/api/.spec.env
# @env same-as=../../infra/db.env:POSTGRES_PASSWORD
DATABASE_URL=postgresql://shop:<CHANGE_ME>@db:5432/shop
```

An editor completes these paths for you.

## Work on one part

Give a folder, a spec or an env file:

```sh
envcharter check apps/api          # every spec below that folder
envcharter check apps/web/.env     # one env file
envcharter generate apps infra
```

:::{tip}
**Rotate from the root of the repository.** envcharter updates the copies it can find, and it looks below the folder you
run it in and the folder of the file you name.
:::

## Skip what a machine does not have

If a machine runs only some of the services, leave out the env files it does not have:

```sh
envcharter check --skip-absent
```
