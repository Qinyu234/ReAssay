package main

import (
	"fmt"
	"go/scanner"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		args = []string{"."}
	}
	var paths []string
	skipDir := func(name string) bool {
		switch name {
		case ".git", ".tools", ".tmp", ".scratch", ".reassay", "node_modules", "vendor", "testdata", "dist":
			return true
		default:
			return false
		}
	}
	for _, arg := range args {
		err := filepath.WalkDir(arg, func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if p != arg && skipDir(d.Name()) {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.HasSuffix(p, ".go") {
				paths = append(paths, p)
			}
			return nil
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	}
	fset := token.NewFileSet()
	bad := 0
	for _, p := range paths {
		src, err := os.ReadFile(p)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		file := fset.AddFile(p, -1, len(src))
		var s scanner.Scanner
		s.Init(file, src, func(pos token.Position, msg string) {
			fmt.Fprintf(os.Stderr, "%s: scanner: %s\n", pos, msg)
			bad++
		}, scanner.ScanComments)
		for {
			pos, tok, lit := s.Scan()
			if tok == token.EOF {
				break
			}
			if tok == token.COMMENT {
				fmt.Printf("%s: comment forbidden: %q\n", fset.Position(pos), lit)
				bad++
			}
		}
	}
	fmt.Printf("checked_go=%d violations=%d\n", len(paths), bad)
	if bad > 0 {
		os.Exit(1)
	}
}
