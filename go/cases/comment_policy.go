package cases

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
)

func hasSourceComment(path string, raw []byte) (result1 bool, result2 error) {
	__ractx := &_raa153ba12Ctx{v0: path, v1: raw}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_raa153ba12RecoverReturn(value)
	}()
	defer func() {
		_raa153ba12RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raa153ba12Ctx struct {
	v0     string
	v1     []byte
	t2     bool
	t3     error
	v4     *ast.File
	v5     error
	v6     string
	defers []func()
}

func (__ractx *_raa153ba12Ctx) _raa153ba12Cond2() bool {
	return filepath.Ext(__ractx.v0) == ".go"
}
func (__ractx *_raa153ba12Ctx) _raa153ba12Step4() {
	__ractx.v4, __ractx.v5 = parser.ParseFile(token.NewFileSet(), __ractx.v0, __ractx.v1, parser.ParseComments)
}
func (__ractx *_raa153ba12Ctx) _raa153ba12Cond6() bool {
	return __ractx.v5 != nil
}
func (__ractx *_raa153ba12Ctx) _raa153ba12Then7() {
	{
		__ractx.t2, __ractx.t3 = false, fmt.Errorf("%s: parse Go source: %w", __ractx.v0, __ractx.v5)
		panic(_raa153ba12Return)
	}
}
func (__ractx *_raa153ba12Ctx) _raa153ba12If5() {
	if __ractx._raa153ba12Cond6() {
		__ractx._raa153ba12Then7()
	}
}
func (__ractx *_raa153ba12Ctx) _raa153ba12Then3() {
	__ractx._raa153ba12Step4()
	__ractx._raa153ba12If5()
	{
		__ractx.t2, __ractx.t3 = len(__ractx.v4.Comments) != 0, nil
		panic(_raa153ba12Return)
	}
}
func (__ractx *_raa153ba12Ctx) _raa153ba12If1() {
	if __ractx._raa153ba12Cond2() {
		__ractx._raa153ba12Then3()
	}
}
func (__ractx *_raa153ba12Ctx) _raa153ba12Step8() {
	__ractx.v6 = string(__ractx.v1)
}
func (__ractx *_raa153ba12Ctx) _raa153ba12Cond10() bool {
	return filepath.Ext(__ractx.v0) == ".py"
}
func (__ractx *_raa153ba12Ctx) _raa153ba12Then11() {
	{
		__ractx.t2, __ractx.t3 = strings.Contains(__ractx.v6, "#"), nil
		panic(_raa153ba12Return)
	}
}
func (__ractx *_raa153ba12Ctx) _raa153ba12If9() {
	if __ractx._raa153ba12Cond10() {
		__ractx._raa153ba12Then11()
	}
}
func (__ractx *_raa153ba12Ctx) execute() {
	__ractx._raa153ba12If1()
	__ractx._raa153ba12Step8()
	__ractx._raa153ba12If9()
	{
		__ractx.t2, __ractx.t3 = strings.Contains(__ractx.v6, "//") || strings.Contains(__ractx.v6, "/*"), nil
		panic(_raa153ba12Return)
	}
}

var _raa153ba12Return = &struct{}{}

type _raa153ba12Loop struct {
	id        int
	breakLoop bool
}
