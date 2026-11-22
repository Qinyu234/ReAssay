package bash

import (
	"sort"
	"testing"
)

func TestSupportedToolchains(t *testing.T) {
	want := []string{
		"python3", "uv", "pytest",
		"node", "npm", "npx", "pnpm", "yarn", "tsc",
		"go", "gofmt",
		"cargo", "rustc", "rustup",
		"java", "javac", "jar",
		"clang", "clang++",
	}
	pinMap(t, "toolchainPrograms", toolchainPrograms, want)
}

func TestEffectPrograms(t *testing.T) {
	want := []string{
		"git",
		"docker", "docker-compose", "kubectl", "helm", "kind", "k3s",
		"curl",
	}
	pinMap(t, "effectPrograms", effectPrograms, want)
}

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

func TestEffectProgramsAreObservable(t *testing.T) {
	for program := range effectPrograms {
		if _, ok := effectKind(program); !ok {
			t.Errorf("%s 在 effectPrograms 里，但 effectKind 不认识它：效果会悄悄漏记", program)
		}
	}
}

func TestRefusedPrograms(t *testing.T) {
	refused := []string{
		"python", "py", "pip", "pip3",
		"dotnet", "swift", "kotlinc",
		"mvn", "gradle", "make", "cmake",
		"gcc", "g++",
		"bun", "deno",
		"wget",
	}
	for _, name := range refused {
		if Supported(name) {
			t.Fatalf("%s 被放行了：它没有对应的两格用例，产物形状没人看过", name)
		}
	}
	if !isProgram("./build.sh") {
		t.Fatal("./build.sh 应该能跑：它是工程自己的可执行文件")
	}
	if !Supported("git") || Toolchain("git") {
		t.Fatal("git 应当是效果程序，不是工具链")
	}
	if !Supported("curl") || Toolchain("curl") {
		t.Fatal("curl 应当是效果程序，不是工具链")
	}
}
