package bash

import "testing"

type _rac9e7dcf1Ctx struct {
	v0     *testing.T
	v1     []string
	v2     string
	defers []func()
	t4     []string
}

func (__ractx *_rac9e7dcf1Ctx) _rac9e7dcf1Step1() {
	__ractx.v1 = []string{"python", "py", "pip", "pip3", "dotnet",
		"swift", "kotlinc", "mvn", "gradle", "make", "cmake", "gcc", "g++", "bun", "deno", "wget"}
}
func (__ractx *_rac9e7dcf1Ctx) _rac9e7dcf1RangeValue3() {
	__ractx.t4 = __ractx.v1
}
func (__ractx *_rac9e7dcf1Ctx) _rac9e7dcf1Cond6() bool {
	return Supported(__ractx.v2)
}
func (__ractx *_rac9e7dcf1Ctx) _rac9e7dcf1Step8() {
	__ractx.v0.Fatalf("%s was allowed: it has no corresponding two-case tests, so n"+
		"obody has inspected the output shape", __ractx.v2)
}
func (__ractx *_rac9e7dcf1Ctx) _rac9e7dcf1Then7() {
	__ractx._rac9e7dcf1Step8()
}
func (__ractx *_rac9e7dcf1Ctx) _rac9e7dcf1If5() {
	if __ractx._rac9e7dcf1Cond6() {
		__ractx._rac9e7dcf1Then7()
	}
}
func (__ractx *_rac9e7dcf1Ctx) _rac9e7dcf1Loop4() {
	__ractx._rac9e7dcf1If5()
}
func (__ractx *_rac9e7dcf1Ctx) _rac9e7dcf1Range2() {
	__ractx._rac9e7dcf1RangeValue3()
	for _, __ractx.v2 = range __ractx.t4 {
		if _rac9e7dcf1RunLoop(1, func() {
			__ractx._rac9e7dcf1Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_rac9e7dcf1Ctx) _rac9e7dcf1Cond10() bool {
	return !isProgram("./build.sh")
}
func (__ractx *_rac9e7dcf1Ctx) _rac9e7dcf1Step12() {
	__ractx.v0.Fatal("./build.sh should run: it is the project's own executable")
}
func (__ractx *_rac9e7dcf1Ctx) _rac9e7dcf1Then11() {
	__ractx._rac9e7dcf1Step12()
}
func (__ractx *_rac9e7dcf1Ctx) _rac9e7dcf1If9() {
	if __ractx._rac9e7dcf1Cond10() {
		__ractx._rac9e7dcf1Then11()
	}
}
func (__ractx *_rac9e7dcf1Ctx) _rac9e7dcf1Cond14() bool {
	return !Supported("git") || Toolchain("git")
}
func (__ractx *_rac9e7dcf1Ctx) _rac9e7dcf1Step16() {
	__ractx.v0.Fatal("git should be an effect program, not a toolchain")
}
func (__ractx *_rac9e7dcf1Ctx) _rac9e7dcf1Then15() {
	__ractx._rac9e7dcf1Step16()
}
func (__ractx *_rac9e7dcf1Ctx) _rac9e7dcf1If13() {
	if __ractx._rac9e7dcf1Cond14() {
		__ractx._rac9e7dcf1Then15()
	}
}
func (__ractx *_rac9e7dcf1Ctx) _rac9e7dcf1Cond18() bool {
	return !Supported("curl") || Toolchain("curl")
}
func (__ractx *_rac9e7dcf1Ctx) _rac9e7dcf1Step20() {
	__ractx.v0.Fatal("curl should be an effect program, not a toolchain")
}
func (__ractx *_rac9e7dcf1Ctx) _rac9e7dcf1Then19() {
	__ractx._rac9e7dcf1Step20()
}
