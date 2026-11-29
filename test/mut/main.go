package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

type mutation struct {
	id          string
	tree        string
	file        string
	token       string
	replacement string
}

var mutations = []mutation{
	{"A-HOST-GUARD", "A", "internal/user/api/api_middleware.go", "if !allowedHost(r.Host) {", "if allowedHost(r.Host) {"},
	{"A-TOKEN-EQUAL", "A", "internal/user/api/api_middleware.go", "return matched == 1", "return matched != 1"},
	{"A-BODY-LIMIT", "A", "internal/user/api/api_json.go", "if len(data) > maxRequestBodyBytes {", "if len(data) < maxRequestBodyBytes {"},
	{"A-STALE-SEQ", "A", "internal/kernel/tape/session_service.go", "if in.ExpectedSeq != state.session.NextSeq-1 {", "if in.ExpectedSeq == state.session.NextSeq-1 {"},
	{"A-SHA-LENGTH", "A", "internal/user/workspace/host.go", "return a.Kind == b.Kind && a.Size == b.Size && a.Mode == b.Mode && a.SHA256 == b.SHA256", "return a.Kind == b.Kind && a.Size == b.Size && a.Mode == b.Mode && len(a.SHA256) == len(b.SHA256)"},
	{"A-NO-ROLLBACK", "A", "internal/user/workspace/execute.go", "if err := h.applyInverse(opID, ca.ID, ca.Inverse); err != nil {", "if err := func() error { return nil }(); err != nil {"},
	{"A-NO-FAILCLOSED", "A", "internal/kernel/journal/store.go", "\t\tcase errors.Is(err, io.EOF):\n\t\t\tif len(line) > 0 {\n\t\t\t\treturn nil, 0, fmt.Errorf(\"%w: final record is not newline-terminated\", ErrCorrupt)\n\t\t\t}\n", "\t\tcase errors.Is(err, io.EOF):\n\t\t\tif len(line) > 0 {\n\t\t\t\t_ = line\n\t\t\t}\n"},
	{"B-HOST-GUARD", "B", "internal/alt/user/api/server.go", "if !allowedHost(r.Host) {", "if allowedHost(r.Host) {"},
	{"B-TOKEN-EQUAL", "B", "internal/alt/user/api/server.go", "return bearerToken != \"\" && constantTimeEqual(bearerToken, s.token)", "return bearerToken != \"\" || constantTimeEqual(bearerToken, s.token)"},
	{"B-BODY-LIMIT", "B", "internal/alt/user/api/json.go", "const maxJSONBytes = 1 << 20", "const maxJSONBytes = 1 << 30"},
	{"B-STALE-SEQ", "B", "internal/alt/kernel/tape/service.go", "if input.ExpectedSeq != current.Session.NextSeq-1 {", "if input.ExpectedSeq == current.Session.NextSeq-1 {"},
	{"B-SHA-LENGTH", "B", "internal/alt/kernel/filesystem/path.go", "func stateEqual(left, right PathState) bool {\n\tleft.Path = \"\"\n\tright.Path = \"\"\n\treturn left == right\n}", "func stateEqual(left, right PathState) bool {\n\tleft.Path = \"\"\n\tright.Path = \"\"\n\treturn left.Exists == right.Exists && left.Kind == right.Kind && left.Size == right.Size && left.Mode == right.Mode && len(left.SHA256) == len(right.SHA256)\n}"},
	{"B-NO-ROLLBACK", "B", "internal/alt/kernel/filesystem/engine.go", "return e.failAndRollback(ctx, &result, committed, stageIndex, failure, outcome, stageErr)", "_ = outcome; result.Status = StatusFailed; result.Failure = &failure; return result, stageErr"},
	{"B-NO-FAILCLOSED", "B", "internal/alt/kernel/journal/store.go", "if record.Checksum != \"\" && !strings.EqualFold(record.Checksum, checksum(record)) {", "if false && record.Checksum != \"\" && !strings.EqualFold(record.Checksum, checksum(record)) {"},
}

type testEvent struct {
	Action  string `json:"Action"`
	Test    string `json:"Test"`
	Package string `json:"Package"`
}

type testRun struct {
	exitCode int
	output   string
	failed   map[string]bool
}

