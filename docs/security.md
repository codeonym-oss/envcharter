# Security

envcharter works on files full of secrets. This is what it does with them, and what it leaves to you.

## What it promises

- **No network.** The program never connects to anything: no telemetry, no update check.
- **No values in findings.** Not in the terminal, not in JSON, not in editor messages or tooltips. Only the key, the
  place and the rule.
- **Hidden input.** `fill` does not show what you type for a `user-supplied` key.
- **Real randomness.** Secrets come from the operating system's secure generator.
- **Private files.** A new env file can be read by its owner only (`0600`). An existing one keeps its permissions.
- **No half-written files.** A file is replaced in one step.

`envcharter secret` prints a secret, because that is its job.

## What it does not do

- **It does not encrypt.** Env files stay plain text on disk.
- **It is not a secret manager.** It does not store, share or audit secrets, and does not load them into your program.
- **It does not scan git.** It cannot tell you that a secret was committed.
- **It cannot be sure about a draft.** `init` replaces what looks like a secret. Read the result before you commit it.

## What to commit

| File | Commit it? |
|---|---|
| `*.spec.env`, an annotated `.env.example` | Yes. They hold rules, defaults and placeholders |
| `.env`, `api.env`, `.env.local` | No |

A default in a spec is public to everyone who can read the repository. Never use a real secret as one.

## After a leak

1. Rotate the secret: [`envcharter rotate`](guide/rotation.md), or at the vendor for a `user-supplied` one.
2. Restart what uses it.
3. Only then clean up where it leaked. A secret that was public stays public.

## Report a vulnerability

Do not open a public issue. Report it
[privately on GitHub](https://github.com/codeonym-oss/envcharter/security/advisories/new).
