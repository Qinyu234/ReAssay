package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	lockPath := filepath.Join("docs", "FROZEN.lock")
	data, err := os.ReadFile(lockPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	lines := strings.Split(string(data), "\n")
	bad := 0
	checked := 0
	for _, line := range lines {
		line = strings.TrimRight(line, "\r")
		trim := strings.TrimSpace(line)
		if trim == "" || strings.HasPrefix(trim, "#") {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) != 2 {
			fmt.Fprintf(os.Stderr, "bad lock line: %q\n", line)
			bad++
			continue
		}
		wantHash := strings.ToLower(parts[0])
		path := filepath.FromSlash(parts[1])
		content, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", path, err)
			bad++
			continue
		}
		sum := sha256.Sum256(content)
		gotHash := hex.EncodeToString(sum[:])
		checked++
		if gotHash != wantHash {
			fmt.Fprintf(os.Stderr, "%s: sha256 mismatch want=%s got=%s\n", path, wantHash, gotHash)
			bad++
		}
	}
	fmt.Printf("checked=%d mismatches=%d\n", checked, bad)
	if checked == 0 {
		os.Exit(1)
	}
	if bad > 0 {
		os.Exit(1)
	}
}
