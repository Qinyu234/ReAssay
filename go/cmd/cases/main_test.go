package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestValidateCommand(t *testing.T) {
	t.Setenv("REASSAY_RUN_CASES", "")
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := run([]string{"-dir", "../../cases/testdata", "-validate"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit=%d stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "5 fixtures validated") {
		t.Fatalf("unexpected output: %s", stdout.String())
	}
	if strings.Contains(stdout.String(), "Set REASSAY_RUN_CASES") {
		t.Fatalf("explicit validation suggested integration: %s", stdout.String())
	}
}

func TestDefaultCommandOnlyValidates(t *testing.T) {
	t.Setenv("REASSAY_RUN_CASES", "")
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := run([]string{"-dir", "../../cases/testdata"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit=%d stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Set REASSAY_RUN_CASES=1") {
		t.Fatalf("missing opt-in guidance: %s", stdout.String())
	}
}

func TestJSONValidation(t *testing.T) {
	t.Setenv("REASSAY_RUN_CASES", "")
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := run([]string{"-dir", "../../cases/testdata", "-json", "-only", "rust-"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit=%d stderr=%s", code, stderr.String())
	}
	var results []outcome
	if err := json.Unmarshal(stdout.Bytes(), &results); err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].ID != "rust-wal-mvcc" || results[0].Status != "validated" {
		t.Fatalf("unexpected results: %+v", results)
	}
}

func TestListAndInvalidDirectory(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := run([]string{"-dir", "../../cases/testdata", "-list"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit=%d stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "python-columnar-window") {
		t.Fatalf("fixture missing from list: %s", stdout.String())
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"-dir", t.TempDir()}, &stdout, &stderr); code != 2 {
		t.Fatalf("expected exit 2, got %d", code)
	}
}
