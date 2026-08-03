package main

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/tbxkit/sapling/ssg"
)

var (
	serveSource string
	servePort   int
)

var serveCmd = &cobra.Command{
	Use:     "serve",
	Aliases: []string{"dev"},
	Short:   "Preview a theme locally with live reload",
	Long: `Serve a theme on a local HTTP server, rebuilding it in memory and reloading
your browser whenever a template, config, or static file changes.

Output is never minified in this mode, and nothing is written to disk -
serve is for previewing a theme while you edit it, not for producing the
final build (use "sapling build" for that).`,
	Example: `  sapling serve
  sapling serve --source my-theme --port 3000`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		extend, err := tebexExtend(serveSource)
		if err != nil {
			return fmt.Errorf("serve failed: %w", err)
		}
		if err := ssg.Serve(serveSource, servePort, ssg.Options{Extend: extend}); err != nil {
			return fmt.Errorf("serve failed: %w", err)
		}
		return nil
	},
}

func init() {
	serveCmd.Flags().StringVarP(&serveSource, "source", "s", ".", sourceFlagHelp)
	serveCmd.Flags().IntVarP(&servePort, "port", "p", 8080, "port to serve on")
}
