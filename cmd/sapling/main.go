// Command sapling is the CLI for the sapling static site generator.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/tbxkit/sapling/ssg"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "build":
		runBuild(os.Args[2:])
	case "-h", "--help", "help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "sapling: unknown command %q\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `sapling - a Hugo-style static site generator with Twig templates

Usage:
  sapling build [-source dir] [-destination dir]

Commands:
  build    render content/ + layouts/ into a static site
`)
}

func runBuild(args []string) {
	fs := flag.NewFlagSet("build", flag.ExitOnError)
	source := fs.String("source", ".", "project source directory (contains content/, layouts/, static/)")
	dest := fs.String("destination", "public", "output directory for the built site")
	fs.Parse(args)

	start := time.Now()
	if err := ssg.Build(*source, *dest); err != nil {
		fmt.Fprintf(os.Stderr, "sapling: build failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Built %s -> %s in %s\n", *source, *dest, time.Since(start).Round(time.Millisecond))
}
