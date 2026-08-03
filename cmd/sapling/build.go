package main

import (
	"fmt"
	"time"

	"github.com/spf13/afero"
	"github.com/spf13/cobra"

	"github.com/tbxkit/sapling/ssg"
)

const sourceFlagHelp = "theme project directory (templates/partials/static layout, or a flat theme export)"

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

Run "sapling validate" first if you want to catch template problems
before spending time on a full build.`,
	Example: `  sapling build
  sapling build --source my-theme --destination public
  sapling build --source my-theme --minify=false`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		start := time.Now()
		extend, err := tebexExtend(buildSource)
		if err != nil {
			return fmt.Errorf("build failed: %w", err)
		}
		opts := ssg.Options{Minify: buildMinify, Extend: extend}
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
