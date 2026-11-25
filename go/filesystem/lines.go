package filesystem

import (
	"fmt"
	"strings"
)

func numberLines(content string, offset, limit int) (result1 string, result2 int) {
	__ractx := &_ra26c74bb6Ctx{v0: content, v1: offset, v2: limit}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		_ra26c74bb6RecoverReturn(value)
	}()
	defer func() {
		_ra26c74bb6RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra26c74bb6Ctx struct {
	v0     string
	v1     int
	v2     int
	t3     string
	t4     int
	v5     []string
	v6     int
	v7     int
	v8     strings.Builder
	v9     int
	v10    int
	v11    string
	defers []func()
}

func (__ractx *_ra26c74bb6Ctx) _ra26c74bb6Step1() {
	__ractx.v5 = splitLines(__ractx.v0)
	__ractx.v6 = __ractx.v1 - 1
}
func (__ractx *_ra26c74bb6Ctx) _ra26c74bb6Cond3() bool {
	return __ractx.v6 > len(__ractx.v5)
}
func (__ractx *_ra26c74bb6Ctx) _ra26c74bb6Step5() {
	__ractx.v6 = len(__ractx.v5)
}
func (__ractx *_ra26c74bb6Ctx) _ra26c74bb6Then4() {
	__ractx._ra26c74bb6Step5()
}
func (__ractx *_ra26c74bb6Ctx) _ra26c74bb6If2() {
	if __ractx._ra26c74bb6Cond3() {
		__ractx._ra26c74bb6Then4()
	}
}
func (__ractx *_ra26c74bb6Ctx) _ra26c74bb6Step6() {
	__ractx.v7 = __ractx.v6 + __ractx.v2
}
func (__ractx *_ra26c74bb6Ctx) _ra26c74bb6Cond8() bool {
	return __ractx.v7 > len(__ractx.v5)
}
func (__ractx *_ra26c74bb6Ctx) _ra26c74bb6Step10() {
	__ractx.v7 = len(__ractx.v5)
}
func (__ractx *_ra26c74bb6Ctx) _ra26c74bb6Then9() {
	__ractx._ra26c74bb6Step10()
}
func (__ractx *_ra26c74bb6Ctx) _ra26c74bb6If7() {
	if __ractx._ra26c74bb6Cond8() {
		__ractx._ra26c74bb6Then9()
	}
}
func (__ractx *_ra26c74bb6Ctx) _ra26c74bb6Step11() {
	__ractx.v9 = 0
}
func (__ractx *_ra26c74bb6Ctx) _ra26c74bb6Init13() {
	__ractx.v10 = __ractx.v6
}
func (__ractx *_ra26c74bb6Ctx) _ra26c74bb6Cond14() bool {
	return __ractx.v10 < __ractx.v7
}
func (__ractx *_ra26c74bb6Ctx) _ra26c74bb6Step16() {
	__ractx.v11 = fmt.Sprintf("%d\t%s\n", __ractx.v10+1, __ractx.v5[__ractx.v10])
}
func (__ractx *_ra26c74bb6Ctx) _ra26c74bb6Cond18() bool {
	return __ractx.v8.Len()+len(__ractx.v11)+100 > readMaxBytes
}
func (__ractx *_ra26c74bb6Ctx) _ra26c74bb6Then19() {
	panic(_ra26c74bb6Loop{id: 1, breakLoop: true})
}
func (__ractx *_ra26c74bb6Ctx) _ra26c74bb6If17() {
	if __ractx._ra26c74bb6Cond18() {
		__ractx._ra26c74bb6Then19()
	}
}
