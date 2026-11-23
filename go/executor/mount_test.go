package executor

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveMountDefaults(t *testing.T) {
	root := t.TempDir()
	mount, err := resolveMount("", "", root)
	if err != nil {
		t.Fatalf("解析默认挂载：%v", err)
	}
	absolute, err := filepath.Abs(root)
	if err != nil {
		t.Fatalf("取绝对路径：%v", err)
	}
	if mount.Project != filepath.Base(absolute) {
		t.Fatalf("默认 project = %q，期望 %q", mount.Project, filepath.Base(absolute))
	}
	if mount.Owner != defaultOwner() {
		t.Fatalf("默认 owner = %q，期望 %q", mount.Owner, defaultOwner())
	}
	if !mount.Valid() {
		t.Fatalf("默认挂载不合法：%+v", mount)
	}
}

func TestResolveMountKeepsExplicitNames(t *testing.T) {
	mount, err := resolveMount("alice", "proj", t.TempDir())
	if err != nil {
		t.Fatalf("解析显式挂载：%v", err)
	}
	if mount.Owner != "alice" || mount.Project != "proj" {
		t.Fatalf("挂载 = %+v", mount)
	}
}

func TestResolveMountRejectsInvalidNames(t *testing.T) {
	cases := []struct {
		name    string
		owner   string
		project string
	}{
		{name: "owner 空点", owner: ".", project: "proj"},
		{name: "owner 点点", owner: "..", project: "proj"},
		{name: "owner 斜杠", owner: "a/b", project: "proj"},
		{name: "owner 空格", owner: "a b", project: "proj"},
		{name: "project 冒号", owner: "alice", project: "a:b"},
		{name: "project 空", owner: "alice", project: ".."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := resolveMount(tc.owner, tc.project, t.TempDir()); err == nil {
				t.Fatalf("非法挂载 %q/%q 没被拒", tc.owner, tc.project)
			}
		})
	}
}

func TestValidMountName(t *testing.T) {
	for _, name := range []string{"alice", "a-b_c", "A1"} {
		if !validMountName(name) {
			t.Fatalf("%q 该合法", name)
		}
	}
	for _, name := range []string{"", ".", "..", "a/b", "a b", "a.b", "中文"} {
		if validMountName(name) {
			t.Fatalf("%q 该不合法", name)
		}
	}
}

func TestOpenRejectsMissingRoot(t *testing.T) {
	if _, err := Open(Config{}); err == nil {
		t.Fatal("缺 root 时 Open 该失败")
	}
}

func TestDefaultOwnerIsValid(t *testing.T) {
	if !validMountName(defaultOwner()) {
		t.Fatalf("默认 owner %q 不合法", defaultOwner())
	}
}

func TestOpenUsesStateDirectory(t *testing.T) {
	root := t.TempDir()
	if _, err := Open(Config{Root: root}); err != nil {
		t.Fatalf("Open：%v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".reassay")); err != nil {
		t.Fatalf("状态目录没建：%v", err)
	}
}