func main() {
	scope := flag.String("scope", "hybrid", "hybrid or all")
	tree := flag.String("tree", "all", "A, B or all")
	keep := flag.Bool("keep", false, "keep the temporary copy")
	flag.Parse()

	root, err := findRoot()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	workspace, err := os.MkdirTemp("", "reassay-mut-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if !*keep {
		defer os.RemoveAll(workspace)
	} else {
		fmt.Printf("workspace: %s\n", workspace)
	}
	args := []string{"-count=1"}
	if *scope == "hybrid" {
		args = append(args, "./internal/hybrid/...")
	} else {
		args = append(args, "./...")
	}
	cleanDir := filepath.Join(workspace, "baseline")
	if err := copyTree(root, cleanDir); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if err := syncMirror(cleanDir); err != nil {
		fmt.Fprintf(os.Stderr, "baseline sync: %v\n", err)
		os.Exit(2)
	}
	baseline := runTests(cleanDir, args)
	fmt.Printf("baseline: exit=%d failed_tests=%d scope=%s\n", baseline.exitCode, len(baseline.failed), *scope)

	killed := 0
	survived := 0
	errors := 0
	for _, item := range mutations {
		if *tree != "all" && item.tree != *tree {
			continue
		}
		dir := filepath.Join(workspace, item.id)
		if err := copyTree(root, dir); err != nil {
			fmt.Printf("%-20s ERROR copy: %v\n", item.id, err)
			errors++
			continue
		}
		target := filepath.Join(dir, filepath.FromSlash(item.file))
		if count, err := applyMutation(target, item); err != nil {
			fmt.Printf("%-20s ERROR apply: %v\n", item.id, err)
			errors++
			continue
		} else if count != 1 {
			fmt.Printf("%-20s ERROR token count %d\n", item.id, count)
			errors++
			continue
		}
		if err := syncMirror(dir); err != nil {
			fmt.Printf("%-20s ERROR sync: %v\n", item.id, err)
			errors++
			continue
		}
		result := runTests(dir, args)
		newFailures := make([]string, 0)
		for name := range result.failed {
			if !baseline.failed[name] {
				newFailures = append(newFailures, name)
			}
		}
		sort.Strings(newFailures)
		buildFailure := result.exitCode != 0 && len(result.failed) == 0 && strings.Contains(result.output, "FAIL")
		if len(newFailures) > 0 || buildFailure {
			killed++
			fmt.Printf("%-20s KILLED    new_failures=%d %s\n", item.id, len(newFailures), shortNames(newFailures))
		} else {
			survived++
			fmt.Printf("%-20s SURVIVED  exit=%d\n", item.id, result.exitCode)
			fmt.Println(indentTail(result.output))
		}
	}
	fmt.Printf("summary: killed=%d survived=%d errors=%d\n", killed, survived, errors)
	if survived > 0 || errors > 0 {
		os.Exit(1)
	}
}

func findRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("go.mod not found")
		}
		dir = parent
	}
}

func copyTree(source, target string) error {
	skip := map[string]bool{
		".git": true, ".tmp": true, ".tools": true, ".scratch": true, ".opencode": true, ".vscode": true,
		"staging": true, "aesthetic": true, "docs": true, "node_modules": true,
	}
	return filepath.WalkDir(source, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		if relative == "." {
			return nil
		}
		parts := strings.Split(relative, string(filepath.Separator))
		if skip[parts[0]] {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if parts[0] == "test" && len(parts) > 1 && (parts[1] == "src" || parts[1] == "mut") {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		destination := filepath.Join(target, relative)
		if entry.IsDir() {
			return os.MkdirAll(destination, 0o700)
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			if runtime.GOOS == "windows" && info.IsDir() {
				return nil
			}
			return err
		}
		if err := os.MkdirAll(filepath.Dir(destination), 0o700); err != nil {
			return err
		}
		return os.WriteFile(destination, data, info.Mode().Perm())
	})
}

func applyMutation(target string, item mutation) (int, error) {
	data, err := os.ReadFile(target)
	if err != nil {
		return 0, err
	}
	text := string(data)
	count := strings.Count(text, item.token)
	if count == 0 {
		return 0, fmt.Errorf("token not found in %s", item.file)
	}
	updated := strings.Replace(text, item.token, item.replacement, 1)
	if updated == text {
		return 0, fmt.Errorf("replacement did not change %s", item.file)
	}
	return count, os.WriteFile(target, []byte(updated), 0o600)
}

func syncMirror(dir string) error {
	script := filepath.Join(dir, "test", "sync.ps1")
	command := exec.Command("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", script)
	command.Dir = dir
	output, err := command.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(output)))
	}
	return nil
}

func runTests(dir string, args []string) testRun {
	command := exec.Command("go", append([]string{"test", "-json"}, args...)...)
	command.Dir = filepath.Join(dir, "test", "src")
	var buffer bytes.Buffer
	command.Stdout = &buffer
	command.Stderr = &buffer
	err := command.Run()
	exitCode := 0
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			exitCode = exitError.ExitCode()
		} else {
			exitCode = -1
		}
	}
	failed := make(map[string]bool)
	scanner := bufio.NewScanner(&buffer)
	scanner.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	for scanner.Scan() {
		var event testEvent
		if json.Unmarshal(scanner.Bytes(), &event) != nil {
			continue
		}
		if event.Action == "fail" && event.Test != "" {
			failed[event.Package+"."+event.Test] = true
		}
	}
	return testRun{exitCode: exitCode, output: buffer.String(), failed: failed}
}

func shortNames(names []string) string {
	if len(names) == 0 {
		return ""
	}
	shown := names
	if len(shown) > 3 {
		shown = shown[:3]
	}
	parts := make([]string, 0, len(shown))
	for _, name := range shown {
		index := strings.LastIndex(name, "/")
		if index >= 0 {
			name = name[index+1:]
		}
		parts = append(parts, name)
	}
	result := strings.Join(parts, ",")
	if len(names) > len(shown) {
		result += ",..."
	}
	return result
}

func indentTail(output string) string {
	lines := strings.Split(strings.TrimSpace(output), "\n")
	if len(lines) > 12 {
		lines = lines[len(lines)-12:]
	}
	var builder strings.Builder
	for _, line := range lines {
		builder.WriteString("    ")
		builder.WriteString(line)
		builder.WriteByte('\n')
	}
	return strings.TrimRight(builder.String(), "\n")
}
