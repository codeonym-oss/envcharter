# VS Code

Install [envcharter](https://marketplace.visualstudio.com/items?itemName=codeonym-oss.envcharter) from the Marketplace.
It includes the program, so there is nothing else to set up. Open a spec or an env file and it starts.

```sh
code --install-extension codeonym-oss.envcharter
```

## Findings as you type

The same checks as `envcharter check`, on text you have not saved yet. Here `api.env.local` overrides `api.env`, and is
checked against `api.spec.env`:

```{image} ../_static/vscode-findings.png
:alt: Two errors in api.env.local, underlined in the editor and listed in the Problems panel
```

When you change a value in one file, the files that copy it are checked again.

## Generate

**⟳ Generate** appears at the top of a spec whose env file does not exist, and **⟳ Complete** when keys or generated
values are missing. It does what [`envcharter generate`](../guide/generate-and-fill.md) does for that file.

## Rotate

**↻ Rotate** appears above a key with `rotatable=self` or `rotatable=service`, in the spec and in the env file. When a
service stores the secret too, it asks first:

```{image} ../_static/vscode-rotate-ask.png
:alt: A warning that the database stores the password too, with the buttons Rotate the files and Cancel
```

Every copy changes with it. The files stay open and unsaved, so you can look at the change, undo it, or save them all:

```{image} ../_static/vscode-rotated.png
:alt: After a rotation, db.env, api.env and worker.env are open with unsaved changes
```

:::{important}
Save **all** the changed files (**File › Save All**). Until then, the copies on disk disagree.
:::

## Completion

Type `# @env ` for the directives, `=` after one for its values, and `same-as=` for the keys of your other env files:

```{image} ../_static/vscode-completion.png
:alt: Completion after same-as= lists the keys of db.env
```

## Hover and navigation

- **Hover** over a key to read its rules in words. The value is never shown.
- **Go to Definition** ({kbd}`F12`) on a key in an env file opens its spec, and on a `same-as=` reference opens the
  source.

```{image} ../_static/vscode-hover.png
:alt: A tooltip that explains rotatable, len and policy for SESSION_SECRET
```

## Quick fixes

On a placeholder in an env file, open the light bulb ({kbd}`Ctrl+.`) to generate a secret, or to copy the value that
`same-as` names.

## Settings and commands

| | |
|---|---|
| Setting `envcharter.path` | Another `envcharter` program. Empty means the bundled one, or the one on your `PATH`. |
| Command **envcharter: Restart Language Server** | Start again, for example after you replaced that program. |

In a workspace you have not trusted, an `envcharter.path` set by the workspace is ignored, so a cloned repository
cannot make VS Code run its own program.

The extension works on files on disk. It needs VS Code 1.110 or later, and supports Linux, macOS and Windows on x64 and
ARM64.
