package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func isSecret(path string) bool {
	name := strings.ToLower(filepath.Base(path))
	if name == ".env" || strings.HasPrefix(name, ".env.") || name == ".envrc" {
		return true
	}
	switch name {
	case "credentials.json", "secrets.json", ".secrets", "id_rsa", "id_ed25519", "id_ecdsa", ".netrc", ".npmrc":
		return true
	}
	for _, suf := range []string{".pem", ".p12", ".pfx", ".key"} {
		if strings.HasSuffix(name, suf) {
			return true
		}
	}
	return false
}

func dieSecret(path string) {
	fmt.Fprintf(os.Stderr, "refuse secret path %s\n", path)
	os.Exit(2)
}

func walkFiles() []string {
	var out []string
	_ = filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel := filepath.ToSlash(path)
		if !isSecret(rel) {
			out = append(out, rel)
		}
		return nil
	})
	return out
}

func main() {
	if len(os.Args) < 2 {
		os.Exit(1)
	}
	op := os.Args[1]
	args := os.Args[2:]
	switch op {
	case "read":
		if len(args) < 1 {
			os.Exit(1)
		}
		path := args[0]
		if isSecret(path) {
			dieSecret(path)
		}
		info, err := os.Stat(path)
		if err == nil && !info.IsDir() {
			b, err := os.ReadFile(path)
			if err != nil {
				os.Exit(1)
			}
			os.Stdout.Write(b)
			return
		}
		prefix := ""
		if path != "" && path != "." {
			prefix = strings.TrimRight(filepath.ToSlash(path), "/") + "/"
		}
		for _, rel := range walkFiles() {
			if prefix == "" || strings.HasPrefix(rel, prefix) {
				fmt.Println(rel)
			}
		}
	case "grep":
		if len(args) < 1 {
			os.Exit(1)
		}
		pat := args[0]
		var globPat string
		if len(args) > 1 {
			globPat = args[1]
			if isSecret(globPat) {
				dieSecret(globPat)
			}
		}
		for _, rel := range walkFiles() {
			if globPat != "" {
				ok, _ := filepath.Match(globPat, rel)
				ok2, _ := filepath.Match(globPat, filepath.Base(rel))
				if !ok && !ok2 {
					continue
				}
			}
			b, err := os.ReadFile(rel)
			if err != nil {
				continue
			}
			for i, line := range strings.Split(string(b), "\n") {
				if strings.Contains(line, pat) {
					fmt.Printf("%s:%d:%s\n", rel, i+1, line)
				}
			}
		}
	case "glob":
		if len(args) < 1 {
			os.Exit(1)
		}
		pattern := args[0]
		for _, rel := range walkFiles() {
			ok, _ := filepath.Match(pattern, rel)
			ok2, _ := filepath.Match(pattern, filepath.Base(rel))
			if ok || ok2 {
				fmt.Println(rel)
			}
		}
	case "write":
		if len(args) < 1 {
			os.Exit(1)
		}
		path := args[0]
		body := ""
		if len(args) > 1 {
			body = args[1]
		}
		if isSecret(path) {
			dieSecret(path)
		}
		_ = os.MkdirAll(filepath.Dir(path), 0o755)
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			os.Exit(1)
		}
	default:
		os.Exit(1)
	}
}
