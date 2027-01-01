# Contributing

## Setup

You need the Go version in [go.mod](go.mod) or newer. Everything else runs
through [Mage](https://magefile.org); `mage -l` lists all targets.

```sh
go install github.com/magefile/mage@v1.17.2
mage setup
mage serve   # preview the example theme
```

## Before opening a pull request

```sh
mage check
```

That checks formatting, vets, tests, and validates and builds the example theme.
CI runs the same command on Linux and Windows. `mage fmtfix` fixes formatting.
Need another check? Add it to `magefiles/magefile.go`, not to the workflow.

- Add a test for every behaviour you change. Tests sit next to the code.
- Never commit a theme or store data that isn't yours to share. Write a small
  template that shows the problem instead.
- If Tebex doesn't document something, don't guess silently: return an error or
  list it under "Known limits" in the README.

## Where things are

| Path | What |
| --- | --- |
| `.` | The template engine: lexer, parser, evaluation. Knows nothing about Tebex |
| `tebextheme/` | Tebex filters and functions |
| `tebexruntime/` | Browser script for baskets and checkout on a compiled site |
| `ssg/` | Turning a theme into static files, and the preview server |
| `cmd/sapling/` | The command-line tool |
| `example/` | A complete theme, also used by CI |

## Maintaining

Everything needed to run this project is in this repository and its issues.
`main` is protected: a change goes in through a pull request with green CI that
is up to date with `main`.

Dependabot opens update pull requests every week. Merge the green ones; fix or
close a red one. Read the changelog before a major version.

There are no releases yet, so people install from source.
