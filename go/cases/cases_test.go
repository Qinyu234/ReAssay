package cases

// 用例是数据，断言在 run.go 里。这里只负责发现和跑。

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"reassay/world"
)

// TestOpRegistry 是词表卡口：world 加了 op 却没人写「它的逆元靠什么成立」，这里红。
func TestOpRegistry(t *testing.T) {
	if err := checkOpRegistry(world.Kinds()); err != nil {
		t.Fatal(err)
	}
	// 词表→证明的连接点：已证的条目必须在 spec 里找得到那个 lemma。
	if err := checkSpecReferences(filepath.Join("..", "..", "spec", "Inverse.dfy")); err != nil {
		t.Fatal(err)
	}
}

func TestCases(t *testing.T) {
	if err := checkOpRegistry(world.Kinds()); err != nil {
		t.Fatal(err)
	}
	dirs, err := Discover("testdata")
	if err != nil {
		t.Fatal(err)
	}
	used := make(map[world.Kind]bool)
	ran := 0
	for _, dir := range dirs {
		plan, err := Load(dir)
		if err != nil {
			t.Fatalf("%s: %v", dir, err)
		}
		if got := baseName(dir); got != plan.ID {
			t.Errorf("%s: 目录名 %q 与 plan.json 的 id %q 不一致", dir, got, plan.ID)
		}
		dir := dir
		var report Report
		t.Run(plan.ID, func(t *testing.T) {
			report, err = Run(context.Background(), dir, os.Stderr)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("记录 %d 条，指令 %v", report.Records, report.Ops)
		})
		if report.ID != "" {
			ran++
		}
		for _, kind := range report.Ops {
			used[kind] = true
		}
	}
	// -run 过滤时只跑了其中几格，覆盖率门槛不成立；但词表卡口照查。
	if ran != len(dirs) {
		t.Logf("只跑了 %d/%d 格，跳过覆盖率门槛", ran, len(dirs))
		return
	}

	// 十二格合起来必须真的覆盖到几种关键 op，否则「逆元对不对」只测了一种写法。
	proven, unproven, err := checkOpCoverage(used)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("指令覆盖：已证 %v ；未证（靠单测/实测兜底）%v", proven, unproven)
}

func baseName(dir string) string {
	for i := len(dir) - 1; i >= 0; i-- {
		if dir[i] == '/' || dir[i] == '\\' {
			return dir[i+1:]
		}
	}
	return dir
}
