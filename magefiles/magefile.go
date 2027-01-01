//go:build mage

package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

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
	if v := os.Getenv("SAPLING_VERSION"); v != "" {
		return v
	}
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

// releaseTargets are the platforms `mage release` builds for.
var releaseTargets = []struct{ goos, goarch string }{
	{"linux", "amd64"}, {"linux", "arm64"},
	{"darwin", "amd64"}, {"darwin", "arm64"},
	{"windows", "amd64"}, {"windows", "arm64"},
}

// Release cross-compiles the CLI for Linux, macOS and Windows (amd64 and
// arm64) into dist/, as .tar.gz (.zip on Windows) archives plus a
// checksums.txt. The version comes from SAPLING_VERSION if set (CI sets it
// to the tag), else from git. Nothing is published.
func Release() error {
	v := version()
	if strings.HasSuffix(v, "-dirty") || v == "dev" {
		fmt.Printf("warning: building release from non-release version %q\n", v)
	}
	if err := os.RemoveAll("dist"); err != nil {
		return err
	}
	if err := os.MkdirAll("dist", 0o755); err != nil {
		return err
	}
	var sums []string
	for _, t := range releaseTargets {
		bin := "sapling"
		ext := ".tar.gz"
		if t.goos == "windows" {
			bin += ".exe"
			ext = ".zip"
		}
		tmp, err := os.MkdirTemp("", "sapling-release")
		if err != nil {
			return err
		}
		binPath := filepath.Join(tmp, bin)
		env := map[string]string{"GOOS": t.goos, "GOARCH": t.goarch, "CGO_ENABLED": "0"}
		if err := sh.RunWithV(env, "go", "build", "-trimpath", "-ldflags", "-s -w "+ldflags(), "-o", binPath, "./cmd/sapling"); err != nil {
			os.RemoveAll(tmp)
			return err
		}
		name := fmt.Sprintf("sapling_%s_%s_%s%s", v, t.goos, t.goarch, ext)
		out := filepath.Join("dist", name)
		files := []string{binPath, "LICENSE", "README.md"}
		if t.goos == "windows" {
			err = writeZip(out, files)
		} else {
			err = writeTarGz(out, files)
		}
		os.RemoveAll(tmp)
		if err != nil {
			return err
		}
		sum, err := sha256File(out)
		if err != nil {
			return err
		}
		sums = append(sums, fmt.Sprintf("%s  %s", sum, name))
	}
	if err := os.WriteFile(filepath.Join("dist", "checksums.txt"), []byte(strings.Join(sums, "\n")+"\n"), 0o644); err != nil {
		return err
	}
	fmt.Println("release files written to dist/")
	return nil
}

func sha256File(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

func writeTarGz(out string, files []string) error {
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	defer f.Close()
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	for _, p := range files {
		info, err := os.Stat(p)
		if err != nil {
			return err
		}
		mode := int64(0o644)
		if strings.HasPrefix(filepath.Base(p), "sapling") {
			mode = 0o755
		}
		if err := tw.WriteHeader(&tar.Header{Name: filepath.Base(p), Mode: mode, Size: info.Size()}); err != nil {
			return err
		}
		if err := copyFile(tw, p); err != nil {
			return err
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	if err := gz.Close(); err != nil {
		return err
	}
	return f.Close()
}

func writeZip(out string, files []string) error {
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	for _, p := range files {
		w, err := zw.Create(filepath.Base(p))
		if err != nil {
			return err
		}
		if err := copyFile(w, p); err != nil {
			return err
		}
	}
	if err := zw.Close(); err != nil {
		return err
	}
	return f.Close()
}

func copyFile(w io.Writer, path string) error {
	src, err := os.Open(path)
	if err != nil {
		return err
	}
	defer src.Close()
	_, err = io.Copy(w, src)
	return err
}
