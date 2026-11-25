package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"reassay/cases"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("cases", flag.ContinueOnError)
	flags.SetOutput(stderr)
	dir := flags.String("dir", filepath.Join("cases", cases.FixtureDir), "fixture suite directory")
	only := flags.String("only", "", "run case ids with this prefix")
	asJSON := flags.Bool("json", false, "emit a JSON array")
	validateOnly := flags.Bool("validate", false, "validate without running toolchains")
	list := flags.Bool("list", false, "list fixtures without running toolchains")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintln(stderr, "cases: unexpected positional arguments")
		return 2
	}
	plans, err := loadAndValidate(*dir, *only)
	if err != nil {
		fmt.Fprintf(stderr, "cases: %v\n", err)
		return 2
	}
	if *list {
		return listPlans(plans, stdout)
	}
	if *validateOnly || !cases.Enabled() {
		return reportValidation(plans, *asJSON, *validateOnly, stdout)
	}
	return runPlans(*dir, plans, *asJSON, stdout)
}
