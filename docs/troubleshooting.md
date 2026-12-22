# Troubleshooting

For a code such as `E-SAME`, see [Findings](reference/findings.md). This page is about the rest.

## "no spec found"

envcharter looks for `*.spec.env`, and for templates such as `.env.example` that have at least one `# @env` line, below
the current folder. Run `envcharter scan` to see what it finds, or `envcharter init` to draft a first spec.

## "no spec describes api.env.bak"

The file has no spec of its own, and its name does not lead to one. See [File names](reference/file-names.md).

## git does not show my spec

`.gitignore` probably has `*.env`, which matches `api.spec.env` too. Add `!*.spec.env` below it.

`git check-ignore -v api.spec.env` names the line responsible.

## generate does not fill a value

`generate` fills a placeholder only when something says what to put there. It needs `len=`, `min-len=` or `policy=`, or
a `same-as=` whose source already has a value. Everything else is for `envcharter fill`.

A placeholder inside a larger value, such as a password in a URL, is never generated in place. Put the password in a key
of its own, and link it with [`same-as`](guide/linked-values.md#part-of-a-larger-value).

## "does not hold the current value"

`rotate` found a copy that does not match, and changed nothing. Run `envcharter check`: it reports the copy as `E-SAME`.
Fix it, then rotate again.

Also make sure that the copy's `same-as` names the source itself, and not another copy.

## The new password does not work

- The program still has the old one: env files are read when it starts. Restart it.
- A service such as Postgres keeps its own copy. See [Rotate a Postgres password](recipes/rotate-postgres.md).
- After a rotation in an editor, not all files were saved. `envcharter check` reports `E-SAME`.

## Nothing happens in VS Code

1. Look at the language in the status bar. It should say *Env Spec* or *Dotenv*. If not, click it and choose one.
2. Run **envcharter: Restart Language Server** from the command palette.
3. Open **View › Output** and choose *envcharter* for the server's messages.

If you set `envcharter.path`, check that this program runs: `envcharter version`.

## Nothing happens in a JetBrains IDE

The plugin needs version 2026.2 or later. For names such as `.env.local`, it also needs the *.env files support* plugin.

## Still stuck

[Open an issue](https://github.com/codeonym-oss/envcharter/issues/new/choose) with the output of `envcharter version`,
the spec, and the command. **Never paste a real env file.**
