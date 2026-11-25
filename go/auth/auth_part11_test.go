package auth

import "go/ast"

func (s *apiSurface) collectGen(generation *ast.GenDecl) {
	for _, spec := range generation.Specs {
		s.collectSpec(spec)
	}
}
func (s *apiSurface) collectSpec(spec ast.Spec) {
	switch value := spec.(type) {
	case *ast.TypeSpec:
		s.collectType(value)
	case *ast.ValueSpec:
		s.collectValues(value)
	}
}
func (s *apiSurface) collectType(named *ast.TypeSpec) {
	__ractx := &_rab30de192Ctx{v0: s, v1: named}
	defer func() {
		value := recover()
		_rab30de192RecoverReturn(value)
	}()
	defer func() {
		_rab30de192RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rab30de192Ctx struct {
	v0     *apiSurface
	v1     *ast.TypeSpec
	v2     *ast.StructType
	v3     bool
	v4     *ast.Field
	defers []func()
	t6     []*ast.Field
}

func (__ractx *_rab30de192Ctx) _rab30de192Cond2() bool {
	return !ast.IsExported(__ractx.v1.Name.Name)
}
func (__ractx *_rab30de192Ctx) _rab30de192Then3() {
	{
		panic(_rab30de192Return)
	}
}
func (__ractx *_rab30de192Ctx) _rab30de192If1() {
	if __ractx._rab30de192Cond2() {
		__ractx._rab30de192Then3()
	}
}
func (__ractx *_rab30de192Ctx) _rab30de192Step4() {
	__ractx.v0.found["type "+__ractx.v1.Name.Name] = true
}
func (__ractx *_rab30de192Ctx) _rab30de192Step5() {
	__ractx.v2, __ractx.v3 = __ractx.v1.Type.(*ast.StructType)
}
func (__ractx *_rab30de192Ctx) _rab30de192Cond7() bool {
	return !__ractx.v3
}
func (__ractx *_rab30de192Ctx) _rab30de192Then8() {
	{
		panic(_rab30de192Return)
	}
}
func (__ractx *_rab30de192Ctx) _rab30de192If6() {
	if __ractx._rab30de192Cond7() {
		__ractx._rab30de192Then8()
	}
}
func (__ractx *_rab30de192Ctx) _rab30de192RangeValue10() {
	__ractx.t6 = __ractx.v2.Fields.List
}
func (__ractx *_rab30de192Ctx) _rab30de192Step12() {
	__ractx.v0.collectField(__ractx.v1.Name.Name, __ractx.v4)
}
func (__ractx *_rab30de192Ctx) _rab30de192Loop11() {
	__ractx._rab30de192Step12()
}
func (__ractx *_rab30de192Ctx) _rab30de192Range9() {
	__ractx._rab30de192RangeValue10()
	for _, __ractx.v4 = range __ractx.t6 {
		if _rab30de192RunLoop(1, func() {
			__ractx._rab30de192Loop11()
		}) {
			return
		}
	}
}
func (__ractx *_rab30de192Ctx) execute() {
	__ractx._rab30de192If1()
	__ractx._rab30de192Step4()
	__ractx._rab30de192Step5()
	__ractx._rab30de192If6()
	__ractx._rab30de192Range9()
}
