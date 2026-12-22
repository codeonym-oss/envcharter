# Add it to an existing project

You have an `.env.example`, or only an `.env`. There are two ways in.

## Draft a spec with init

```console
$ envcharter init .env.example
.spec.env: drafted from .env.example
```

`init` guesses a type for each value, and turns whatever may be a secret into a placeholder. From this example:

```env
PORT=3000
DATABASE_URL=postgresql://shop:hunter2@db:5432/shop
SESSION_SECRET=change-me
STRIPE_KEY=
LOG_FORMAT=
```

it drafts:

```env
# @env type=int
PORT=3000
# @env user-supplied type=url
DATABASE_URL=postgresql://shop:<CHANGE_ME:password>@db:5432/shop
# @env user-supplied
SESSION_SECRET=<CHANGE_ME:session-secret>
# @env user-supplied
STRIPE_KEY=
# @env nullable type=string
LOG_FORMAT=
```

:::{warning}
**Read the draft before you commit it.** A secret with an unusual name and an ordinary-looking value can stay in it.
Only you can be sure.
:::

Then improve it. The draft plays safe and calls every secret `user-supplied`:

1. Where a random value would do, replace `user-supplied` with rules: `SESSION_SECRET` becomes
   `# @env rotatable=self len=48 policy=alnum`.
2. Where a value repeats one from another file, [link it](../guide/linked-values.md) with `same-as=`.
3. Where a value may only be one of a few, list them with `one-of=`.

`init` never overwrites a spec. To see a draft without writing it, add `--stdout`.

## Or annotate the example you have

An `.env.example` with at least one `# @env` line **is** a spec. Add rules to it, key by key, and keep the file name
your team knows:

```env
# .env.example
# @env type=int
PORT=3000

# @env rotatable=self len=40
SESSION_SECRET=<CHANGE_ME>
```

`.env.sample`, `.env.template` and `.env.dist` work the same way. When a `.spec.env` exists too, it wins.

## Check what you have today

Your current env file is untouched by all this. See how it compares:

```console
$ envcharter check
.env:3: W-DRIFT PORT: differs from the spec's default
1 spec(s) and 1 env file(s) checked: 0 error(s), 1 warning(s)
```

To find env files that no spec describes yet:

```console
$ envcharter scan
.spec.env -> .env: 5 key(s), 0 without a directive, 0 placeholder(s) left
deploy/worker.env: no spec (envcharter init deploy/worker.env)
```

## Let git see the specs

Many projects ignore `*.env`, which hides specs as well. Check with `git status`, and make an exception:

```text
*.env
!*.spec.env
```

## Next

[Check in CI](../recipes/ci.md), so a broken spec cannot be merged.
