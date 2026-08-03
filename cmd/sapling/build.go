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
	Short: "Render content/ + layouts/ into a static site",
	RunE: func(cmd *cobra.Command, args []string) error {
		start := time.Now()
		opts := ssg.Options{Minify: buildMinify}
		if err := ssg.BuildFS(buildSource, afero.NewOsFs(), buildDest, opts); err != nil {
			return fmt.Errorf("build failed: %w", err)
		}
		fmt.Printf("Built %s -> %s in %s\n", buildSource, buildDest, time.Since(start).Round(time.Millisecond))
		return nil
	},
}

func init() {
	buildCmd.Flags().StringVar(&buildSource, "source", ".", "project source directory (contains content/, layouts/, static/)")
	buildCmd.Flags().StringVar(&buildDest, "destination", "public", "output directory for the built site")
	buildCmd.Flags().BoolVar(&buildMinify, "minify", true, "minify rendered HTML/CSS/JS output")
}
