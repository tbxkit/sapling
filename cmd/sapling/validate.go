package main

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/tbxkit/sapling/ssg"
)

var validateCmd = &cobra.Command{
	Use:     "validate",
	Aliases: []string{"check"},
	Short:   "Check a theme for problems before building it",
	Long: `Validate checks a theme project for problems that would prevent (or
silently break) a build, without writing any output: an invalid config
file, templates that fail to parse, missing include/extends/use targets,
circular template inheritance, and scripts or styles that can't be
minified. Templates are checked with the same schema.json and fixtures.json
data build uses.

Unlike build, it keeps checking after the first problem, so a single run
reports everything wrong with the theme at once. Exits 0 if the theme is
clean, 1 if problems were found, 2 if validate itself couldn't run.`,
	Example: `  sapling validate
  sapling validate --source my-theme`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		extend, vars, err := tebexExtend(source)
		if err != nil {
			return &cliError{code: 2, err: fmt.Errorf("validate failed: %w", err)}
		}
		// Minify matches build's default. It only adds checks, so a theme
		// that passes also builds with --minify=false.
		report, err := ssg.Validate(source, ssg.Options{Minify: true, Extend: extend, ExtraVars: vars})
		if err != nil {
			return &cliError{code: 2, err: fmt.Errorf("validate failed: %w", err)}
		}
		printReport(cmd.OutOrStdout(), source, report)
		if !report.OK() {
			// Report above already explains every problem; nothing more
			// for main to print, just the distinct "found problems" exit
			// code.
			return &cliError{code: 1}
		}
		return nil
	},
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
