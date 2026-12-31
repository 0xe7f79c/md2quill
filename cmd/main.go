package main

import (
	"fmt"
	"os"
	"path/filepath"

	flag "github.com/spf13/pflag"
)

func main() {
	format := flag.StringP("format", "f", "json", "The output format (Default: json)")
	out := flag.StringP("output", "o", "-", "Output file path (use '-' for stdout)")

	flag.Parse()

	args := flag.Args()
	if len(args) < 1 {
		panic("Error: Input markdown file required.")
	}

	mdPath := args[0]
	fileExt := filepath.Ext(mdPath)

	if fileExt != ".md" {
		fmt.Fprint(os.Stderr, "Invalid markdown file provided.\n")
		os.Exit(1)
	}

	fmtTy := *format
	outPath := *out

	switch fmtTy {
	case "json":
		fmt.Println("User gave json")
	case "give":
		fmt.Println("User gave give")
	default:
		fmt.Fprint(os.Stderr, "Invalid format provided.\n")
		os.Exit(1)
	}

	fmt.Println("Output path: ", outPath)
}
