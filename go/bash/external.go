package bash

import (
	"fmt"
	"os"
	"path/filepath"
	"reassay/world"
)

var toolchainPrograms = map[string]bool{"python3": true,
	"uv": true, "pytest": true, "node": true, "npm": true,
	"npx": true, "pnpm": true, "yarn": true, "tsc": true,
	"go": true, "gofmt": true, "cargo": true, "rustc": true,
	"rustup": true, "java": true, "javac": true, "jar": true, "clang": true, "clang++": true, "cl": true}
var effectPrograms = map[string]bool{"git": true, "docker": true,
	"docker-compose": true, "kubectl": true, "helm": true, "kind": true, "k3s": true, "curl": true}
var takeFingerprint = func(w *world.World) (world.StateFingerprint, error) {
	return w.ScanFingerprint()
}

func resetScratch(w *world.World) (result1 error) {
	__ractx := &_rabec2f855Ctx{v0: w}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_rabec2f855RecoverReturn(value)
	}()
	defer func() {
		_rabec2f855RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rabec2f855Ctx struct {
	v0     *world.World
	t1     error
	v2     os.FileInfo
	v3     error
	v4     string
	v5     error
	defers []func()
}

func (__ractx *_rabec2f855Ctx) _rabec2f855Step1() {
	__ractx.v2, __ractx.v3 = os.Lstat(__ractx.v0.State())
}
func (__ractx *_rabec2f855Ctx) _rabec2f855Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rabec2f855Ctx) _rabec2f855Then4() {
	{
		__ractx.t1 = __ractx.v3
		panic(_rabec2f855Return)
	}
}
func (__ractx *_rabec2f855Ctx) _rabec2f855If2() {
	if __ractx._rabec2f855Cond3() {
		__ractx._rabec2f855Then4()
	}
}
func (__ractx *_rabec2f855Ctx) _rabec2f855Cond6() bool {
	return !__ractx.v2.IsDir() || __ractx.v2.Mode()&os.ModeSymlink != 0
}
func (__ractx *_rabec2f855Ctx) _rabec2f855Then7() {
	{
		__ractx.t1 = fmt.Errorf("%s is not a real directory (%s)", world.StateDir, __ractx.v2.Mode())
		panic(_rabec2f855Return)
	}
}
func (__ractx *_rabec2f855Ctx) _rabec2f855If5() {
	if __ractx._rabec2f855Cond6() {
		__ractx._rabec2f855Then7()
	}
}
func (__ractx *_rabec2f855Ctx) _rabec2f855Step8() {
	__ractx.v4 = filepath.Join(__ractx.v0.State(), "tmp")
}
func (__ractx *_rabec2f855Ctx) _rabec2f855Cond10() bool {
	return __ractx.v5 != nil
}
func (__ractx *_rabec2f855Ctx) _rabec2f855IfInit11() {
	__ractx.v5 = os.RemoveAll(__ractx.v4)
}
func (__ractx *_rabec2f855Ctx) _rabec2f855Then12() {
	{
		__ractx.t1 = __ractx.v5
		panic(_rabec2f855Return)
	}
}
func (__ractx *_rabec2f855Ctx) _rabec2f855If9() {
	__ractx._rabec2f855IfInit11()
	if __ractx._rabec2f855Cond10() {
		__ractx._rabec2f855Then12()
	}
}
