# JetBrains IDEs

The plugin works in PyCharm, IntelliJ IDEA, GoLand, WebStorm and the other IDEs of version **2026.2 or later**. It
includes the program for every platform.

## Install

1. Open **Settings › Plugins › Marketplace** and search for `envcharter`.
2. Click **Install**, and restart the IDE if it asks.

It is also on the [JetBrains Marketplace](https://plugins.jetbrains.com/plugin/37594-envcharter) website.

Without the Marketplace, download `envcharter-jetbrains-<version>.zip` from the
[latest release](https://github.com/codeonym-oss/envcharter/releases/latest). Do not unpack it. In
**Settings › Plugins**, click **⚙**, choose **Install Plugin from Disk…**, and pick the zip.

For colors on keys and values, also install the *.env files support* plugin. envcharter works with or without it.

## What you get

- **Findings** in the editor and in the Problems tool window, on text you have not saved yet.
- **Generate** at the top of a spec, and **Rotate** above each rotatable key, as in-editor actions. A rotation can be
  undone.
- **Completion** for directives, their values, and `same-as=` references to other files.
- **Quick documentation** on a key, which explains its rules and never shows the value.
- **Go to declaration** from a key to its spec, and from a reference to its source.
- **Quick fixes** ({kbd}`Alt+Enter`) that generate a secret or copy the value `same-as` names.

What each of these does is described on the [VS Code page](vscode.md): both editors talk to the same
[language server](../reference/language-server.md).

:::{important}
After a rotation, save **all** the changed files (**File › Save All**).
:::

## Files the plugin opens on

`.env`, `*.env` and `*.spec.env` always work. Names with a suffix, such as `.env.local` or `.env.example`, are
recognized when the *.env files support* plugin is installed.
