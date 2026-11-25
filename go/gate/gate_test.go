package gate

import (
	"os"
	"path/filepath"
	"testing"
)

var skipDirs = map[string]bool{".git": true, ".tools": true,
	".tmp": true, ".scratch": true, ".reassay": true, "node_modules": true, "archive": true}
var textExts = map[string]bool{".md": true, ".go": true, ".js": true, ".ps1": true, ".css": true, ".html": true}

func repoRoot(t *testing.T) (result1 string) {
	__ractx := &_ra3d8bcf95Ctx{v0: t}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra3d8bcf95RecoverReturn(value)
	}()
	defer func() {
		_ra3d8bcf95RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra3d8bcf95Ctx struct {
	v0     *testing.T
	t1     string
	v2     string
	v3     error
	v4     os.FileInfo
	v5     error
	v6     string
	defers []func()
}

func (__ractx *_ra3d8bcf95Ctx) _ra3d8bcf95Step1() {
	__ractx.v0.Helper()
}
func (__ractx *_ra3d8bcf95Ctx) _ra3d8bcf95Step2() {
	__ractx.v2, __ractx.v3 = os.Getwd()
}
func (__ractx *_ra3d8bcf95Ctx) _ra3d8bcf95Cond4() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra3d8bcf95Ctx) _ra3d8bcf95Step6() {
	__ractx.v0.Fatalf("cannot find the current directory: %v", __ractx.v3)
}
func (__ractx *_ra3d8bcf95Ctx) _ra3d8bcf95Then5() {
	__ractx._ra3d8bcf95Step6()
}
func (__ractx *_ra3d8bcf95Ctx) _ra3d8bcf95If3() {
	if __ractx._ra3d8bcf95Cond4() {
		__ractx._ra3d8bcf95Then5()
	}
}
func (__ractx *_ra3d8bcf95Ctx) _ra3d8bcf95Cond10() bool {
	return __ractx.v5 == nil && !__ractx.v4.IsDir()
}
func (__ractx *_ra3d8bcf95Ctx) _ra3d8bcf95IfInit11() {
	__ractx.v4, __ractx.v5 = os.Stat(filepath.Join(__ractx.v2, "go", "go.mod"))
}
func (__ractx *_ra3d8bcf95Ctx) _ra3d8bcf95Then12() {
	{
		__ractx.t1 = __ractx.v2
		panic(_ra3d8bcf95Return)
	}
}
func (__ractx *_ra3d8bcf95Ctx) _ra3d8bcf95If9() {
	__ractx._ra3d8bcf95IfInit11()
	if __ractx._ra3d8bcf95Cond10() {
		__ractx._ra3d8bcf95Then12()
	}
}
func (__ractx *_ra3d8bcf95Ctx) _ra3d8bcf95Step13() {
	__ractx.v6 = filepath.Dir(__ractx.v2)
}
func (__ractx *_ra3d8bcf95Ctx) _ra3d8bcf95Cond15() bool {
	return __ractx.v6 == __ractx.v2
}
func (__ractx *_ra3d8bcf95Ctx) _ra3d8bcf95Step17() {
	__ractx.v0.Fatalf("no repository root containing go/go.mod found walking up from %s", __ractx.v2)
}
