# Check before each commit

With [pre-commit](https://pre-commit.com), add this to `.pre-commit-config.yaml`. pre-commit builds the program itself:

```yaml
repos:
  - repo: local
    hooks:
      - id: envcharter
        name: envcharter lint
        language: golang
        additional_dependencies: ["github.com/codeonym-oss/envcharter/cmd/envcharter@v0.1.0"]
        entry: envcharter lint
        files: '\.env(\.|$)'
        pass_filenames: false
```

```console
$ pre-commit run --all-files
envcharter lint..........................................................Failed
- hook id: envcharter
- exit code: 1

.spec.env:2: E-TYPE PORT: the spec's own default breaks its directive: not an integer
1 spec(s) checked: 1 error(s), 0 warning(s)
```

`pass_filenames: false` lets envcharter look at all specs, because a change in one can break a reference in another.

## Without pre-commit

Put this in `.git/hooks/pre-commit`, and make it executable:

```sh
#!/bin/sh
exec envcharter lint
```

## Keep env files out of git

A hook cannot undo a commit that others have pulled. Let `.gitignore` prevent it:

```text
*.env
*.env.*
!*.spec.env
!*.env.example
```
