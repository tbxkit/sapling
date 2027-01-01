<p align="center">
  <img src="./.github/brand/banner.svg" alt="tbxkit sapling: the twig-inspired engine" width="100%">
</p>

# Sapling

A Twig-flavoured template engine for Go, and a command-line tool that
compiles Tebex Twig storefront themes into static HTML so you can preview and
check them on your own machine.

Sapling is not affiliated with, endorsed by, or supported by Tebex.

**Before you start:** the Twig templates this tool works with belong to Tebex's
legacy webstores. Tebex says these are
[unavailable to recently created stores](https://docs.tebex.io/creators/tebex-control-panel/storefronts),
so check that your store can still use one.

## What it is not

- Not a copy of Tebex's renderer. A theme that builds here can still behave
  differently on Tebex.
- Not a Tebex API client. It never contacts Tebex; store data comes from a
  file you write (see `fixtures.json` below).
- Not a complete Twig implementation (see [Known limits](#known-limits)).

## Download

Sapling is beta. Download the archive for your system from the
[releases page](https://github.com/tbxkit/sapling/releases) (Linux, macOS and
Windows; amd64 and arm64), and check it against `checksums.txt`.

Linux and macOS (example for Linux amd64; replace the version and system):

```sh
tar -xzf sapling_v0.1.0_linux_amd64.tar.gz
sudo install sapling /usr/local/bin/
sapling --version
```

On macOS you may need to allow the binary once
(`xattr -d com.apple.quarantine sapling`).

Windows: unzip `sapling_v0.1.0_windows_amd64.zip` and put `sapling.exe` in a
folder on your `PATH`.

## Install from source

You need the Go version in [go.mod](go.mod) or newer. From a checkout of this
repository:

```sh
go install ./cmd/sapling
```

This puts `sapling` in `$GOBIN`, or `$(go env GOPATH)/bin` if that is not set.

## Usage

```sh
sapling init --source my-theme
sapling serve --source my-theme
sapling validate --source my-theme
sapling build --source my-theme --destination public
```

| Command | What it does |
| --- | --- |
| `init` | Creates `sapling.yaml`, `templates/index.twig` and a sample `fixtures.json`. Refuses to touch an existing theme. |
| `serve` | Serves the theme on <http://localhost:8080> (`--port` to change it) and reloads the browser when a file changes. Writes nothing to disk. Only your own computer can open it, unless you pass `--host 0.0.0.0`. |
| `validate` | Runs the same steps as `build` without writing output, and lists the problems it finds. Exits 0 if the theme is clean, 1 if it has problems, 2 if it could not be checked. |
| `build` | Writes static HTML and assets to `--destination` (default `public`). Minifies unless you pass `--minify=false`. Refuses a destination where output would mix with the theme's own files. |

`--source` defaults to the current directory. There is a complete theme in
[example](example):

```sh
sapling serve --source example
```

## Theme layout

Sapling accepts two layouts:

- `templates/` for pages, `partials/` for includes and `static/` for assets.
- A flat theme export, with `layout.html`, `index.html`, `module.*.html` and so
  on side by side. `layout.*` and `module.*` are not built as pages. Such a
  theme has to be built outside its own folder, for example with
  `--destination ../public`.

`templates/basket.twig` becomes `basket/index.html`. These files in the theme
root are optional:

- **`sapling.yaml`** (or `.yml`, `.toml`, `.json`): `name` and `params`,
  available as `theme.name` and `theme.params`.
- **`fixtures.json`**: preview data that you write yourself. The keys `store`,
  `basket`, `package`, `category`, `categories`, `index`, `page`, `customer` and
  `modules` become template variables. Anything left out is empty.
- **`schema.json`**: a Tebex theme's config options. `config('some-id')`
  returns the `default` declared for that option.

## Known limits

- Tags: `if`, `for`, `block`, `extends`, `use`, `import`, `from`, `macro`, `set`
  and `include`. Not `embed`, `verbatim` or others.
- `path()` and `query()` give an error. They depend on a visitor's request, and
  Tebex does not document them in enough detail to imitate.
- `money` formats to two decimals, without currency symbol or conversion. `__()`
  returns its text untranslated, and `_p()` only fills in `:count`.
- `money`, `asset()`, `__()` and `_p()` print nothing for a missing value. Tebex
  does not document what it does in that case, so this is Sapling's own choice.
- Every page is rendered once, with the same data. There are no per-category or
  per-package pages, logins or working baskets.

## Use as a library

```go
eng := sapling.New(sapling.NewFilesystemLoader("templates"))
err := eng.Render(os.Stdout, "index.twig", map[string]any{"name": "Ada"})
```

The engine itself knows nothing about Tebex. The `tebextheme` package adds the
Tebex filters and functions, and `ssg` does the building. Run `go doc .` for the
extension points.

## Development

Tasks run through [Mage](https://magefile.org):

```sh
go install github.com/magefile/mage@v1.17.2
mage check   # everything CI runs
mage -l      # all targets
```

## License

[MIT](LICENSE)
