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
		return ssg.Serve(serveSource, servePort)
	},
}

func init() {
	serveCmd.Flags().StringVar(&serveSource, "source", ".", "theme project directory (contains templates/, partials/, static/)")
	serveCmd.Flags().IntVar(&servePort, "port", 8080, "port to serve on")
}
