// Command sapling is the CLI for the Sapling Tebex Twig theme compiler.
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// version reports the CLI's version. It defaults to "dev" for a plain
// `go build`/`go run`; release builds inject the real value with:
//
//	go build -ldflags "-X main.version=1.2.3" ./cmd/sapling
var version = "dev"

var rootCmd = &cobra.Command{
	Use:     "sapling",
	Short:   "A compiler for Tebex Twig storefront themes",
	Version: version,
	Long: `Sapling compiles a Tebex Twig storefront theme into static HTML.

Point it at a theme project - a templates/, partials/, and static/
directory (Sapling's own layout) or a flat directory of a real Tebex
theme export (layout.html, index.html, category.html, ...) - plus an
optional sapling.{yaml,yml,toml,json} config file, and it renders every
page template to a self-contained output directory ready to preview or
host as a static site.

Where to start:

  sapling validate   check a theme for problems before building it
  sapling build      compile the theme to static HTML
  sapling serve      preview the theme locally with live reload

Run "sapling <command> --help" for details and examples for any command.`,
	Example: `  sapling validate --source my-theme
  sapling build --source my-theme --destination public
  sapling serve --source my-theme`,
	SilenceUsage:  true,
	SilenceErrors: true,
	// No positional args at the root; typos should surface as an
	// "unknown command" error rather than being silently ignored. This
	// only takes effect because RunE below makes the root Runnable() -
	// Cobra skips Args validation entirely for a non-runnable command
	// and just shows help instead, which would otherwise let
	// "sapling frobnicate" exit 0.
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	rootCmd.AddCommand(buildCmd, serveCmd, validateCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "sapling: %s\n", err)
		os.Exit(1)
	}
}
