package executor

import (
	"go/ast"
	"os"
	"strings"
	"testing"
)

func _ra1a74192eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra1a74192eLoop)
	if !_ra1a74192eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra1a74192eLoopMatches(signal _ra1a74192eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra1a74192eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra1a74192eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestExecutorDoesNotWriteSessions(t *testing.T) {
	__ractx := &_ra7b577479Ctx{v0: t}
	defer func() {
		value := recover()
		_ra7b577479RecoverReturn(value)
	}()
	defer func() {
		_ra7b577479RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra7b577479Ctx struct {
	v0     *testing.T
	v1     map[string]bool
	v2     []os.DirEntry
	v3     error
	v4     os.DirEntry
	v5     string
	v6     *ast.File
	v7     error
	v8     *ast.ImportSpec
	v9     string
	v10    error
	defers []func()
	t12    []os.DirEntry
	t13    []*ast.ImportSpec
}

func (__ractx *_ra7b577479Ctx) _ra7b577479Step1() {
	__ractx.v1 = map[string]bool{"reassay/store": true,
		"reassay/modelserver": true, "reassay/mcpserver": true, "reassay/configuration": true}
}
func (__ractx *_ra7b577479Ctx) _ra7b577479Step2() {
	__ractx.v2, __ractx.v3 = os.ReadDir(".")
}
func (__ractx *_ra7b577479Ctx) _ra7b577479Cond4() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra7b577479Ctx) _ra7b577479Step6() {
	__ractx.v0.Fatalf("read directory: %v", __ractx.v3)
}
func (__ractx *_ra7b577479Ctx) _ra7b577479Then5() {
	__ractx._ra7b577479Step6()
}
func (__ractx *_ra7b577479Ctx) _ra7b577479If3() {
	if __ractx._ra7b577479Cond4() {
		__ractx._ra7b577479Then5()
	}
}
func (__ractx *_ra7b577479Ctx) _ra7b577479RangeValue8() {
	__ractx.t12 = __ractx.v2
}
func (__ractx *_ra7b577479Ctx) _ra7b577479Step10() {
	__ractx.v5 = __ractx.v4.Name()
}
func (__ractx *_ra7b577479Ctx) _ra7b577479Cond12() bool {
	return _raAny(func() bool {
		return __ractx.v4.IsDir()
	}, func() bool {
		return !strings.HasSuffix(__ractx.v5, ".go")
	}, func() bool {
		return strings.HasSuffix(__ractx.v5, "_test.go")
	})
}
