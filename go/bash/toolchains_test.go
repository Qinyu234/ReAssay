package bash

// 工具链白名单的卡口：这两张表就是「支持哪些程序」的唯一出处。
//
// 为什么要一条测试钉死它：白名单同时是**声明**和**行为**。声明在
// core/SEMANTICS.md 与 BashTool 的描述里，行为在 toolchainPrograms /
// effectPrograms 里；三处漂开的时候，模型会照描述去试一个已经不放行的程序，
// 或者反过来——工程里悄悄多了一种没人验过产物形状的编译器。
//
// 现在分成两档：工具链的产物落在世界里，由快照 diff 记账；效果程序的效果
// 落在世界之外，由 ext.effect 记（见 core/EFFECTS.md）。两档都要能跑，
// 但「可逆」的承诺完全不同。

import (
	"sort"
	"testing"
)

// TestSupportedToolchains 钉死工具链表本身。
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
	}
	pinMap(t, "toolchainPrograms", toolchainPrograms, want)
}

// TestEffectPrograms 钉死效果程序表。
//
// 和工具链表同一条规矩：改这里必须同时改测试、core/SEMANTICS.md 与
// core/EFFECTS.md。git 从工具链挪到这里，不是因为能跑，而是因为它的状态
// 在 .git/——世界的点前缀之外，快照看不见。
func TestEffectPrograms(t *testing.T) {
	want := []string{
		"git",
		"docker", "docker-compose", "kubectl", "helm", "kind", "k3s",
		"curl",
	}
	pinMap(t, "effectPrograms", effectPrograms, want)
}

// pinMap 两个方向都查：表里多一项是没人认领的放行，少一项是声明失效。
func pinMap(t *testing.T, name string, table map[string]bool, want []string) {
	t.Helper()
	sorted := append([]string(nil), want...)
	sort.Strings(sorted)

	got := make([]string, 0, len(table))
	for program := range table {
		got = append(got, program)
	}
	sort.Strings(got)

	if len(got) != len(sorted) {
		t.Fatalf("%s 有 %d 项，期望 %d 项：\n got = %v\nwant = %v", name, len(got), len(sorted), got, sorted)
	}
	for index := range sorted {
		if got[index] != sorted[index] {
			t.Fatalf("%s 第 %d 项 = %q，期望 %q：\n got = %v\nwant = %v", name, index, got[index], sorted[index], got, sorted)
		}
	}
}

// TestEffectProgramsAreObservable 保证每个效果程序都有观察点。
//
// 表里放行一个程序，却不在 effectKind 里给它归类，结果就是「能跑、却一条
// 效果都不记」——那是最糟的一种：看起来支持了，实际上悄悄漏账。
func TestEffectProgramsAreObservable(t *testing.T) {
	for program := range effectPrograms {
		if _, ok := effectKind(program); !ok {
			t.Errorf("%s 在 effectPrograms 里，但 effectKind 不认识它：效果会悄悄漏记", program)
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
		"bun", "deno",
		"wget", // 网络效果只用 curl 这一条观察路径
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
	// git 还在白名单里，但不再是工具链：它的产物在 .git/，diff 记不到。
	if !Supported("git") || Toolchain("git") {
		t.Fatal("git 应当是效果程序，不是工具链")
	}
	// curl 现在能跑（效果记成 tier 2），但绝不会被当成工具链。
	if !Supported("curl") || Toolchain("curl") {
		t.Fatal("curl 应当是效果程序，不是工具链")
	}
}
