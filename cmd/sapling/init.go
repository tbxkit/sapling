package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/tbxkit/sapling/ssg"
)

// starterFixturesJSON is a plausible-looking sample store — one category,
// two packages, an empty basket, no logged-in customer — so a freshly
// initialized theme shows real-looking content on the very first
// "sapling serve" instead of empty store.*/basket.*/package.* placeholders.
// This lives here rather than in ssg.InitFS because its shape (currency,
// packages, discounts) is Tebex vocabulary — ssg itself stays generic and
// never needs to know what a "fixture" is; see tebexExtend's doc comment
// for why cmd/sapling is the only place that knows about tebextheme.
const starterFixturesJSON = `{
  "store": {
    "name": "My Theme",
    "currency": "USD",
    "categories": [
      {
        "id": 1,
        "slug": "featured",
        "name": "Featured",
        "packages": [
          {"id": 101, "identifier": "starter-pack", "name": "Starter Pack", "price": 4.99},
          {"id": 102, "identifier": "vip-rank", "name": "VIP Rank", "price": 9.99}
        ]
      }
    ]
  },
  "categories": [
    {"id": 1, "slug": "featured", "name": "Featured"}
  ],
  "category": {
    "id": 1,
    "slug": "featured",
    "name": "Featured",
    "packages": [
      {"id": 101, "identifier": "starter-pack", "name": "Starter Pack", "price": 4.99},
      {"id": 102, "identifier": "vip-rank", "name": "VIP Rank", "price": 9.99}
    ]
  },
  "basket": {
    "currency": "USD",
    "price": 0,
    "packages": []
  }
}
`

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Create a new theme project",
	Long: `Create the minimal project layout Sapling expects: sapling.yaml, a
starting templates/index.twig, and a sample fixtures.json so the theme
previews with realistic-looking store/basket/package data from the start.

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
		if err := os.WriteFile(filepath.Join(source, "fixtures.json"), []byte(starterFixturesJSON), 0o644); err != nil {
			return fmt.Errorf("init failed: %w", err)
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Created a new theme in %s\n\nNext: sapling serve --source %s\n", source, source)
		return nil
	},
}
