package bash

import (
	"reassay/world"
	"strings"
)

func sedCommands(doc world.Doc, path string, op sedOp) (result1 []world.Op) {
	__ractx := &_racc88c6f5Ctx{v0: doc, v1: path, v2: op}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		_racc88c6f5RecoverReturn(value)
	}()
	defer func() {
		_racc88c6f5RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _racc88c6f5Ctx struct {
	v0     world.Doc
	v1     string
	v2     sedOp
	t3     []world.Op
	v4     uint64
	v5     []world.Op
	v6     int
	v7     string
	v8     uint64
	v9     string
	v10    uint64
	v11    uint64
	defers []func()
	t13    sedKind
	t14    []string
}

func (__ractx *_racc88c6f5Ctx) _racc88c6f5Step1() {
	__ractx.v4 = __ractx.v0.Count()
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5Case3() bool {
	return __ractx.t13 == sedSubst
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5RangeValue6() {
	__ractx.t14 = __ractx.v0.Lines
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5Step8() {
	__ractx.v8 = uint64(__ractx.v6) + 1
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5Cond10() bool {
	return __ractx.v2.addressed && (__ractx.v8 < __ractx.v2.from || __ractx.v8 > __ractx.v2.to)
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5Then11() {
	panic(_racc88c6f5Loop{id: 1, breakLoop: false})
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5If9() {
	if __ractx._racc88c6f5Cond10() {
		__ractx._racc88c6f5Then11()
	}
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5Cond13() bool {
	return __ractx.v2.global
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5Step15() {
	__ractx.v9 = strings.ReplaceAll(__ractx.v7, __ractx.v2.pattern, __ractx.v2.replacement)
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5Then14() {
	__ractx._racc88c6f5Step15()
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5If12() {
	if __ractx._racc88c6f5Cond13() {
		__ractx._racc88c6f5Then14()
		return
	} else {
		__ractx._racc88c6f5Else16()
	}
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5Step17() {
	__ractx.v9 = strings.Replace(__ractx.v7, __ractx.v2.pattern, __ractx.v2.replacement, 1)
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5Else16() {
	__ractx._racc88c6f5Step17()
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5Cond19() bool {
	return __ractx.v9 == __ractx.v7
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5Then20() {
	panic(_racc88c6f5Loop{id: 1, breakLoop: false})
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5If18() {
	if __ractx._racc88c6f5Cond19() {
		__ractx._racc88c6f5Then20()
	}
}
