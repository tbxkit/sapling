//go:build mage

package main

import (
	"fmt"
	"os"

	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"
)

// Default target when mage is run with no argument.
var Default = Build

// version reports the CLI's version for ldflags injection: the nearest
// git tag if the repo has one (release builds should tag first), else a
// short commit hash, both suffixed "-dirty" for uncommitted changes. It
// falls back to "dev" - matching cmd/sapling's own zero-value default -
// when git metadata isn't available at all (e.g. building from a source
// tarball outside a git checkout).
func version() string {
	out, err := sh.Output("git", "describe", "--tags", "--always", "--dirty")
	if err != nil || out == "" {
		return "dev"
	}
	return out
}

// ldflags embeds version() into cmd/sapling's `sapling --version` output
// (see the `var version` doc comment in cmd/sapling/main.go).
func ldflags() string {
	return fmt.Sprintf("-X main.version=%s", version())
}

// Build compiles the sapling library and CLI, embedding the current
// version into the sapling binary.
func Build() error {
	return sh.RunV("go", "build", "-ldflags", ldflags(), "./...")
}

// Setup downloads the Go modules.
func Setup() error {
	return sh.RunV("go", "mod", "download")
}

// Test runs the full test suite, without using cached results.
func Test() error {
	return sh.RunV("go", "test", "-count=1", "./...")
}

// Vet runs go vet across the module.
func Vet() error {
	return sh.RunV("go", "vet", "./...")
}

// Fmt checks that every file is gofmt-formatted, listing offenders
// (without changing them) if not. Run `mage fmtfix` to fix them.
func Fmt() error {
	out, err := sh.Output("gofmt", "-l", ".")
	if err != nil {
		return err
	}
	if out != "" {
		return fmt.Errorf("gofmt needed on:\n%s", out)
	}
	return nil
}

// FmtFix formats every file in place with gofmt.
func FmtFix() error {
	return sh.RunV("gofmt", "-w", ".")
}

// Lint runs Vet and Fmt.
func Lint() {
	mg.Deps(Vet, Fmt)
}

// Check runs everything CI runs: Lint and Test, then Build, Validate and
// Example.
func Check() {
	mg.SerialDeps(Lint, Test, Build, Validate, Example)
}

// Install builds and installs the sapling CLI, with its version embedded,
// to $GOBIN (or $GOPATH/bin).
func Install() error {
	return sh.RunV("go", "install", "-ldflags", ldflags(), "./cmd/sapling")
}

// Example builds the dogfood example site into example/public.
func Example() error {
	return sh.RunV("go", "run", "./cmd/sapling", "build", "--source", "example", "--destination", "example/public")
}

// Validate checks the dogfood example site for problems without building it.
func Validate() error {
	return sh.RunV("go", "run", "./cmd/sapling", "validate", "--source", "example")
}

// Serve runs the dev server against the example site with live reload.
func Serve() error {
	return sh.RunV("go", "run", "./cmd/sapling", "serve", "--source", "example")
}

// Dev is the everyday entrypoint: a fast Vet pass to catch obvious
// breakage before you wait on a server, then Serve. It deliberately
// skips Test/Fmt (that's what Check is for) to keep startup snappy.
func Dev() error {
	mg.Deps(Vet)
	return Serve()
}

// Clean removes generated build output (example/public, public/).
func Clean() error {
	for _, dir := range []string{"example/public", "public"} {
		if err := os.RemoveAll(dir); err != nil {
			return fmt.Errorf("removing %s: %w", dir, err)
		}
	}
	return nil
}
