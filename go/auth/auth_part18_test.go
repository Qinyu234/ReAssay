package auth

import "go/ast"

func _ra8b45cc7cRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8b45cc7cRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8b45cc7cRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8b45cc7cLoop)
	if !_ra8b45cc7cLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8b45cc7cLoopMatches(signal _ra8b45cc7cLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8b45cc7cAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8b45cc7cAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func receiverTypeName(expr *ast.FieldList) (result1 string) {
	__ractx := &_rada923635Ctx{v0: expr}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_rada923635RecoverReturn(value)
	}()
	defer func() {
		_rada923635RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rada923635Ctx struct {
	v0     *ast.FieldList
	t1     string
	v2     ast.Expr
	v3     *ast.StarExpr
	v4     bool
	v5     *ast.Ident
	v6     bool
	defers []func()
}

func (__ractx *_rada923635Ctx) _rada923635Cond2() bool {
	return __ractx.v0 == nil || len(__ractx.v0.List) == 0
}
func (__ractx *_rada923635Ctx) _rada923635Then3() {
	{
		__ractx.t1 = ""
		panic(_rada923635Return)
	}
}
func (__ractx *_rada923635Ctx) _rada923635If1() {
	if __ractx._rada923635Cond2() {
		__ractx._rada923635Then3()
	}
}
func (__ractx *_rada923635Ctx) _rada923635Step4() {
	__ractx.v2 = __ractx.v0.List[0].Type
}
func (__ractx *_rada923635Ctx) _rada923635Cond6() bool {
	return __ractx.v4
}
func (__ractx *_rada923635Ctx) _rada923635IfInit7() {
	__ractx.v3, __ractx.v4 = __ractx.v2.(*ast.StarExpr)
}
func (__ractx *_rada923635Ctx) _rada923635Step9() {
	__ractx.v2 = __ractx.v3.X
}
func (__ractx *_rada923635Ctx) _rada923635Then8() {
	__ractx._rada923635Step9()
}
func (__ractx *_rada923635Ctx) _rada923635If5() {
	__ractx._rada923635IfInit7()
	if __ractx._rada923635Cond6() {
		__ractx._rada923635Then8()
	}
}
