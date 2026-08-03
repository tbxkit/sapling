package main

import (
	"github.com/spf13/cobra"

	"github.com/tbxkit/sapling/ssg"
)

var (
	serveSource string
	servePort   int
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Serve the site locally, rebuilding and live-reloading as you edit",
	RunE: func(cmd *cobra.Command, args []string) error {
		return ssg.Serve(serveSource, servePort, ssg.Options{ExtraStatic: tebexExtraStatic()})
	},
}

func init() {
	serveCmd.Flags().StringVar(&serveSource, "source", ".", "theme project directory: either templates/, partials/, static/ (Sapling's own layout) or a flat directory of a real Tebex theme export (layout.html, index.html, category.html, ...)")
	serveCmd.Flags().IntVar(&servePort, "port", 8080, "port to serve on")
}
