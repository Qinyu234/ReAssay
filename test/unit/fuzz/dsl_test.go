package fuzz

import (
	"strings"
	"testing"
	"unicode/utf8"

	filesystemB "reassay/internal/alt/kernel/filesystem"
	filesystemA "reassay/internal/kernel/filesystem"
	workspaceA "reassay/internal/user/workspace"
)

var allowedACommands = map[string]bool{
	"ls": true, "cat": true, "stat": true, "mkdir": true, "write": true, "append": true,
	"rm": true, "mv": true, "cp": true, "tee": true, "echo": true, "sed": true, "truncate": true,
}

var allowedAWorkspaceCommands = map[string]bool{
	"ls": true, "cat": true, "stat": true, "mkdir": true, "write": true, "append": true,
	"rm": true, "mv": true, "cp": true,
}

var allowedBCommands = map[string]bool{
	"pwd": true, "cd": true, "ls": true, "stat": true, "cat": true, "head": true, "tail": true,
	"wc": true, "nl": true, "read": true, "grep": true, "find": true, "diff": true, "du": true,
	"touch": true, "mkdir": true, "rmdir": true, "rm": true, "write": true, "append": true,
	"echo": true, "tee": true, "truncate": true, "cp": true, "mv": true, "sed": true,
}

func inspectAParse(t testing.TB, source string) {
	t.Helper()
	commands, err := filesystemA.Parse(source)
	if err != nil {
		return
	}
	for _, command := range commands {
		if !allowedACommands[command.Name] {
			t.Fatalf("A accepted unregistered command %q", command.Name)
		}
		paths := []string{command.Path, command.SourcePath, command.TargetPath}
		if command.Name == "sed" {
			paths = []string{command.Path}
		}
		for _, value := range paths {
			if value != "" && obviousUnsafePath(value) {
				t.Fatalf("A accepted unsafe path %q in %q", value, command.Raw)
			}
		}
	}
}

func inspectAWorkspaceParse(t testing.TB, source string) {
	t.Helper()
	commands, err := workspaceA.Parse(source)
	if err != nil {
		return
	}
	for _, command := range commands {
		if !allowedAWorkspaceCommands[command.Name] {
			t.Fatalf("A workspace accepted unregistered command %q", command.Name)
		}
		for _, value := range []string{command.Path, command.SourcePath, command.TargetPath} {
			if value != "" && obviousUnsafePath(value) {
				t.Fatalf("A workspace accepted unsafe path %q in %q", value, command.Raw)
			}
		}
	}
}

func inspectBParse(t testing.TB, source string) {
	t.Helper()
	commands, err := filesystemB.Parse(source)
	if err != nil {
		return
	}
	for _, command := range commands {
		if !allowedBCommands[command.Name] {
			t.Fatalf("B accepted unregistered command %q", command.Name)
		}
		paths := append([]string(nil), command.PathList...)
		paths = append(paths, command.Path, command.SourcePath, command.TargetPath, command.Redirect)
		switch command.Name {
		case "cd", "stat", "diff", "cp", "mv":
			paths = append(paths, command.Args...)
		case "tee":
			paths = append(paths, command.Args...)
		}
		for _, value := range paths {
			if value == "" {
				continue
			}
			allowDirectory := command.Name == "cd" || command.Name == "ls" || command.Name == "find" || command.Name == "du"
			cleaned, err := filesystemB.ValidatePath(value, allowDirectory)
			if err != nil {
				t.Fatalf("B parsed but did not preflight path %q in %q: %v", value, command.Raw, err)
			}
			if cleaned != value || obviousUnsafePath(value) {
				t.Fatalf("B accepted unsafe path %q in %q", value, command.Raw)
			}
		}
	}
}

