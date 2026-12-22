# Language server

`envcharter lsp` speaks the [Language Server Protocol](https://microsoft.github.io/language-server-protocol/) over
standard input and output. The VS Code extension and the JetBrains plugin are thin clients of it, and hold no rules of
their own. To connect another editor, see [Other editors](../editors/other-editors.md).

## What it supports

| Feature | Used for |
|---|---|
| Diagnostics | [Findings](findings.md), on unsaved text |
| Completion | Directives, their values, and references. Triggered by `@`, a space, `=` and `:` |
| Hover | The rules of a key, never its value |
| Go to definition | From a key to its spec, and from a reference to its source |
| Code actions | Quick fixes that generate a secret or copy a `same-as` value |
| Code lenses | Generate, Complete and Rotate |
| Semantic tokens | Colors for directives and placeholders |

It watches the env files of the workspace, when the editor supports that, so a change made outside the editor is noticed.

## Commands

The code lenses run these commands. A client can call them with `workspace/executeCommand`:

| Command | Arguments |
|---|---|
| `envcharter.generate` | the path of a spec |
| `envcharter.rotate` | the path of an env file, and a key |

Changes to existing files are sent to the editor as edits, so they can be undone, and saving them is up to you. Only a
new env file is written by the server itself, so that it is private from the start.

For a `rotatable=service` key, the server asks for a confirmation through `window/showMessageRequest`. A client that
cannot show it cannot rotate such a key.
