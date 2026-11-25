package commentlint

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
)

func _rab2a2a417Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func scanGo(path string, data []byte) (result1 []Finding, result2 error) {
	__ractx := &_ra5a306602Ctx{v0: path, v1: data}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_ra5a306602RecoverReturn(value)
	}()
	defer func() {
		_ra5a306602RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra5a306602Ctx struct {
	v0     string
	v1     []byte
	t2     []Finding
	t3     error
	v4     *token.FileSet
	v5     *ast.File
	v6     error
	v7     *token.File
	v8     []Finding
	v9     *ast.CommentGroup
	v10    int
	v11    int
	v12    string
	v13    token.Position
	defers []func()
	t15    []*ast.CommentGroup
}

func (__ractx *_ra5a306602Ctx) _ra5a306602Step1() {
	__ractx.v4 = token.NewFileSet()
}
func (__ractx *_ra5a306602Ctx) _ra5a306602Step2() {
	__ractx.v5, __ractx.v6 = parser.ParseFile(__ractx.v4, __ractx.v0, __ractx.v1, parser.ParseComments)
}
func (__ractx *_ra5a306602Ctx) _ra5a306602Cond4() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra5a306602Ctx) _ra5a306602Then5() {
	{
		__ractx.t2, __ractx.t3 = nil, fmt.Errorf("failed to parse Go file %s: %w", __ractx.v0, __ractx.v6)
		panic(_ra5a306602Return)
	}
}
func (__ractx *_ra5a306602Ctx) _ra5a306602If3() {
	if __ractx._ra5a306602Cond4() {
		__ractx._ra5a306602Then5()
	}
}
func (__ractx *_ra5a306602Ctx) _ra5a306602Step6() {
	__ractx.v7 = __ractx.v4.File(__ractx.v5.Pos())
}
func (__ractx *_ra5a306602Ctx) _ra5a306602Cond8() bool {
	return __ractx.v7 == nil
}
func (__ractx *_ra5a306602Ctx) _ra5a306602Then9() {
	{
		__ractx.t2, __ractx.t3 = nil, fmt.Errorf("failed to parse Go file %s: invalid file position", __ractx.v0)
		panic(_ra5a306602Return)
	}
}
func (__ractx *_ra5a306602Ctx) _ra5a306602If7() {
	if __ractx._ra5a306602Cond8() {
		__ractx._ra5a306602Then9()
	}
}
func (__ractx *_ra5a306602Ctx) _ra5a306602Step10() {
	__ractx.v8 = make([]Finding, 0, len(__ractx.v5.Comments))
}
func (__ractx *_ra5a306602Ctx) _ra5a306602RangeValue12() {
	__ractx.t15 = __ractx.v5.Comments
}
func (__ractx *_ra5a306602Ctx) _ra5a306602Step14() {
	__ractx.v10 = __ractx.v7.Offset(__ractx.v9.Pos())
}
func (__ractx *_ra5a306602Ctx) _ra5a306602Step15() {
	__ractx.v11 = __ractx.v7.Offset(__ractx.v9.End())
}