func FuzzRestrictedDSL(f *testing.F) {
	seeds := []string{
		"cat a.txt", "write a.txt --text hello", "append a.txt --text world", "mkdir dir", "cp a b", "mv a b", "rm a",
		"tee out --text hello", "echo hello >> out", "sed -i 's/a/b/' a.txt", "truncate -s 4 a.txt",
		"cat a | grep -n needle", "echo hello > out", "pwd", "cd dir", "head -n 2 a.txt",
		"eval rm a", "sh -c 'rm a'", "cat a; rm b", "cat $(whoami)", "cat `whoami`", "cat a |", "| cat a",
		"cat ../secret", "cp a ../secret", "write /tmp/x --text y", "cat 'unterminated", "cat a\\", "unknown a",
		"write .reassay/x --text y", "mkdir .git/hooks", "echo '$(touch x)' >> out", "write a --text '\x00'",
	}
	for _, seed := range seeds {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, source string) {
		if len(source) > 8192 {
			return
		}
		if !utf8.ValidString(source) {
			if _, err := filesystemA.Parse(source); err == nil {
				t.Fatalf("A accepted invalid UTF-8")
			}
			if _, err := workspaceA.Parse(source); err == nil {
				t.Fatalf("A workspace accepted invalid UTF-8")
			}
			if _, err := filesystemB.Parse(source); err == nil {
				t.Fatalf("B accepted invalid UTF-8")
			}
			return
		}
		inspectAParse(t, source)
		inspectAWorkspaceParse(t, source)
		inspectBParse(t, source)
	})
}

func TestRestrictedDSLTable(t *testing.T) {
	cases := []struct {
		source         string
		wantKernelA    bool
		wantWorkspaceA bool
		wantB          bool
	}{
		{"cat a.txt", true, true, true},
		{"write a.txt --text hello", true, true, true},
		{"append a.txt --text world", true, true, true},
		{"mkdir dir", true, true, true},
		{"cp a b", true, true, true},
		{"mv a b", true, true, true},
		{"rm a", true, true, true},
		{"tee out --text hello", true, true, true},
		{"echo hello >> out", true, true, true},
		{"sed -i 's/a/b/' a.txt", true, false, false},
		{"sed -i '1s/a/b/' a.txt", false, true, true},
		{"truncate -s 4 a.txt", false, true, true},
		{"truncate a.txt 4", false, false, false},
		{"cat a | grep -n needle", true, true, true},
		{"echo hello > out", true, true, true},
		{"pwd", true, true, true},
		{"cd dir", true, true, true},
		{"touch a", true, true, true},
		{"head -n 2 a.txt", true, true, true},
		{"eval rm a", false, false, false},
		{"sh -c 'rm a'", false, false, false},
		{"cat a; rm b", false, false, false},
		{"cat $(whoami)", false, false, false},
		{"cat `whoami`", false, false, false},
		{"cat a |", false, false, false},
		{"| cat a", false, false, false},
		{"cat ../secret", false, false, false},
		{"cp a ../secret", false, false, false},
		{"write /tmp/x --text y", false, false, false},
		{"cat 'unterminated", false, false, false},
		{"cat a\\", false, false, false},
		{"unknown a", false, false, false},
		{"write a --text '\x00'", false, false, false},
	}
	for _, test := range cases {
		t.Run(strings.ReplaceAll(test.source, "/", "_"), func(t *testing.T) {
			_, errKernelA := filesystemA.Parse(test.source)
			_, errWorkspaceA := workspaceA.Parse(test.source)
			_, errB := filesystemB.Parse(test.source)
			if (errKernelA == nil) != test.wantKernelA || (errWorkspaceA == nil) != test.wantWorkspaceA || (errB == nil) != test.wantB {
				t.Fatalf("parse acceptance kernelA=%v workspaceA=%v B=%v want %v/%v/%v: %q", errKernelA == nil, errWorkspaceA == nil, errB == nil, test.wantKernelA, test.wantWorkspaceA, test.wantB, test.source)
			}
			inspectAParse(t, test.source)
			inspectAWorkspaceParse(t, test.source)
			inspectBParse(t, test.source)
		})
	}
}
