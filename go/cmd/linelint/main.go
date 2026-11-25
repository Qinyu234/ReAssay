package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"reassay/linelint"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	root, err := parseRoot(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, "line check error:", err)
		return 2
	}
	findings, err := linelint.Scan(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "line check error:", err)
		return 2
	}
	return report(findings)
}

func parseRoot(args []string) (string, error) {
	flags := flag.NewFlagSet("linelint", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	root := flags.String("root", ".", "root directory to scan")
	if err := flags.Parse(args); err != nil {
		return "", err
	}
	return positionalRoot(flags, *root)
}

func positionalRoot(flags *flag.FlagSet, root string) (string, error) {
	if flags.NArg() == 0 {
		return root, nil
	}
	if flags.NArg() > 1 {
		return "", fmt.Errorf("usage: linelint [-root <dir>] [dir]")
	}
	return flags.Arg(0), nil
}

func report(findings []linelint.Finding) int {
	for _, finding := range findings {
		fmt.Printf("%s:%d:%d: [%s] %s\n", finding.Path, finding.Line, finding.Column, finding.Rule, finding.Message)
	}
	if len(findings) > 0 {
		fmt.Printf("line check failed: %d finding(s)\n", len(findings))
		return 1
	}
	fmt.Println("line check passed")
	return 0
}
