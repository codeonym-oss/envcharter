# Installation

envcharter is one program with no dependencies. The editor plugins include it, so if you only work in an editor, install
the plugin and skip the rest.

## Editors

::::{tab-set}

:::{tab-item} VS Code
Install [envcharter](https://marketplace.visualstudio.com/items?itemName=codeonym-oss.envcharter) from the Marketplace,
or run:

```sh
code --install-extension codeonym-oss.envcharter
```
:::

:::{tab-item} JetBrains IDEs
Download `envcharter-jetbrains-<version>.zip` from the
[latest release](https://github.com/codeonym-oss/envcharter/releases/latest). Then open **Settings › Plugins**, click
**⚙**, and choose **Install Plugin from Disk…**. It needs version 2026.2 or later.
:::

:::{tab-item} Others
Install the command line below, then connect your editor to its [language server](../editors/other-editors.md).
:::

::::

## Command line

::::{tab-set}

:::{tab-item} Linux
```sh
curl -fsSLo envcharter https://github.com/codeonym-oss/envcharter/releases/latest/download/envcharter-linux-amd64
chmod +x envcharter
sudo mv envcharter /usr/local/bin/
```

On an ARM machine, use `envcharter-linux-arm64`.
:::

:::{tab-item} macOS
```sh
curl -fsSLo envcharter https://github.com/codeonym-oss/envcharter/releases/latest/download/envcharter-darwin-arm64
chmod +x envcharter
sudo mv envcharter /usr/local/bin/
```

On an Intel Mac, use `envcharter-darwin-amd64`.
:::

:::{tab-item} Windows
```powershell
curl.exe -fsSLo envcharter.exe https://github.com/codeonym-oss/envcharter/releases/latest/download/envcharter-windows-amd64.exe
```

Move `envcharter.exe` to a folder on your `PATH`. On an ARM machine, use `envcharter-windows-arm64.exe`.
:::

:::{tab-item} Go
With Go 1.26 or later:

```sh
go install github.com/codeonym-oss/envcharter/cmd/envcharter@latest
```
:::

::::

Check that it runs:

```sh
envcharter version
```

## Verify a download

Every release has a `SHA256SUMS` file. Run this next to the file you downloaded, before you rename it:

```sh
curl -fsSLO https://github.com/codeonym-oss/envcharter/releases/latest/download/SHA256SUMS
sha256sum --check --ignore-missing SHA256SUMS
```

On macOS, use `shasum -a 256` in place of `sha256sum`.

## Next

[Quickstart](quickstart.md): from specs to complete env files.
