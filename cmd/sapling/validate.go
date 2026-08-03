package main

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/tbxkit/sapling/ssg"
)

var validateSource string

var validateCmd = &cobra.Command{
	Use:     "validate",
	Aliases: []string{"check", "lint"},
	Short:   "Check a theme for problems before building it",
	Long: `Validate checks a theme project for problems that would prevent (or
silently break) a build, without writing any output: an invalid config
file, templates that fail to parse, missing include/extends/use targets,
and circular template inheritance.

It runs every page template through the same rendering pipeline as
"sapling build", but - unlike build - keeps checking after the first
problem, so a single run can report everything wrong with the theme at
once. Nothing is validated about your Go toolchain or environment; this
only looks at the theme's own files.`,
	Example: `  sapling validate
  sapling validate --source my-theme`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		report, err := ssg.Validate(validateSource)
		if err != nil {
			return fmt.Errorf("validate failed: %w", err)
		}
		printReport(cmd.OutOrStdout(), validateSource, report)
		if !report.OK() {
			// The report above already explains every problem found, so
			// returning an error here would just make main print a
			// redundant one-line duplicate. Exit non-zero directly
			// instead - this also makes the command CI-friendly.
			os.Exit(1)
		}
		return nil
	},
}

func init() {
	validateCmd.Flags().StringVarP(&validateSource, "source", "s", ".", sourceFlagHelp)
}

func printReport(w io.Writer, source string, report *ssg.Report) {
	configDesc := "no config file, using defaults"
	if report.ConfigFile != "" {
		configDesc = "config: " + report.ConfigFile
	}
	fmt.Fprintf(w, "Checked %d template(s) in %s (%s)\n", len(report.Templates), source, configDesc)

	if report.OK() {
		fmt.Fprintln(w, "\nTheme is ready to build.")
		return
	}

	fmt.Fprintln(w)
	for _, issue := range report.Issues {
		fmt.Fprintf(w, "  - %s\n", issue.Error())
	}
	fmt.Fprintf(w, "\n%d problem(s) found - theme is not ready to build.\n", len(report.Issues))
}
