# Use it with docker compose

docker compose reads the env files. envcharter makes sure they are right before it does. Neither knows about the other.

## One file per service

```yaml
# compose.yaml
services:
  db:
    image: postgres:18
    env_file: db.env
  api:
    build: .
    env_file: api.env
    depends_on: [db]
```

```text
shop/
├── compose.yaml
├── db.spec.env      committed
├── db.env           ignored
├── api.spec.env     committed
└── api.env          ignored
```

Each service sees only its own values, and [`same-as`](../guide/linked-values.md) keeps the shared password equal:

```{literalinclude} ../examples/shop/db.spec.env
:language: env
:caption: db.spec.env
```

```{literalinclude} ../examples/shop/api.spec.env
:language: env
:caption: api.spec.env
:lines: 16-17
```

## Start only when the files are right

```sh
envcharter check && docker compose up -d
```

In a Makefile:

```make
up: env
	docker compose up -d

env:
	envcharter generate
	envcharter check
```

`make up` now works on a fresh clone, except for the values only a person can supply.

## Mind the project's own .env

docker compose also reads `.env` next to `compose.yaml`, to fill in `${VARIABLE}` inside the YAML. It is an env file
like any other, so describe it with `.spec.env`:

```env
# .spec.env
# @env one-of=dev,prod
COMPOSE_PROFILES=dev

# @env type=int
API_PORT=3000
```

## Dollar signs

docker compose replaces `$NAME` in env files. envcharter reports such values as `E-PARSE`. See
[Values that change on the way](../guide/safe-values.md).
