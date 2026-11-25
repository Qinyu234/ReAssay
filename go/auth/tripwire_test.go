package auth

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

var tripwireGrant = regexp.MustCompile(`\bGrant\b`)
var tripwireWhitelist = map[string]string{
	"auth/auth.go":                 "definition of Grant itself",
	"auth/auth_test.go":            "in-package tests need to construct root rights",
	"auth/external_test.go":        "external tests demonstrate user-side calls",
	"auth/tripwire_test.go":        "the tripwire itself must contain matching samples; test files are not part of production builds",
	"perm/perm.go":                 "perm is the capability wrapper around auth and the only production call site",
	"perm/perm_test.go":            "perm tests need to construct capabilities and out-of-bounds samples",
	"executor/operation.go":        "production default per-session local capability; the only execution path Grant",
	"executor/permission_test.go":  "tests need to construct capabilities and denial samples",
	"mcpserver/permission_test.go": "tests need to construct capabilities and denial samples",
}

func tripwireFind(source string) []string {
	var hits []string
	for i, line := range strings.Split(source, "\n") {
		if tripwireGrant.MatchString(line) {
			hits = append(hits, fmt.Sprintf("%d: %s", i+1, strings.TrimSpace(line)))
		}
	}
	return hits
}

func TestTripwireGrantReferences(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Dir(file)
	for {
		if _, err := os.Stat(filepath.Join(root, "go.mod")); err == nil {
			break
		}
		if filepath.Dir(root) == root {
			t.Fatalf("no go.mod found walking up from %s", file)
		}
		root = filepath.Dir(root)
	}
	for relative := range tripwireWhitelist {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(relative))); err != nil {
			t.Errorf("file for whitelist entry %q does not exist: %v", relative, err)
		}
	}
	err := filepath.Walk(root, func(path string, _ os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative := strings.TrimPrefix(filepath.ToSlash(path), filepath.ToSlash(root)+"/")
		if _, ok := tripwireWhitelist[relative]; ok || !strings.HasSuffix(path, ".go") {
			return nil
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, hit := range tripwireFind(string(source)) {
			t.Errorf("Grant outside the whitelist: %s:%s\nnew call sites must justify themselves in the whitelist.", relative, hit)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("scan failed: %v", err)
	}
}

func TestTripwireSelfTest(t *testing.T) {
	if hits := tripwireFind("auth.Grant(\"root\")\nvar escalate = auth.Grant\nauth.Attenuate(p)"); len(hits) != 2 {
		t.Fatalf("expected exactly 2 matching Grant lines, got: %v", hits)
	}
}
