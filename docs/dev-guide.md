# Dev Guide

Tooling is managed with [mise](https://mise.jdx.dev). Run `mise install` to get Go and `cobra-cli`.

Shell aliases defined in `.mise.toml`:

| Alias    | Runs            |
| -------- | --------------- |
| `run`    | `go run .`      |
| `addcmd` | `cobra-cli add` |

## Creating a new command

```shell
cobra-cli add serve
cobra-cli add config
cobra-cli add create -p 'configCmd'
```

You'll notice that this final command has a -p flag. This is used to assign a parent command to the newly added command. In this case, we want to assign the "create" command to the "config" command. All commands have a default parent of rootCmd if not specified.
