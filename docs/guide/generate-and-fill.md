# Generating and filling values

`generate` does everything a machine can. `fill` asks you for the rest.

## What generate does

For each spec, in this order:

1. **Creates the env file** when it does not exist, as a copy of the spec with its comments.
2. **Adds required keys** the file lacks, with the comments above them. This is what a teammate needs after you add a
   key to the spec.
3. **Generates secrets** for placeholders with `len=`, `min-len=` or `policy=`.
4. **Copies** `same-as` values whose source has one.

```console
$ envcharter generate
api.env STRIPE_WEBHOOK_SECRET: added
1 value(s) need a person: run envcharter fill
```

Run it as often as you like. **It never changes a value that is not a placeholder.** To see what it would do, add
`--dry-run`.

A key with `required=false` is in a file created from the spec, but is not added to a file that lacks it.

## How secrets are made

Characters come from the operating system's secure random generator.

| Rule | Characters | Length, unless you set one |
|---|---|---|
| none, or `policy=alnum` | letters and digits | 40 |
| `policy=hex` | `0-9 a-f` | 64 |
| `policy=strong-password` | letters, digits and `- . _ ~` | 24 |

`len=` sets the length exactly. `min-len=` raises it, and `max-len=` lowers it, when the usual length does not fit.

The symbols are limited to four that need no escaping in env files, URLs or shells, so a generated password can go
straight into a connection string.

For a secret outside any file:

```sh
envcharter secret                                # 40 letters and digits
envcharter secret --len 64 --policy hex
envcharter secret api.spec.env:SESSION_SECRET    # by the rules of that key
```

## Fill in the rest

```console
$ envcharter fill
2 value(s) to fill. Leave an answer empty to skip it.

[1/2] hostname
  api.env APP_URL = https://…
  web.env API_URL = https://…/api
> shop.example.com

[2/2] STRIPE_KEY (stripe-dashboard)
  api.env STRIPE_KEY
> 
```

- **One question per answer.** Placeholders with the same hint, such as `<CHANGE_ME:hostname>`, are asked once and
  filled everywhere. `user-supplied` keys are grouped by their name.
- **Checked at once.** An answer that breaks a rule is refused, with the reason.
- **Mistakes caught.** Answer `https://shop.example.com` above, and envcharter tells you to leave out the `https://`
  that the spec already has.
- **Saved after every answer**, so you can stop with {kbd}`Ctrl+C` and go on later.
- **Hidden while you type** when the key is `user-supplied`.

You can also open the env file in an editor and replace the placeholders by hand.

## How files are written

- A new env file can be read and written by its owner only (`0600`). An existing one keeps its permissions.
- A file is replaced in one step, so a crash cannot leave half of it.
- Comments, order, blank lines and line endings stay as they are.
