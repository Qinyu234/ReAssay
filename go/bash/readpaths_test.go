package bash

import (
	"reflect"
	"testing"
)

func TestReadPathsApproximation(t *testing.T) {
	w := newNamespaceWorld(t, map[string]string{
		"a.txt":   "foo\n",
		"b.txt":   "bar\n",
		"d/c.txt": "baz\n",
	})
	mount := testMount()

	cases := []struct {
		name   string
		cwd    string
		script string
		want   []string
	}{
		{name: "cat", script: "cat a.txt", want: []string{"a.txt"}},
		{name: "head skips -n and the number", script: "head -n 5 a.txt", want: []string{"a.txt"}},
		{name: "grep does not treat the pattern as a path", script: "grep -n foo a.txt", want: []string{"a.txt"}},
		{name: "grep wildcard records only existing files", script: "grep -n foo '*.txt'", want: []string{"a.txt", "b.txt"}},
		{name: "grep over the whole world records nothing", script: "grep foo", want: nil},
		{name: "redirect target is not a read", script: "echo hi > out.txt", want: nil},
		{name: "downstream pipeline stages produce no paths", script: "cat a.txt | sort | uniq", want: []string{"a.txt"}},
		{name: "grep in a pipeline does not record the pattern", script: "cat a.txt | grep foo", want: []string{"a.txt"}},
		{name: "cd is not a read", script: "cd d", want: nil},
		{name: "missing paths are dropped", script: "cat missing.txt", want: nil},
		{name: "duplicate arguments are deduplicated and sorted",
			script: "cat b.txt a.txt b.txt", want: []string{"a.txt", "b.txt"}},
		{name: "diff with two paths", script: "diff a.txt b.txt", want: []string{"a.txt", "b.txt"}},
		{name: "ls a directory", script: "ls d", want: []string{"d"}},
		{name: "find in a directory", script: "find d -name '*.txt'", want: []string{"d"}},
		{name: "subdirectory view", cwd: "/d", script: "cat c.txt", want: []string{"d/c.txt"}},
		{name: "paths outside the mount are dropped", script: "cat /etc/passwd", want: nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cwd := mount.Path()
			if tc.cwd != "" {
				cwd += tc.cwd
			}
			script, err := ParseScript(tc.script)
			if err != nil {
				t.Fatalf("ParseScript(%q): %v", tc.script, err)
			}
			if len(script.Atoms) == 0 {
				t.Fatalf("%q has no atoms", tc.script)
			}
			got := ReadPaths(w, script.Atoms[0], cwd)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("ReadPaths(%q) = %v, want %v", tc.script, got, tc.want)
			}
		})
	}
}
