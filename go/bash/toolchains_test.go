package bash

import (
	"reassay/world"
	"testing"
)

func TestSupportedToolchains(t *testing.T) {
	want := []string{"python3", "uv", "pytest", "node", "npm",
		"npx", "pnpm", "yarn", "tsc", "go", "gofmt", "cargo", "rustc",
		"rustup", "java", "javac", "jar", "clang", "clang++", "cl"}
	pinMap(t, "toolchainPrograms", toolchainPrograms, want)
}
func TestCLIsACCompilerToolchain(t *testing.T) {
	__ractx := &_ra1da63116Ctx{v0: t}
	defer func() {
		value := recover()
		_ra1da63116RecoverReturn(value)
	}()
	defer func() {
		_ra1da63116RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra1da63116Ctx struct {
	v0     *testing.T
	v1     []Atom
	v2     []world.Op
	defers []func()
}

func (__ractx *_ra1da63116Ctx) _ra1da63116Cond2() bool {
	return !Toolchain("cl") || !Supported("cl")
}
func (__ractx *_ra1da63116Ctx) _ra1da63116Step4() {
	__ractx.v0.Fatal("cl should be a toolchain program")
}
func (__ractx *_ra1da63116Ctx) _ra1da63116Then3() {
	__ractx._ra1da63116Step4()
}
func (__ractx *_ra1da63116Ctx) _ra1da63116If1() {
	if __ractx._ra1da63116Cond2() {
		__ractx._ra1da63116Then3()
	}
}
func (__ractx *_ra1da63116Ctx) _ra1da63116Step5() {
	__ractx.v1 = parseAtoms(__ractx.v0, "cl /nologo /c app.c")
}
func (__ractx *_ra1da63116Ctx) _ra1da63116Cond7() bool {
	return len(__ractx.v1) != 1
}
func (__ractx *_ra1da63116Ctx) _ra1da63116Step9() {
	__ractx.v0.Fatalf("cl parsed into %d atoms", len(__ractx.v1))
}
func (__ractx *_ra1da63116Ctx) _ra1da63116Then8() {
	__ractx._ra1da63116Step9()
}
func (__ractx *_ra1da63116Ctx) _ra1da63116If6() {
	if __ractx._ra1da63116Cond7() {
		__ractx._ra1da63116Then8()
	}
}
func (__ractx *_ra1da63116Ctx) _ra1da63116Cond11() bool {
	return !__ractx.v1[0].Write()
}
func (__ractx *_ra1da63116Ctx) _ra1da63116Step13() {
	__ractx.v0.Fatal("cl compilation is not read-only; Write() should be true")
}
func (__ractx *_ra1da63116Ctx) _ra1da63116Then12() {
	__ractx._ra1da63116Step13()
}
func (__ractx *_ra1da63116Ctx) _ra1da63116If10() {
	if __ractx._ra1da63116Cond11() {
		__ractx._ra1da63116Then12()
	}
}
func (__ractx *_ra1da63116Ctx) _ra1da63116Cond15() bool {
	return len(__ractx.v2) != 0
}
func (__ractx *_ra1da63116Ctx) _ra1da63116IfInit16() {
	__ractx.v2 = __ractx.v1[0].Effects()
}
func (__ractx *_ra1da63116Ctx) _ra1da63116Step18() {
	__ractx.v0.Fatalf("cl is a toolchain and must not produce ext.effect: %+v", __ractx.v2)
}
func (__ractx *_ra1da63116Ctx) _ra1da63116Then17() {
	__ractx._ra1da63116Step18()
}
