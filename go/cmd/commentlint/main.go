package main

import (
	"flag"
	"fmt"
	"os"

	"reassay/commentlint"
)

func main() {
	root := flag.String("root", ".", "root directory to scan")
	flag.Parse()
	if flag.NArg() > 0 {
		fmt.Fprintln(os.Stderr, "usage: commentlint [-root <dir>]")
		os.Exit(2)
	}
	findings, err := commentlint.Scan(*root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "comment check error:", err)
		os.Exit(2)
	}
	for _, finding := range findings {
		fmt.Printf("%s:%d:%d: %s\n", finding.Path, finding.Line, finding.Column, finding.Text)
	}
	if len(findings) > 0 {
		fmt.Printf("comment check failed: %d finding(s)\n", len(findings))
		os.Exit(1)
	}
	fmt.Println("comment check passed")
}
