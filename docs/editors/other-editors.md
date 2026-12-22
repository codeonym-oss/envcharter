# Other editors

Any editor with support for the Language Server Protocol can use envcharter. Install the
[command line](../getting-started/installation.md#command-line), then tell the editor to run `envcharter lsp` for env
files. The server talks over standard input and output, and needs no settings.

## Neovim

Version 0.11 or later:

```lua
vim.filetype.add({
  pattern = {
    ['.*%.env'] = 'dotenv',
    ['.*%.env%..*'] = 'dotenv',
  },
})

vim.lsp.config('envcharter', {
  cmd = { 'envcharter', 'lsp' },
  filetypes = { 'dotenv' },
  root_markers = { '.git' },
})
vim.lsp.enable('envcharter')
```

If you use tree-sitter colors, tell Neovim that these files look like shell:

```lua
vim.treesitter.language.register('bash', 'dotenv')
```

**Generate** and **Rotate** are code lenses. Run the one on the cursor's line with `:lua vim.lsp.codelens.run()`.

## Helix

In `~/.config/helix/languages.toml`:

```toml
[language-server.envcharter]
command = "envcharter"
args = ["lsp"]

[[language]]
name = "dotenv"
scope = "source.dotenv"
file-types = [{ glob = "*.env" }, { glob = "*.env.*" }]
comment-token = "#"
grammar = "bash"
language-servers = ["envcharter"]
```

`hx --health dotenv` shows whether Helix finds the program.

## Anything else

| Setting | Value |
|---|---|
| Command | `envcharter lsp` |
| Transport | standard input and output |
| Files | `*.env` and `*.env.*` |

The server decides by itself which of those names are env files, so a broad pattern does no harm. For what it supports,
see the [language server reference](../reference/language-server.md).
