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
		"clang", "clang++", "cl",
	}
	pinMap(t, "toolchainPrograms", toolchainPrograms, want)
}

func TestCLIsACCompilerToolchain(t *testing.T) {
	if !Toolchain("cl") || !Supported("cl") {
		t.Fatal("cl should be a toolchain program")
	}
	atoms := parseAtoms(t, "cl /nologo /c app.c")
	if len(atoms) != 1 {
		t.Fatalf("cl parsed into %d atoms", len(atoms))
	}
	if !atoms[0].Write() {
		t.Fatal("cl compilation is not read-only; Write() should be true")
	}
	if effects := atoms[0].Effects(); len(effects) != 0 {
		t.Fatalf("cl is a toolchain and must not produce ext.effect: %+v", effects)
	}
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
		t.Fatalf("%s has %d entries, want %d:\n got = %v\nwant = %v", name, len(got), len(sorted), got, sorted)
	}
	for index := range sorted {
		if got[index] != sorted[index] {
			t.Fatalf("%s entry %d = %q, want %q:\n got = %v\nwant = %v", name, index, got[index], sorted[index], got, sorted)
		}
	}
}

func TestEffectProgramsAreObservable(t *testing.T) {
	for program := range effectPrograms {
		if _, ok := effectKind(program); !ok {
			t.Errorf("%s is in effectPrograms but effectKind does not know it: effects would be silently missed", program)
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
			t.Fatalf("%s was allowed: it has no corresponding two-case tests, so nobody has inspected the output shape", name)
		}
	}
	if !isProgram("./build.sh") {
		t.Fatal("./build.sh should run: it is the project's own executable")
	}
	if !Supported("git") || Toolchain("git") {
		t.Fatal("git should be an effect program, not a toolchain")
	}
	if !Supported("curl") || Toolchain("curl") {
		t.Fatal("curl should be an effect program, not a toolchain")
	}
}
