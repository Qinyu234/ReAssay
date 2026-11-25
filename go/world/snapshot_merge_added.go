package world

import "fmt"

func mergeAdded(w *World, added []string, usedAdded map[string]bool, pairs *[]Pair) (result1 error) {
	__ractx := &_ra815826b6Ctx{v0: w, v1: added, v2: usedAdded, v3: pairs}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		_ra815826b6RecoverReturn(value)
	}()
	defer func() {
		_ra815826b6RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra815826b6Ctx struct {
	v0     *World
	v1     []string
	v2     map[string]bool
	v3     *[]Pair
	t4     error
	v5     string
	v6     []byte
	v7     error
	defers []func()
	t9     []string
}

func (__ractx *_ra815826b6Ctx) _ra815826b6RangeValue2() {
	__ractx.t9 = __ractx.v1
}
func (__ractx *_ra815826b6Ctx) _ra815826b6Cond5() bool {
	return __ractx.v2[__ractx.v5]
}
func (__ractx *_ra815826b6Ctx) _ra815826b6Then6() {
	panic(_ra815826b6Loop{id: 1, breakLoop: false})
}
func (__ractx *_ra815826b6Ctx) _ra815826b6If4() {
	if __ractx._ra815826b6Cond5() {
		__ractx._ra815826b6Then6()
	}
}
func (__ractx *_ra815826b6Ctx) _ra815826b6Step7() {
	__ractx.v6, __ractx.v7 = __ractx.v0.ReadBytes(__ractx.v5)
}
func (__ractx *_ra815826b6Ctx) _ra815826b6Cond9() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra815826b6Ctx) _ra815826b6Then10() {
	{
		__ractx.t4 = fmt.Errorf("external program created %s but it cannot be read; refusing to record: %w",
			__ractx.v5, __ractx.v7)
		panic(_ra815826b6Return)
	}
}
func (__ractx *_ra815826b6Ctx) _ra815826b6If8() {
	if __ractx._ra815826b6Cond9() {
		__ractx._ra815826b6Then10()
	}
}
func (__ractx *_ra815826b6Ctx) _ra815826b6Step11() {
	*__ractx.v3 = append(*__ractx.v3, Pair{Forward: Op{Kind: KindRedirect,
		Path: __ractx.v5, Content: __ractx.v6}, Inverse: Op{Kind: KindUnlink, Path: __ractx.v5}})
}
func (__ractx *_ra815826b6Ctx) _ra815826b6Loop3() {
	__ractx._ra815826b6If4()
	__ractx._ra815826b6Step7()
	__ractx._ra815826b6If8()
	__ractx._ra815826b6Step11()
}
func (__ractx *_ra815826b6Ctx) _ra815826b6Range1() {
	__ractx._ra815826b6RangeValue2()
	for _, __ractx.v5 = range __ractx.t9 {
		if _ra815826b6RunLoop(1, func() {
			__ractx._ra815826b6Loop3()
		}) {
			return
		}
	}
}
func (__ractx *_ra815826b6Ctx) execute() {
	__ractx._ra815826b6Range1()
	{
		__ractx.t4 = nil
		panic(_ra815826b6Return)
	}
}

var _ra815826b6Return = &struct{}{}

type _ra815826b6Loop struct {
	id        int
	breakLoop bool
}
