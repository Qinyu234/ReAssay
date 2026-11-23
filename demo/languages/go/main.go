package main

import (
	"fmt"
	"os"
)

func main() {
	path := "main.go"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	counts := WordCount(string(data))
	ranked := Rank(counts)
	total := 0
	for _, count := range counts {
		total += count
	}
	top := ""
	if len(ranked) > 0 {
		top = ranked[0]
	}
	fmt.Printf("GO_OK total=%d unique=%d top=%s:%d\n", total, len(counts), top, counts[top])
}
