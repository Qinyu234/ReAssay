package filesystem

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"reassay/world"
)

func undoAll(t *testing.T, w *world.World, chain *world.Chain, seed *world.Snapshot) {
	t.Helper()
	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) == 0 {
		t.Fatal("没有记录可撤")
	}
	if _, err := chain.UndoN(w, len(records)); err != nil {
		t.Fatalf("撤销：%v", err)
	}
	got, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Files) != len(seed.Files) {
		t.Fatalf("撤销后 %d 个文件，种子是 %d", len(got.Files), len(seed.Files))
	}
	for path, digest := range seed.Files {
		if got.Files[path] != digest {
			t.Fatalf("撤销后 %s 的 digest 变了", path)
		}
	}
}

func TestWritesAreRecordedAndReversible(t *testing.T) {
	cases := []struct {
		name   string
		seed   map[string]string
		script string
		exit   int
		after  func(t *testing.T, root string)
	}{
		{
			name: "echo 重定向新建文件", script: "echo hi > a.txt", exit: 0,
			after: func(t *testing.T, root string) {
				if _, err := os.Stat(filepath.Join(root, "a.txt")); err != nil {
					t.Fatalf("a.txt 应当存在：%v", err)
				}
			},
		},
		{
			name: "mkdir -p 建目录", script: "mkdir -p d/e", exit: 0,
			after: func(t *testing.T, root string) {
				if _, err := os.Stat(filepath.Join(root, "d", "e")); err != nil {
					t.Fatalf("d/e 应当存在：%v", err)
				}
			},
		},
		{
			name: "rm 删文件", seed: map[string]string{"a.txt": "keep me\n"}, script: "rm a.txt",
		},
		{
			name: "mv 改名", seed: map[string]string{"a.txt": "move me\n"}, script: "mv a.txt b.txt",
			after: func(t *testing.T, root string) {
				if _, err := os.Stat(filepath.Join(root, "a.txt")); err == nil {
					t.Fatal("a.txt 应当已经被移走")
				}
				if _, err := os.Stat(filepath.Join(root, "b.txt")); err != nil {
					t.Fatalf("b.txt 应当存在：%v", err)
				}
			},
		},
		{
			name: "sed -i 原地改", seed: map[string]string{"f.txt": "x\n"}, script: "sed -i 's/x/y/' f.txt",
		},
		{
			name: "工具 write", seed: map[string]string{"t.txt": "old\n"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m, w, chain := newManager(t, tc.seed)
			before, err := w.Capture()
			if err != nil {
				t.Fatal(err)
			}

			var exit int
			switch tc.name {
			case "工具 write":
				reply := m.Write("t.txt", "new\n", "call-1")
				if reply.Err != nil {
					t.Fatalf("write：%v", reply.Err)
				}
				exit = reply.Exit
			default:
				reply := m.Run(context.Background(), tc.script, "call-1")
				if reply.Err != nil {
					t.Fatalf("跑 %q：%v", tc.script, reply.Err)
				}
				exit = reply.Exit
			}
			if exit != tc.exit {
				t.Fatalf("退出码 %d，想要 %d", exit, tc.exit)
			}

			records, err := chain.Records()
			if err != nil {
				t.Fatal(err)
			}
			if len(records) != 1 {
				t.Fatalf("应恰好 1 条记录，实际 %d 条", len(records))
			}
			if records[0].Call != "call-1" {
				t.Errorf("记录的 call = %q，想要 call-1", records[0].Call)
			}
			if len(records[0].Pairs) == 0 {
				t.Fatal("记录里没有指令对")
			}
			if tc.after != nil {
				tc.after(t, w.Root())
			}

			undoAll(t, w, chain, before)
			if tc.name == "mkdir -p 建目录" {
				if _, err := os.Stat(filepath.Join(w.Root(), "d")); err == nil {
					t.Fatal("撤销后 d 还在：目录没有被逆元删掉")
				}
			}
		})
	}
}

func TestReadsLeaveNoRecord(t *testing.T) {
	m, w, chain := newManager(t, map[string]string{"a.txt": "hello\n"})
	for _, script := range []string{"cat a.txt", "grep -n hello a.txt", "ls", "go version"} {
		reply := m.Run(context.Background(), script, "")
		if reply.Err != nil {
			t.Fatalf("%q：%v", script, reply.Err)
		}
	}
	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 0 {
		t.Fatalf("只读操作留下了 %d 条记录", len(records))
	}
	_ = w
}

func TestExternalProgramWritesAreRecorded(t *testing.T) {
	unformatted := "package p\nfunc F( ){\nreturn\n}\n"
	m, w, chain := newManager(t, map[string]string{"p.go": unformatted})
	before, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}

	reply := m.Run(context.Background(), "gofmt -w p.go", "call-fmt")
	if reply.Err != nil {
		t.Fatalf("gofmt：%v", reply.Err)
	}
	if reply.Exit != 0 {
		t.Fatalf("gofmt 退出码 %d：%s", reply.Exit, reply.Output)
	}
	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 {
		t.Fatalf("gofmt 改了文件，却有 %d 条记录", len(records))
	}

	undoAll(t, w, chain, before)
	raw, err := os.ReadFile(filepath.Join(w.Root(), "p.go"))
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != unformatted {
		t.Fatalf("撤销后字节不一样：%q", raw)
	}
}

func TestExternalProgramFailureStillRecords(t *testing.T) {
	script := `package main

import (
	"fmt"
	"os"
)

func main() {
	os.WriteFile("out.txt", []byte("half"), 0o644)
	fmt.Println("wrote out.txt")
	os.Exit(3)
}
`
	m, w, chain := newManager(t, map[string]string{"fail.go": script})
	before, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}

	reply := m.Run(context.Background(), "go run fail.go", "call-go")
	if reply.Err != nil {
		t.Fatalf("跑 go run：%v", reply.Err)
	}
	if reply.Exit == 0 {
		t.Fatalf("应当以非零退出：%s", reply.Output)
	}
	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 {
		t.Fatalf("外部程序写了文件又失败，应当仍有 1 条记录，实际 %d 条", len(records))
	}
	if _, err := os.Stat(filepath.Join(w.Root(), "out.txt")); err != nil {
		t.Fatalf("out.txt 应当存在：%v", err)
	}

	undoAll(t, w, chain, before)
	if _, err := os.Stat(filepath.Join(w.Root(), "out.txt")); err == nil {
		t.Fatal("撤销后 out.txt 还在")
	}
}

func TestRefusedWriteLeavesNoRecord(t *testing.T) {
	m, _, chain := newManager(t, nil)
	reply := m.Run(context.Background(), "echo secret > .hidden", "call-dot")
	if reply.Err == nil && reply.Exit == 0 {
		t.Fatal("点开头的路径应当被拒")
	}
	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 0 {
		t.Fatalf("被拒的写留下了 %d 条记录", len(records))
	}
}
