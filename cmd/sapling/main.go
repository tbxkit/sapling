// Command sapling is the CLI for the Sapling Tebex Twig theme compiler.
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// version is the CLI version, injected at build time via:
//
//	go build -ldflags "-X main.version=1.2.3" ./cmd/sapling
var version = "dev"

const sourceFlagHelp = "theme project directory (templates/partials/static layout, or a flat theme export)"

// source is shared by every subcommand via rootCmd's persistent flag
// below, so "sapling <cmd> --source my-theme" means the same thing
// everywhere instead of each command tracking its own copy.
var source string

var rootCmd = &cobra.Command{
	Use:     "sapling",
	Short:   "A compiler for Tebex Twig storefront themes",
	Version: version,
	Long: `Sapling compiles a Tebex Twig storefront theme into static HTML.

Point it at a theme project directory and it renders every page template
into a self-contained output directory ready to preview or host as a
static site.

Where to start:

  sapling init       create a new theme project
  sapling serve      preview the theme locally with live reload
  sapling validate   check a theme for problems before building it
  sapling build      compile the theme to static HTML

Run "sapling <command> --help" for details and examples for any command.`,
	Example: `  sapling init
  sapling serve --source my-theme
  sapling validate --source my-theme
  sapling build --source my-theme --destination public`,
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	// Registration order is display order below: init -> serve ->
	// validate -> build teaches the workflow, so it isn't alphabetical.
	cobra.EnableCommandSorting = false
	rootCmd.PersistentFlags().StringVarP(&source, "source", "s", ".", sourceFlagHelp)
	rootCmd.AddCommand(initCmd, serveCmd, validateCmd, buildCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		code := 1
		var ce *cliError
		if errors.As(err, &ce) {
			code = ce.code
			err = ce.err
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "sapling: %s\n", err)
		}
		os.Exit(code)
	}
}
