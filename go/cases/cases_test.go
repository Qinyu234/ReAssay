package cases

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFixtureSuite(t *testing.T) {
	plans, err := ValidateSuite(FixtureDir)
	if err != nil {
		t.Fatal(err)
	}
	if err := CheckSources(FixtureDir); err != nil {
		t.Fatal(err)
	}
	if err := ensureNoGoComments(FixtureDir); err != nil {
		t.Fatal(err)
	}
	expected := map[string]string{
		"rust-wal-mvcc":          LanguageRust,
		"ts-schema-compiler":     LanguageTS,
		"go-dag-scheduler":       LanguageGo,
		"python-columnar-window": LanguagePy,
		"java-order-book":        LanguageJava,
	}
	if len(plans) != len(expected) {
		t.Fatalf("expected %d fixtures, got %d", len(expected), len(plans))
	}
	for _, plan := range plans {
		if expected[plan.ID] != plan.Lang {
			t.Errorf("unexpected fixture %s (%s)", plan.ID, plan.Lang)
		}
		dir := filepath.Join(FixtureDir, plan.ID)
		if err := CheckFixtureFiles(dir, plan); err != nil {
			t.Error(err)
		}
		count, err := sourceFileCount(dir)
		if err != nil {
			t.Fatal(err)
		}
		if count < 3 {
			t.Errorf("%s has only %d source files", plan.ID, count)
		}
	}
}

func TestManifestValidation(t *testing.T) {
	valid := validPlan()
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid manifest rejected: %v", err)
	}
	tests := []struct {
		name   string
		mutate func(*Plan)
	}{
		{"unknown language", func(plan *Plan) { plan.Lang = "c" }},
		{"id prefix", func(plan *Plan) { plan.ID = "other-case" }},
		{"missing title", func(plan *Plan) { plan.Title = "" }},
		{"timeout", func(plan *Plan) { plan.TimeoutSeconds = 1 }},
		{"program path", func(plan *Plan) { plan.Commands[0].Argv[0] = "C:\\cargo.exe" }},
		{"shell argument", func(plan *Plan) { plan.Commands[0].Argv = append(plan.Commands[0].Argv, "&calc") }},
		{"no offline cargo", func(plan *Plan) { plan.Commands[0].Argv = []string{"cargo", "test"} }},
		{"unsafe source", func(plan *Plan) { plan.SourceFiles[0] = "../outside" }},
		{"absolute source", func(plan *Plan) { plan.SourceFiles[0] = "/outside" }},
		{"missing acceptance", func(plan *Plan) { plan.Acceptance = nil }},
		{"commands and variants", func(plan *Plan) {
			plan.Variants = []Variant{{Name: "other", Commands: plan.Commands}}
		}},
		{"duplicate command", func(plan *Plan) { plan.Commands = append(plan.Commands, plan.Commands[0]) }},
		{"optional program", func(plan *Plan) { plan.Commands[0].Optional = true }},
		{"bad environment", func(plan *Plan) { plan.Commands[0].Env = map[string]string{"BAD-KEY": "x"} }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			plan := validPlan()
			test.mutate(&plan)
			if err := plan.Validate(); err == nil {
				t.Fatal("invalid manifest was accepted")
			}
		})
	}
}

func validPlan() Plan {
	return Plan{
		ID:             "rust-example",
		Lang:           LanguageRust,
		Title:          "Example",
		Description:    "Example fixture",
		TimeoutSeconds: 30,
		Commands: []Command{{
			Name: "tests",
			Argv: []string{"cargo", "test", "--offline"},
		}},
		Acceptance:      []string{"tests pass"},
		SourceFiles:     []string{"Cargo.toml", "src/lib.rs", "tests/lib.rs"},
		DeterminismNote: "offline and serial",
	}
}

func TestSourcePolicy(t *testing.T) {
	t.Run("comments", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "sample.js")
		if err := os.WriteFile(path, []byte("export const value = 1;\n// comment\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := CheckSources(dir); err == nil || !strings.Contains(err.Error(), "comments") {
			t.Fatalf("expected comment rejection, got %v", err)
		}
	})
	t.Run("go comments", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "sample.go")
		if err := os.WriteFile(path, []byte("package sample\n\n// comment\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := ensureNoGoComments(dir); err == nil || !strings.Contains(err.Error(), "Go comments") {
			t.Fatalf("expected Go comment rejection, got %v", err)
		}
	})
	t.Run("non ASCII Han", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "sample.py")
		if err := os.WriteFile(path, []byte("value = \"\\u4e2d\"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := CheckSources(dir); err == nil || !strings.Contains(err.Error(), "Chinese") {
			t.Fatalf("expected Chinese character rejection, got %v", err)
		}
	})
}

func TestCommandEnvironmentIsOffline(t *testing.T) {
	t.Setenv("GOPROXY", "https://example.invalid")
	env := commandEnv(Command{Env: map[string]string{"CASE_VALUE": "fixed"}}, t.TempDir())
	values := make(map[string]string)
	for _, item := range env {
		key, value, ok := strings.Cut(item, "=")
		if !ok {
			t.Fatalf("invalid environment entry %q", item)
		}
		upper := strings.ToUpper(key)
		if _, exists := values[upper]; exists {
			t.Fatalf("duplicate environment key %q", key)
		}
		values[upper] = value
	}
	for key, want := range map[string]string{
		"GOPROXY":                 "off",
		"GOSUMDB":                 "off",
		"GOTOOLCHAIN":             "local",
		"CARGO_NET_OFFLINE":       "true",
		"PYTHONDONTWRITEBYTECODE": "1",
		"PYTHONHASHSEED":          "0",
		"TZ":                      "UTC",
		"CASE_VALUE":              "fixed",
	} {
		if values[key] != want {
			t.Errorf("%s=%q, want %q", key, values[key], want)
		}
	}
}

func TestCopyTreeRejectsSymlinks(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "file.txt"), []byte("value"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := copyTree(src, dst); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dst, "file.txt"))
	if err != nil || string(raw) != "value" {
		t.Fatalf("copy failed: %q, %v", raw, err)
	}
	if err := os.Symlink(filepath.Join(src, "file.txt"), filepath.Join(src, "link.txt")); err != nil {
		t.Skipf("symlinks are unavailable: %v", err)
	}
	if err := copyTree(src, filepath.Join(dst, "second")); err == nil {
		t.Fatal("symlink was copied")
	}
}

func TestIntegrationCases(t *testing.T) {
	if !Enabled() {
		t.Skipf("set %s=1 to run toolchain integration cases", RunEnv)
	}
	dirs, err := Discover(FixtureDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range dirs {
		plan, err := Load(dir)
		if err != nil {
			t.Fatal(err)
		}
		t.Run(plan.ID, func(t *testing.T) {
			report, err := Run(context.Background(), dir, io.Discard)
			if errors.Is(err, ErrSkipped) {
				t.Skip(err)
			}
			if err != nil {
				t.Fatalf("%+v: %v", report.Commands, err)
			}
			if report.Status != "passed" {
				t.Fatalf("unexpected status %q", report.Status)
			}
			for _, command := range report.Commands {
				if command.Status == "failed" {
					t.Errorf("command %s failed", command.Name)
				}
			}
		})
	}
}
