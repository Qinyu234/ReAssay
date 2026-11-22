package cases

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"reassay/world"
)

func TestOpRegistry(t *testing.T) {
	if err := checkOpRegistry(world.Kinds()); err != nil {
		t.Fatal(err)
	}
	if err := checkOpLaws(); err != nil {
		t.Fatal(err)
	}
	if err := checkSpecReferences(filepath.Join("..", "..", "spec")); err != nil {
		t.Fatal(err)
	}
	if err := checkTestReferences(".."); err != nil {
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
	if err := checkGateToolchains(dirs); err != nil {
		t.Fatal(err)
	}
	used := make(map[world.Kind]bool)
	langs := make(map[string]bool)
	reads := 0
	ran := 0
	for _, dir := range dirs {
		plan, err := Load(dir)
		if err != nil {
			t.Fatalf("%s: %v", dir, err)
		}
		if got := baseName(dir); got != plan.ID {
			t.Errorf("%s: 目录名 %q 与 plan.json 的 id %q 不一致", dir, got, plan.ID)
		}
		langs[plan.Lang] = true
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
		reads += report.Reads
		for _, kind := range report.Ops {
			used[kind] = true
		}
	}
	if ran != len(dirs) {
		t.Logf("只跑了 %d/%d 格，跳过覆盖率门槛", ran, len(dirs))
		return
	}

	proven, unproven, err := checkOpCoverage(used)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("指令覆盖：已证 %v ；未证（靠单测/实测兜底）%v", proven, unproven)
	t.Logf("读事件 %d 条（只进会话，不进链）", reads)
	if reads == 0 {
		t.Fatal("十二格里一条读事件都没有：C6 等于没验")
	}

	for _, lang := range []string{"c", "go", "java", "py", "rust", "ts"} {
		if !langs[lang] {
			t.Fatalf("十二格里没有 %s 的用例；工具链声明了六种，用例就得有六种", lang)
		}
	}
}

func TestGateToolchains(t *testing.T) {
	dirs, err := Discover("testdata")
	if err != nil {
		t.Fatal(err)
	}
	if err := checkGateToolchains(dirs); err != nil {
		t.Fatal(err)
	}
	representatives := map[string]string{
		"c": "clang", "go": "go", "java": "javac", "py": "python3", "rust": "cargo", "ts": "node",
	}
	for lang, program := range representatives {
		if !supportedToolchain(program) {
			t.Fatalf("%s 的代表程序 %s 不在白名单里", lang, program)
		}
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
