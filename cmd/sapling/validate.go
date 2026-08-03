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

Unlike build, it keeps checking after the first problem, so a single run
reports everything wrong with the theme at once.`,
	Example: `  sapling validate
  sapling validate --source my-theme`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		extend, err := tebexExtend(validateSource)
		if err != nil {
			return fmt.Errorf("validate failed: %w", err)
		}
		report, err := ssg.Validate(validateSource, extend)
		if err != nil {
			return fmt.Errorf("validate failed: %w", err)
		}
		printReport(cmd.OutOrStdout(), validateSource, report)
		if !report.OK() {
			// Report above already explains every problem; avoid a
			// redundant duplicate error line from main.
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
