# Layers and targets

The `# @env-file` line relates a whole spec to other files. Write it once, before the first key.

## A file loaded on top of another

Services often share a file:

```yaml
services:
  api:
    env_file: [common.env, api.env]
```

Tell envcharter that `api.env` is loaded after `common.env`:

```env
# api.spec.env
# @env-file layer-on=common.env

# @env type=int
PORT=8080
```

`layer-on` is the path of the env file loaded first, relative to the target.

Now a key that only repeats the base file is an error:

```console
$ envcharter lint
api.spec.env:4: E-LAYER LOG_LEVEL: repeats the file it is layered on: remove it, or add differs-from=common.env:LOG_LEVEL
```

A repeated value looks harmless, until someone changes it in `common.env` and `api` keeps the old one. Remove the copy.
If the two must have different values, say that instead:

```env
# @env policy=strong-password differs-from=common.env:ADMIN_PASSWORD
ADMIN_PASSWORD=<CHANGE_ME>
```

:::{note}
`layer-on` is about **repetition**. To let a personal file override a few values of the same service, you need no
setup: use a [variant](variants.md) such as `api.env.local`.
:::

## A target somewhere else

By default a spec describes the file next to it. `target=` names another, relative to the spec:

```env
# specs/api.spec.env
# @env-file target=../deploy/api.env

# @env type=int
PORT=8080
```

```console
$ envcharter generate
deploy/api.env: created
```

Paths in `same-as` and `differs-from` start from the folder of the **target**, here `deploy/`.
