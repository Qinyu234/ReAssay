package bash

// ReadPaths 是近似：这里钉住它认什么、不认什么。宁可少记，不能把写记成读。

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
		{name: "head 跳过 -n 与数字", script: "head -n 5 a.txt", want: []string{"a.txt"}},
		{name: "grep 不把模式当路径", script: "grep -n foo a.txt", want: []string{"a.txt"}},
		{name: "grep 通配只记现有文件", script: "grep -n foo '*.txt'", want: []string{"a.txt", "b.txt"}},
		{name: "grep 扫全世界不记", script: "grep foo", want: nil},
		{name: "重定向目标不是读", script: "echo hi > out.txt", want: nil},
		{name: "管道下游不产生路径", script: "cat a.txt | sort | uniq", want: []string{"a.txt"}},
		{name: "管道里的 grep 不记模式", script: "cat a.txt | grep foo", want: []string{"a.txt"}},
		{name: "cd 不是读", script: "cd d", want: nil},
		{name: "不存在的路径丢掉", script: "cat missing.txt", want: nil},
		{name: "目录参数去重并排序", script: "cat b.txt a.txt b.txt", want: []string{"a.txt", "b.txt"}},
		{name: "diff 两个路径", script: "diff a.txt b.txt", want: []string{"a.txt", "b.txt"}},
		{name: "ls 目录", script: "ls d", want: []string{"d"}},
		{name: "find 目录", script: "find d -name '*.txt'", want: []string{"d"}},
		{name: "子目录视角", cwd: "/d", script: "cat c.txt", want: []string{"d/c.txt"}},
		{name: "挂载点之外丢掉", script: "cat /etc/passwd", want: nil},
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
				t.Fatalf("%q 没有原子", tc.script)
			}
			got := ReadPaths(w, script.Atoms[0], cwd)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("ReadPaths(%q) = %v, want %v", tc.script, got, tc.want)
			}
		})
	}
}
