package auth

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

func collectAPISurface(t *testing.T) apiSurface {
	t.Helper()
	surface := apiSurface{t: t, found: map[string]bool{},
		rightsFields: map[string]bool{}, optionsFields: map[string]bool{}, fset: token.NewFileSet()}
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read package directory: %v", err)
	}
	for _, entry := range entries {
		surface.collectEntry(t, entry)
	}
	return surface
}
func (s *apiSurface) collectEntry(t *testing.T, entry os.DirEntry) {
	__ractx := &_ra426ac626Ctx{v0: s, v1: t, v2: entry}
	defer func() {
		value := recover()
		_ra426ac626RecoverReturn(value)
	}()
	defer func() {
		_ra426ac626RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra426ac626Ctx struct {
	v0     *apiSurface
	v1     *testing.T
	v2     os.DirEntry
	v3     string
	v4     *ast.File
	v5     error
	v6     ast.Decl
	defers []func()
	t8     []ast.Decl
}

func (__ractx *_ra426ac626Ctx) _ra426ac626Step1() {
	__ractx.v1.Helper()
}
func (__ractx *_ra426ac626Ctx) _ra426ac626Step2() {
	__ractx.v3 = __ractx.v2.Name()
}
func (__ractx *_ra426ac626Ctx) _ra426ac626Cond4() bool {
	return _raAny(func() bool {
		return __ractx.v2.IsDir()
	}, func() bool {
		return !strings.HasSuffix(__ractx.v3, ".go")
	}, func() bool {
		return strings.HasSuffix(__ractx.v3, "_test.go")
	})
}
func (__ractx *_ra426ac626Ctx) _ra426ac626Then5() {
	{
		panic(_ra426ac626Return)
	}
}
func (__ractx *_ra426ac626Ctx) _ra426ac626If3() {
	if __ractx._ra426ac626Cond4() {
		__ractx._ra426ac626Then5()
	}
}
func (__ractx *_ra426ac626Ctx) _ra426ac626Step6() {
	__ractx.v4, __ractx.v5 = parser.ParseFile(__ractx.v0.fset, __ractx.v3, nil, 0)
}
func (__ractx *_ra426ac626Ctx) _ra426ac626Cond8() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra426ac626Ctx) _ra426ac626Step10() {
	__ractx.v1.Fatalf("parse %s: %v", __ractx.v3, __ractx.v5)
}
func (__ractx *_ra426ac626Ctx) _ra426ac626Then9() {
	__ractx._ra426ac626Step10()
}
func (__ractx *_ra426ac626Ctx) _ra426ac626If7() {
	if __ractx._ra426ac626Cond8() {
		__ractx._ra426ac626Then9()
	}
}
func (__ractx *_ra426ac626Ctx) _ra426ac626RangeValue12() {
	__ractx.t8 = __ractx.v4.Decls
}
func (__ractx *_ra426ac626Ctx) _ra426ac626Step14() {
	__ractx.v0.collectDecl(__ractx.v1, __ractx.v6)
}
func (__ractx *_ra426ac626Ctx) _ra426ac626Loop13() {
	__ractx._ra426ac626Step14()
}
