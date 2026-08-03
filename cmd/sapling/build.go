package main

import (
	"fmt"
	"time"

	"github.com/spf13/afero"
	"github.com/spf13/cobra"

	"github.com/tbxkit/sapling/ssg"
)

const sourceFlagHelp = `theme project directory: either templates/, partials/, static/ ` +
	`(Sapling's own layout) or a flat directory of a real Tebex theme export ` +
	`(layout.html, index.html, category.html, ...)`

var (
	buildSource string
	buildDest   string
	buildMinify bool
)

var buildCmd = &cobra.Command{
	Use:     "build",
	Aliases: []string{"compile"},
	Short:   "Compile a theme into static HTML",
	Long: `Compile a theme's templates into a directory of static HTML, CSS, and JS
ready to host anywhere.

Every page template is rendered once, wrapped in Sapling's own Tebex-
compatible functions and filters, and written under the destination
directory using pretty URLs (e.g. templates/basket.twig becomes
basket/index.html). The theme's static/ directory is copied alongside it.

Run "sapling validate" first if you want to catch template problems
before spending time on a full build.`,
	Example: `  sapling build
  sapling build --source my-theme --destination public
  sapling build --source my-theme --minify=false`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		start := time.Now()
		opts := ssg.Options{Minify: buildMinify, ExtraStatic: tebexExtraStatic()}
		if err := ssg.BuildFS(buildSource, afero.NewOsFs(), buildDest, opts); err != nil {
			return fmt.Errorf("build failed: %w", err)
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Built %s -> %s in %s\n", buildSource, buildDest, time.Since(start).Round(time.Millisecond))
		return nil
	},
}

func init() {
	buildCmd.Flags().StringVarP(&buildSource, "source", "s", ".", sourceFlagHelp)
	buildCmd.Flags().StringVarP(&buildDest, "destination", "d", "public", "output directory for the built site")
	buildCmd.Flags().BoolVar(&buildMinify, "minify", true, "minify rendered HTML/CSS/JS output")
}
