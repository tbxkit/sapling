// Command sapling is the CLI for the sapling static site generator.
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:     "sapling",
	Short:   "A Hugo-style static site generator with Twig templates",
	Version: "0.1.0",
}

func init() {
	rootCmd.AddCommand(buildCmd, serveCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
