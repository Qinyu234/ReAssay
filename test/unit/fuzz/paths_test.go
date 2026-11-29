package fuzz

import (
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	filesystemB "reassay/internal/alt/kernel/filesystem"
	accessA "reassay/internal/kernel/access"
	filesystemA "reassay/internal/kernel/filesystem"
	workspaceA "reassay/internal/user/workspace"
)

func obviousUnsafePath(value string) bool {
	if value == "" || strings.ContainsRune(value, 0) || strings.Contains(value, "\\") || strings.HasPrefix(value, "/") {
		return true
	}
	if len(value) >= 2 && value[1] == ':' && value[0] >= 'A' && value[0] <= 'Z' || len(value) >= 2 && value[1] == ':' && value[0] >= 'a' && value[0] <= 'z' {
		return true
	}
	for _, component := range strings.Split(value, "/") {
		if component == "" || component == "." || component == ".." {
			return true
		}
	}
	return false
}

func parseAPath(t testing.TB, value string) (string, error) {
	t.Helper()
	commands, err := filesystemA.Parse("cat " + strconv.Quote(value))
	if err != nil {
		return "", err
	}
	if len(commands) != 1 || commands[0].Path != value {
		t.Fatalf("A changed path %q: %#v", value, commands)
	}
	return commands[0].Path, nil
}

func parseAWorkspacePath(t testing.TB, value string) (string, error) {
	t.Helper()
	commands, err := workspaceA.Parse("cat " + strconv.Quote(value))
	if err != nil {
		return "", err
	}
	if len(commands) != 1 || commands[0].Path != value {
		t.Fatalf("A workspace changed path %q: %#v", value, commands)
	}
	return commands[0].Path, nil
}

func FuzzWorkspacePathValidation(f *testing.F) {
	seeds := []string{"a.txt", "src/main.go", "a b/c.txt", "é/🙂.txt", "../secret", "src/../../secret", "/etc/passwd", "C:/secret", "C:secret", `src\secret`, "a//b", "./a", "a/", ".", "..", "a/./b", "a/../b", "nul\x00byte", "CON", "COM1.txt"}
	for _, seed := range seeds {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, value string) {
		if len(value) > 2048 {
			return
		}
		parsed, errA := parseAPath(t, value)
		parsedWorkspace, errWorkspaceA := parseAWorkspacePath(t, value)
		cleaned, errB := filesystemB.ValidatePath(value, false)
		if obviousUnsafePath(value) {
			if errA == nil {
				t.Fatalf("A kernel accepted unsafe path %q", value)
			}
			if errWorkspaceA == nil {
				t.Fatalf("A workspace accepted unsafe path %q", value)
			}
			if errB == nil {
				t.Fatalf("B accepted unsafe path %q", value)
			}
			return
		}
		if errA == nil && parsed != value {
			t.Fatalf("A kernel normalized path %q to %q", value, parsed)
		}
		if errWorkspaceA == nil && parsedWorkspace != value {
			t.Fatalf("A workspace normalized path %q to %q", value, parsedWorkspace)
		}
		if errB == nil && cleaned != value {
			t.Fatalf("B normalized path %q to %q", value, cleaned)
		}
	})
}

func TestWorkspacePathValidation(t *testing.T) {
	cases := []struct {
		path  string
		valid bool
	}{
		{"a.txt", true},
		{"src/main.go", true},
		{"a b/c.txt", true},
		{"é/🙂.txt", true},
		{"../secret", false},
		{"src/../../secret", false},
		{"/etc/passwd", false},
		{"C:/secret", false},
		{"C:secret", false},
		{`src\secret`, false},
		{"a//b", false},
		{"./a", false},
		{"a/", false},
		{".", false},
		{"..", false},
		{"a/./b", false},
		{"a/../b", false},
		{"nul\x00byte", false},
		{"CON", false},
		{"COM1.txt", false},
	}
	for _, test := range cases {
		t.Run(strconv.Quote(test.path), func(t *testing.T) {
			_, errA := parseAPath(t, test.path)
			_, errWorkspaceA := parseAWorkspacePath(t, test.path)
			_, errB := filesystemB.ValidatePath(test.path, false)
			if test.valid {
				if errA != nil || errWorkspaceA != nil || errB != nil {
					t.Fatalf("valid path rejected: kernelA=%v workspaceA=%v B=%v", errA, errWorkspaceA, errB)
				}
			} else if errA == nil || errWorkspaceA == nil || errB == nil {
				t.Fatalf("unsafe path accepted: kernelA=%v workspaceA=%v B=%v", errA, errWorkspaceA, errB)
			}
		})
	}
}

func criticalRootPath(value string) bool {
	lower := strings.ToLower(value)
	return lower == ".reassay" || strings.HasPrefix(lower, ".reassay/") || lower == ".git/config" || strings.HasPrefix(lower, ".git/hooks/") || strings.HasPrefix(lower, ".env")
}

func TestCriticalPathGuards(t *testing.T) {
	cases := []struct {
		value    string
		critical bool
	}{
		{".reassay", true},
		{".reassay/events.jsonl", true},
		{".git", true},
		{".git/config", true},
		{".git/hooks/pre-commit", true},
		{".REASSAY/x", true},
		{".GIT/Hooks/x", true},
		{".env", true},
		{".env.local", true},
		{"src/main.go", false},
		{"safe/.git/config", false},
	}
	for _, test := range cases {
		t.Run(test.value, func(t *testing.T) {
			if accessA.UnsafePath(test.value) != test.critical {
				t.Fatalf("A critical guard = %v want %v", accessA.UnsafePath(test.value), test.critical)
			}
			_, err := filesystemB.ValidatePath(test.value, false)
			if (err != nil) != test.critical {
				t.Fatalf("B critical guard error = %v want critical=%v", err, test.critical)
			}
		})
	}
}

func FuzzCriticalPathGuards(f *testing.F) {
	for _, seed := range []string{".reassay/x", ".git/hooks/x", "src/main.go", "../.reassay/x", ".reassay\\x"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, value string) {
		if len(value) > 2048 || !utf8.ValidString(value) {
			return
		}
		guarded := accessA.UnsafePath(value)
		_, err := filesystemB.ValidatePath(value, false)
		rejected := err != nil
		if criticalRootPath(value) && !guarded {
			t.Fatalf("A guard allows critical path %q", value)
		}
		if criticalRootPath(value) && !rejected {
			t.Fatalf("B validator allows critical path %q", value)
		}
	})
}

func TestCriticalPathGuardSeeds(t *testing.T) {
	for _, value := range []string{".reassay/x", ".git/hooks/x", ".git/config", ".env", "src/main.go"} {
		t.Run(value, func(t *testing.T) {
			if criticalRootPath(value) && !accessA.UnsafePath(value) {
				t.Fatalf("A guard allows %q", value)
			}
			if criticalRootPath(value) {
				if _, err := filesystemB.ValidatePath(value, false); err == nil {
					t.Fatalf("B validator allows %q", value)
				}
			}
		})
	}
}
