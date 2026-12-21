# envcharter for VS Code

Highlighting, validation, completion and quick fixes for `*.spec.env` files and the env files they describe.

- **As you type:** the same findings as `envcharter check`, on unsaved text.
- **Generate** at the top of a file creates or completes the env file.
- **Rotate** above a rotatable key replaces the secret and every copy of it, and can be undone.
- **Completion** for directives, their values, and `same-as=` references to keys in other files.
- **Hover** on a key to read its rules. Values are never shown.
- **Go to definition** from an env file's key to its spec, and from a reference to its source.
- **Quick fixes** that generate a secret, or copy the value a `same-as=` names.

The `envcharter` program is bundled. To use another one, set `envcharter.path`.

The format and the command line are described in the [envcharter repository](https://github.com/codeonym-oss/envcharter).
