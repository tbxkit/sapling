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

// Build compiles the sapling library and CLI.
func Build() error {
	return sh.RunV("go", "build", "./...")
}

// Test runs the full test suite.
func Test() error {
	return sh.RunV("go", "test", "./...")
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

// Check is the full pre-commit gate: Lint plus Test.
func Check() {
	mg.Deps(Lint, Test)
}

// Install builds and installs the sapling CLI to $GOBIN (or $GOPATH/bin).
func Install() error {
	return sh.RunV("go", "install", "./cmd/sapling")
}

// Example builds the dogfood example site into example/public.
func Example() error {
	return sh.RunV("go", "run", "./cmd/sapling", "build", "--source", "example", "--destination", "example/public")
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
