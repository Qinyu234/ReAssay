package bash

import "reassay/world"

func _raee23e28fAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func diffStep(w *world.World, left, right string) (result1 string, result2 []world.Pair, result3 error) {
	__ractx := &_ra5309f706Ctx{v0: w, v1: left, v2: right}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		result3 = __ractx.t5
		_ra5309f706RecoverReturn(value)
	}()
	defer func() {
		_ra5309f706RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra5309f706Ctx struct {
	v0     *world.World
	v1     string
	v2     string
	t3     string
	t4     []world.Pair
	t5     error
	v6     []byte
	v7     error
	v8     []byte
	v9     []string
	v10    []string
	v11    []string
	v12    int
	v13    int
	v14    string
	v15    string
	v16    bool
	v17    bool
	defers []func()
}

func (__ractx *_ra5309f706Ctx) _ra5309f706Step1() {
	__ractx.v6, __ractx.v7 = __ractx.v0.ReadBytes(__ractx.v1)
}
func (__ractx *_ra5309f706Ctx) _ra5309f706Cond3() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra5309f706Ctx) _ra5309f706Then4() {
	{
		__ractx.t3, __ractx.t4, __ractx.t5 = "", nil, __ractx.v7
		panic(_ra5309f706Return)
	}
}
func (__ractx *_ra5309f706Ctx) _ra5309f706If2() {
	if __ractx._ra5309f706Cond3() {
		__ractx._ra5309f706Then4()
	}
}
func (__ractx *_ra5309f706Ctx) _ra5309f706Step5() {
	__ractx.v8, __ractx.v7 = __ractx.v0.ReadBytes(__ractx.v2)
}
func (__ractx *_ra5309f706Ctx) _ra5309f706Cond7() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra5309f706Ctx) _ra5309f706Then8() {
	{
		__ractx.t3, __ractx.t4, __ractx.t5 = "", nil, __ractx.v7
		panic(_ra5309f706Return)
	}
}
func (__ractx *_ra5309f706Ctx) _ra5309f706If6() {
	if __ractx._ra5309f706Cond7() {
		__ractx._ra5309f706Then8()
	}
}
func (__ractx *_ra5309f706Ctx) _ra5309f706Step9() {
	__ractx.v9 = splitTextLines(string(__ractx.v6))
}
func (__ractx *_ra5309f706Ctx) _ra5309f706Step10() {
	__ractx.v10 = splitTextLines(string(__ractx.v8))
}
func (__ractx *_ra5309f706Ctx) _ra5309f706Step11() {
	__ractx.v12 = max(len(__ractx.v9), len(__ractx.v10))
}
func (__ractx *_ra5309f706Ctx) _ra5309f706Init13() {
	__ractx.v13 = 0
}
func (__ractx *_ra5309f706Ctx) _ra5309f706Cond14() bool {
	return __ractx.v13 < __ractx.v12
}
