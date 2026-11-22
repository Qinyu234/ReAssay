package cases

// 用例是数据，断言在 run.go 里。这里只负责发现和跑。

import (
	"context"
	"os"
	"testing"
)

func TestCases(t *testing.T) {
	dirs, err := Discover("testdata")
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range dirs {
		plan, err := Load(dir)
		if err != nil {
			t.Fatalf("%s: %v", dir, err)
		}
		if got := baseName(dir); got != plan.ID {
			t.Errorf("%s: 目录名 %q 与 plan.json 的 id %q 不一致", dir, got, plan.ID)
		}
		dir := dir
		t.Run(plan.ID, func(t *testing.T) {
			if _, err := Run(context.Background(), dir, os.Stderr); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func baseName(dir string) string {
	for i := len(dir) - 1; i >= 0; i-- {
		if dir[i] == '/' || dir[i] == '\\' {
			return dir[i+1:]
		}
	}
	return dir
}
