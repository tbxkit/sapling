package main

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/tbxkit/sapling/ssg"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Create a new theme project",
	Long: `Create the minimal project layout Sapling expects: sapling.yaml and a
starting templates/index.twig.

Run this once to start a theme from scratch. It refuses to run against a
directory that already has a config file or templates/, so it never
overwrites work you've already started.`,
	Example: `  sapling init
  sapling init --source my-theme`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := ssg.Init(source); err != nil {
			return fmt.Errorf("init failed: %w", err)
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Created a new theme in %s\n\nNext: sapling serve --source %s\n", source, source)
		return nil
	},
}
