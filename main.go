package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

const usageText = `ifacelist prints network interfaces as a stable table.

Usage:
  ifacelist [--up-only] [--format table|json|csv] [--min-mtu N]

Flags:
  --up-only    keep only interfaces that are administratively up
  --format     output format: table (default), json, csv
  --min-mtu    drop interfaces below this MTU (default 0)
`

// Options holds the resolved command line settings.
type Options struct {
	UpOnly bool
	Format string
	MinMTU int
}

func parseArgs(args []string) (Options, error) {
	var opts Options
	fs := flag.NewFlagSet("ifacelist", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.BoolVar(&opts.UpOnly, "up-only", false, "keep only interfaces that are up")
	fs.StringVar(&opts.Format, "format", FormatTable, "output format")
	fs.IntVar(&opts.MinMTU, "min-mtu", 0, "minimum MTU")
	if err := fs.Parse(args); err != nil {
		return Options{}, err
	}
	if opts.MinMTU < 0 {
		return Options{}, fmt.Errorf("min-mtu must not be negative")
	}
	format, err := ParseFormat(opts.Format)
	if err != nil {
		return Options{}, err
	}
	opts.Format = format
	return opts, nil
}

func run(args []string, stdout io.Writer) error {
	opts, err := parseArgs(args)
	if err != nil {
		return err
	}
	items, err := Collect()
	if err != nil {
		return err
	}
	output, err := Render(Select(items, opts.UpOnly, opts.MinMTU), opts.Format)
	if err != nil {
		return err
	}
	_, err = io.WriteString(stdout, output)
	return err
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "ifacelist: %v\n", err)
		fmt.Fprint(os.Stderr, usageText)
		os.Exit(1)
	}
}
