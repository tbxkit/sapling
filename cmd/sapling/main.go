// Command sapling is the CLI for the Sapling Tebex Twig theme compiler.
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// version is the CLI version, injected at build time via:
//
//	go build -ldflags "-X main.version=1.2.3" ./cmd/sapling
var version = "dev"

var rootCmd = &cobra.Command{
	Use:     "sapling",
	Short:   "A compiler for Tebex Twig storefront themes",
	Version: version,
	Long: `Sapling compiles a Tebex Twig storefront theme into static HTML.

Point it at a theme project directory and an optional config file, and it
renders every page template into a self-contained output directory ready
to preview or host as a static site.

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
	// RunE below makes the root runnable, so Cobra still validates
	// instead of silently accepting an unknown subcommand.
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
