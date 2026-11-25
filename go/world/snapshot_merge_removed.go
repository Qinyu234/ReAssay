package world

import (
	"sort"
	"strings"
)

func mergeRemoved(w *World, before *Snapshot, removed []string,
	renamed map[string]bool, pairs *[]Pair) (result1 error) {
	__ractx := &_ra127a4e19Ctx{v0: w, v1: before, v2: removed, v3: renamed, v4: pairs}
	defer func() {
		value := recover()
		result1 = __ractx.t5
		_ra127a4e19RecoverReturn(value)
	}()
	defer func() {
		_ra127a4e19RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra127a4e19Ctx struct {
	v0     *World
	v1     *Snapshot
	v2     []string
	v3     map[string]bool
	v4     *[]Pair
	t5     error
	v6     []string
	v7     string
	v8     string
	v9     []byte
	v10    bool
	v11    error
	v12    error
	v13    Pair
	defers []func()
	t15    []string
	t16    []string
}

func (__ractx *_ra127a4e19Ctx) _ra127a4e19Step1() {
	__ractx.v6 = make([]string, 0, len(__ractx.v2))
}
func (__ractx *_ra127a4e19Ctx) _ra127a4e19RangeValue3() {
	__ractx.t15 = __ractx.v2
}
func (__ractx *_ra127a4e19Ctx) _ra127a4e19Cond6() bool {
	return !__ractx.v3[__ractx.v7]
}
func (__ractx *_ra127a4e19Ctx) _ra127a4e19Step8() {
	__ractx.v6 = append(__ractx.v6, __ractx.v7)
}
func (__ractx *_ra127a4e19Ctx) _ra127a4e19Then7() {
	__ractx._ra127a4e19Step8()
}
func (__ractx *_ra127a4e19Ctx) _ra127a4e19If5() {
	if __ractx._ra127a4e19Cond6() {
		__ractx._ra127a4e19Then7()
	}
}
func (__ractx *_ra127a4e19Ctx) _ra127a4e19Loop4() {
	__ractx._ra127a4e19If5()
}
func (__ractx *_ra127a4e19Ctx) _ra127a4e19Range2() {
	__ractx._ra127a4e19RangeValue3()
	for _, __ractx.v7 = range __ractx.t15 {
		if _ra127a4e19RunLoop(1, func() {
			__ractx._ra127a4e19Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra127a4e19Ctx) _ra127a4e19Step9() {
	sort.Slice(__ractx.v6, func(i, j int) bool {
		di, dj := strings.Count(__ractx.v6[i], "/"), strings.Count(__ractx.v6[j], "/")
		if di != dj {
			return di > dj
		}
		return __ractx.v6[i] < __ractx.v6[j]
	})
}
func (__ractx *_ra127a4e19Ctx) _ra127a4e19RangeValue11() {
	__ractx.t16 = __ractx.v6
}
func (__ractx *_ra127a4e19Ctx) _ra127a4e19Step13() {
	__ractx.v9, __ractx.v10, __ractx.v11 = __ractx.v0.PriorBytes(__ractx.v1, __ractx.v8)
}
func (__ractx *_ra127a4e19Ctx) _ra127a4e19Cond15() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra127a4e19Ctx) _ra127a4e19Then16() {
	{
		__ractx.t5 = __ractx.v11
		panic(_ra127a4e19Return)
	}
}
