# goot

[![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Powered by svu](https://img.shields.io/badge/powered%20by-svu-blue)](https://github.com/caarlos0/svu)
[![Built with Charm](https://img.shields.io/badge/built%20with-Charm-ff5fd2)](https://charm.land)

A small Git helper CLI for conventional commits and semver tags.

- `goot commit` walks you through writing a [conventional commit](https://www.conventionalcommits.org).
- `goot tag` creates the next semver tag, either derived from your commit history or bumped explicitly, and optionally pushes it.

Version calculation is powered by [svu](https://github.com/caarlos0/svu).

Terminal UI is powered by [Charm](https://charm.land).

## Install

With [mise](https://mise.jdx.dev):

```shell
mise use -g go:github.com/bkenks/goot
```

With Go:

```shell
go install github.com/bkenks/goot@latest
```

Requires `git` on your `PATH`.

## Usage

### `goot commit`

Interactively builds a commit message in the form `type(scope): summary`.

1. If nothing is staged, asks whether to stage everything (`git add .`).
2. Prompts for a type (`fix`, `feat`, `docs`, `style`, `refactor`, `test`, `chore`, `revert`) and an optional scope.
3. Prompts for a summary (required) and optional details, which become the commit body.
4. Confirms, then runs `git commit`. Hooks and signing prompts work as usual.

### `goot tag`

| Command             | Description                                                    |
| ------------------- | -------------------------------------------------------------- |
| `goot tag current`  | Print the current version tag                                  |
| `goot tag bump`     | Create the next tag based on conventional commits since the last tag |
| `goot tag major`    | Create a tag with the major version incremented                |
| `goot tag minor`    | Create a tag with the minor version incremented                |
| `goot tag patch`    | Create a tag with the patch version incremented                |

`bump`, `major`, `minor` and `patch` show the version change (for example `v1.2.3 → v1.3.0`), ask for confirmation, create an annotated tag, and then ask whether to push it to `origin`.

`goot tag bump` exits with an error if no commits since the last tag warrant a version bump.

#### Flags

| Flag           | Description                                  |
| -------------- | -------------------------------------------- |
| `--push`       | Push the tag to `origin` without prompting   |
| `--push=false` | Skip the push without prompting              |

## Configuration

goot reads an optional YAML config file from the current directory or, failing that, the repository root. The first file found is used, in this order:

`.goot.yml`, `.goot.yaml`, `goot.yml`, `goot.yaml`, `.svu.yml`, `.svu.yaml`, `svu.yml`, `svu.yaml`

All of these use svu's key names, so an existing svu config works as is.

| Key             | Applies to     | Description                                                     |
| --------------- | -------------- | --------------------------------------------------------------- |
| `tag.prefix`    | all commands   | Tag prefix, such as `v`                                         |
| `tag.pattern`   | all commands   | Only consider tags matching this glob pattern                   |
| `tag.mode`      | all commands   | `current` (tags on the current branch) or `all` (all branches)  |
| `prerelease`    | all commands   | Prerelease suffix to add to the version                         |
| `metadata`      | all commands   | Build metadata to add to the version                            |
| `v0`            | `bump` only    | Stay on `v0`, so breaking changes don't bump to `v1`            |
| `always`        | `bump` only    | Bump at least a patch even if no commit calls for it            |
| `log.directory` | `bump` only    | Only consider commits that touch these directories              |

Example:

```yaml
tag:
  prefix: v
  mode: current
v0: true
log:
  directory:
    - cmd
    - internal
```

## Development

See the [dev guide](docs/dev-guide.md).

## Credits

goot is a thin layer over other people's work:

- [svu](https://github.com/caarlos0/svu) by Carlos Alexandro Becker does all of the version calculation.
- [Charm](https://charm.land) provides the terminal UI: [huh](https://github.com/charmbracelet/huh) for the prompts and [log](https://github.com/charmbracelet/log) for output.
- [Cobra](https://github.com/spf13/cobra) and [Viper](https://github.com/spf13/viper) handle the commands and configuration.
