package main

import (
	"fmt"
	"time"

	"github.com/spf13/afero"
	"github.com/spf13/cobra"

	"github.com/tbxkit/sapling/ssg"
)

var (
	buildSource string
	buildDest   string
	buildMinify bool
)

var buildCmd = &cobra.Command{
	Use:   "build",
	Short: "Compile a theme's templates/ into static HTML",
	RunE: func(cmd *cobra.Command, args []string) error {
		start := time.Now()
		opts := ssg.Options{Minify: buildMinify, ExtraStatic: tebexExtraStatic()}
		if err := ssg.BuildFS(buildSource, afero.NewOsFs(), buildDest, opts); err != nil {
			return fmt.Errorf("build failed: %w", err)
		}
		fmt.Printf("Built %s -> %s in %s\n", buildSource, buildDest, time.Since(start).Round(time.Millisecond))
		return nil
	},
}

func init() {
	buildCmd.Flags().StringVar(&buildSource, "source", ".", "theme project directory: either templates/, partials/, static/ (Sapling's own layout) or a flat directory of a real Tebex theme export (layout.html, index.html, category.html, ...)")
	buildCmd.Flags().StringVar(&buildDest, "destination", "public", "output directory for the built site")
	buildCmd.Flags().BoolVar(&buildMinify, "minify", true, "minify rendered HTML/CSS/JS output")
}
