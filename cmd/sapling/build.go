package main

import (
	"fmt"
	"time"

	"github.com/spf13/afero"
	"github.com/spf13/cobra"

	"github.com/tbxkit/sapling/ssg"
)

var (
	buildDest   string
	buildMinify bool
)

var buildCmd = &cobra.Command{
	Use:     "build",
	Aliases: []string{"compile"},
	Short:   "Compile a theme into static HTML",
	Long: `Compile a theme's templates into a directory of static HTML, CSS, and JS
ready to host anywhere.

A theme without a templates/ directory (a flat export) must be built to a
destination outside the theme: every folder in it is searched for pages, so
output there would be read back by the next build.

Run "sapling validate" first if you want to catch template problems
before spending time on a full build.`,
	Example: `  sapling build
  sapling build --source my-theme --destination public
  sapling build --source my-theme --minify=false
  sapling build --destination ../public`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		start := time.Now()
		extend, vars, err := tebexExtend(source)
		if err != nil {
			return fmt.Errorf("build failed: %w", err)
		}
		opts := ssg.Options{Minify: buildMinify, Extend: extend, ExtraVars: vars}
		if err := ssg.BuildFS(source, afero.NewOsFs(), buildDest, opts); err != nil {
			return fmt.Errorf("build failed: %w", err)
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Built %s -> %s in %s\n", source, buildDest, time.Since(start).Round(time.Millisecond))
		return nil
	},
}

func init() {
	buildCmd.Flags().StringVarP(&buildDest, "destination", "d", "public", "output directory for the built site")
	buildCmd.Flags().BoolVar(&buildMinify, "minify", true, "minify rendered HTML/CSS/JS output")
}
