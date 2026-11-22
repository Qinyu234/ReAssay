package bash

// 工具链白名单的卡口：这张表就是「支持哪些语言」的唯一出处。
//
// 为什么要一条测试钉死它：白名单同时是**声明**和**行为**。声明在
// core/SEMANTICS.md 与 BashTool 的描述里，行为在 defaultPrograms 里；三处
// 漂开的时候，模型会照描述去试一个已经不放行的程序，或者反过来——工程里
// 悄悄多了一种没人验过产物形状的编译器。

import (
	"sort"
	"testing"
)

// TestSupportedToolchains 钉死这张表本身。
//
// 改这张表必须同时改这里和 core/SEMANTICS.md：不是防手滑，是防「顺手加一个」
// 绕过「先给这种语言写两格用例」的约定。
func TestSupportedToolchains(t *testing.T) {
	want := []string{
		// python3
		"python3", "uv", "pytest",
		// typescript / javascript
		"node", "npm", "npx", "pnpm", "yarn", "tsc",
		// go
		"go", "gofmt",
		// rust
		"cargo", "rustc", "rustup",
		// java
		"java", "javac", "jar",
		// clang
		"clang", "clang++",
		// 不是工具链
		"git",
	}
	sort.Strings(want)

	got := make([]string, 0, len(defaultPrograms))
	for name := range defaultPrograms {
		got = append(got, name)
	}
	sort.Strings(got)

	if len(got) != len(want) {
		t.Fatalf("白名单有 %d 项，期望 %d 项：\n got = %v\nwant = %v", len(got), len(want), got, want)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("白名单第 %d 项 = %q，期望 %q：\n got = %v\nwant = %v", index, got[index], want[index], got, want)
		}
	}
}

// TestRefusedPrograms 是反向断言：明确不放行的那些必须真的不在表里。
func TestRefusedPrograms(t *testing.T) {
	refused := []string{
		"python", "py", "pip", "pip3", // Windows 的占位程序 + 我们不支持的安装方式
		"dotnet", "swift", "kotlinc", // 没验过产物形状的编译器
		"mvn", "gradle", "make", "cmake",
		"gcc", "g++", // C 只用 clang
		"bun", "deno", "curl",
	}
	for _, name := range refused {
		if Supported(name) {
			t.Fatalf("%s 被放行了：它没有对应的两格用例，产物形状没人看过", name)
		}
	}
	// 世界里的可执行文件仍然能跑：白名单管的是系统程序，不是工程自己的脚本。
	if !isProgram("./build.sh") {
		t.Fatal("./build.sh 应该能跑：它是工程自己的可执行文件")
	}
}
