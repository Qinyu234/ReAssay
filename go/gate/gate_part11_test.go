package gate

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func collectImports(t *testing.T, dir string) (result1 []string) {
	__ractx := &_rac7c17467Ctx{v0: t, v1: dir}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_rac7c17467RecoverReturn(value)
	}()
	defer func() {
		_rac7c17467RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rac7c17467Ctx struct {
	v0     *testing.T
	v1     string
	t2     []string
	v3     []os.DirEntry
	v4     error
	v5     map[string]bool
	v6     os.DirEntry
	v7     string
	v8     string
	v9     *ast.File
	v10    error
	v11    *ast.ImportSpec
	v12    string
	v13    error
	v14    []string
	v15    string
	defers []func()
	t17    []os.DirEntry
	t18    []*ast.ImportSpec
	t19    map[string]bool
}

func (__ractx *_rac7c17467Ctx) _rac7c17467Step1() {
	__ractx.v0.Helper()
}
func (__ractx *_rac7c17467Ctx) _rac7c17467Step2() {
	__ractx.v3, __ractx.v4 = os.ReadDir(__ractx.v1)
}
func (__ractx *_rac7c17467Ctx) _rac7c17467Cond4() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rac7c17467Ctx) _rac7c17467Step6() {
	__ractx.v0.Fatalf("cannot read directory %s: %v", __ractx.v1, __ractx.v4)
}
func (__ractx *_rac7c17467Ctx) _rac7c17467Then5() {
	__ractx._rac7c17467Step6()
}
func (__ractx *_rac7c17467Ctx) _rac7c17467If3() {
	if __ractx._rac7c17467Cond4() {
		__ractx._rac7c17467Then5()
	}
}
func (__ractx *_rac7c17467Ctx) _rac7c17467Step7() {
	__ractx.v5 = map[string]bool{}
}
func (__ractx *_rac7c17467Ctx) _rac7c17467RangeValue9() {
	__ractx.t17 = __ractx.v3
}
func (__ractx *_rac7c17467Ctx) _rac7c17467Step11() {
	__ractx.v7 = __ractx.v6.Name()
}
func (__ractx *_rac7c17467Ctx) _rac7c17467Cond13() bool {
	return _raAny(func() bool {
		return __ractx.v6.IsDir()
	}, func() bool {
		return !strings.HasSuffix(__ractx.v7, ".go")
	}, func() bool {
		return strings.HasSuffix(__ractx.v7, "_test.go")
	})
}
func (__ractx *_rac7c17467Ctx) _rac7c17467Then14() {
	panic(_rac7c17467Loop{id: 1, breakLoop: false})
}
func (__ractx *_rac7c17467Ctx) _rac7c17467If12() {
	if __ractx._rac7c17467Cond13() {
		__ractx._rac7c17467Then14()
	}
}
func (__ractx *_rac7c17467Ctx) _rac7c17467Step15() {
	__ractx.v8 = filepath.Join(__ractx.v1, __ractx.v7)
}
func (__ractx *_rac7c17467Ctx) _rac7c17467Step16() {
	__ractx.v9, __ractx.v10 = parser.ParseFile(token.NewFileSet(), __ractx.v8, nil, parser.ImportsOnly)
}
func (__ractx *_rac7c17467Ctx) _rac7c17467Cond18() bool {
	return __ractx.v10 != nil
}
func (__ractx *_rac7c17467Ctx) _rac7c17467Step20() {
	__ractx.v0.Fatalf("cannot parse imports in %s: %v", __ractx.v8, __ractx.v10)
}
