package auth

import (
	"go/ast"
	"testing"
)

func (__ractx *_ra426ac626Ctx) _ra426ac626Range11() {
	__ractx._ra426ac626RangeValue12()
	for _, __ractx.v6 = range __ractx.t8 {
		if _ra426ac626RunLoop(1, func() {
			__ractx._ra426ac626Loop13()
		}) {
			return
		}
	}
}
func (__ractx *_ra426ac626Ctx) execute() {
	__ractx._ra426ac626Step1()
	__ractx._ra426ac626Step2()
	__ractx._ra426ac626If3()
	__ractx._ra426ac626Step6()
	__ractx._ra426ac626If7()
	__ractx._ra426ac626Range11()
}

var _ra426ac626Return = &struct{}{}

type _ra426ac626Loop struct {
	id        int
	breakLoop bool
}

func _ra426ac626RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra426ac626RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra426ac626Return {
		panic(value)
	}
}
func _ra426ac626RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra426ac626RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra426ac626RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra426ac626Loop)
	if !_ra426ac626LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra426ac626LoopMatches(signal _ra426ac626Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra426ac626All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra426ac626Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (s *apiSurface) collectDecl(t *testing.T, decl ast.Decl) {
	t.Helper()
	switch value := decl.(type) {
	case *ast.FuncDecl:
		s.collectFunc(value)
	case *ast.GenDecl:
		s.collectGen(value)
	}
}
func (s *apiSurface) collectFunc(function *ast.FuncDecl) {
	if !ast.IsExported(function.Name.Name) {
		return
	}
	if function.Recv == nil {
		s.found["func "+function.Name.Name] = true
		return
	}
	receiver := receiverTypeName(function.Recv)
	s.found["method "+receiver+"."+function.Name.Name] = true
}
