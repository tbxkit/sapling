package main

import (
	"fmt"
	"net"
	"strconv"

	"github.com/spf13/cobra"
	"github.com/tbxkit/sapling/ssg"
)

var (
	serveHost string
	servePort int
)

var serveCmd = &cobra.Command{
	Use:     "serve",
	Aliases: []string{"dev"},
	Short:   "Preview a theme locally with live reload",
	Long: `Serve a theme on a local HTTP server, rebuilding it in memory and reloading
your browser whenever a template, config, static, fixtures.json, or
schema.json file changes.

Only this computer can open the preview. To open it from another device,
such as a phone, pass --host 0.0.0.0; anyone on your network can then see it.

Output is never minified in this mode, and nothing is written to disk -
serve is for previewing a theme while you edit it, not for producing the
final build (use "sapling build" for that).`,
	Example: `  sapling serve
  sapling serve --source my-theme --port 3000
  sapling serve --host 0.0.0.0`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := ssg.Serve(source, serveAddr(), serveOptions); err != nil {
			return fmt.Errorf("serve failed: %w", err)
		}
		return nil
	},
}

// serveAddr is the address to listen on, from the --host and --port flags.
func serveAddr() string {
	return net.JoinHostPort(serveHost, strconv.Itoa(servePort))
}

// serveOptions reads the theme's schema.json and fixtures.json. ssg.Serve
// calls it before every build, so edits to them show up in the preview.
func serveOptions() (ssg.Options, error) {
	extend, vars, err := tebexExtend(source)
	if err != nil {
		return ssg.Options{}, err
	}
	return ssg.Options{Extend: extend, ExtraVars: vars}, nil
}

func init() {
	serveCmd.Flags().StringVar(&serveHost, "host", "localhost", "address to listen on (0.0.0.0 for every network interface)")
	serveCmd.Flags().IntVarP(&servePort, "port", "p", 8080, "port to serve on")
}
