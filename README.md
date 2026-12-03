# goot

## Dev Guide

### Creating a new command

```shell
cobra-cli add serve
cobra-cli add config
cobra-cli add create -p 'configCmd'
```

You'll notice that this final command has a -p flag. This is used to assign a parent command to the newly added command. In this case, we want to assign the "create" command to the "config" command. All commands have a default parent of rootCmd if not specified.