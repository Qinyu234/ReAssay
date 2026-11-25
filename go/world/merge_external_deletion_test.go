package world

import "testing"

func TestMergeExternalDeletesDeepPathsFirst(t *testing.T) {
	__ractx := &_raeb8edaf9Ctx{v0: t}
	defer func() {
		value := recover()
		_raeb8edaf9RecoverReturn(value)
	}()
	defer func() {
		_raeb8edaf9RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raeb8edaf9Ctx struct {
	v0     *testing.T
	v1     *World
	v2     string
	v3     string
	v4     error
	v5     *Snapshot
	v6     error
	v7     string
	v8     error
	v9     *Snapshot
	v10    []Pair
	v11    []string
	v12    Pair
	v13    []string
	defers []func()
	t15    map[string]string
	t16    []string
	t17    []Pair
}

func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9RangeValue3() {
	__ractx.t15 = map[string]string{"a/b/c.txt": "c", "a/d.txt": "d", "top.txt": "t"}
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9Cond6() bool {
	return __ractx.v4 != nil
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9IfInit7() {
	__ractx.v4 = __ractx.v1.WriteBytes(__ractx.v2, []byte(__ractx.v3))
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9Step9() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9Then8() {
	__ractx._raeb8edaf9Step9()
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9If5() {
	__ractx._raeb8edaf9IfInit7()
	if __ractx._raeb8edaf9Cond6() {
		__ractx._raeb8edaf9Then8()
	}
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9Loop4() {
	__ractx._raeb8edaf9If5()
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9Range2() {
	__ractx._raeb8edaf9RangeValue3()
	for __ractx.v2, __ractx.v3 = range __ractx.t15 {
		if _raeb8edaf9RunLoop(1, func() {
			__ractx._raeb8edaf9Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9Step10() {
	__ractx.v5, __ractx.v6 = __ractx.v1.Capture()
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9Cond12() bool {
	return __ractx.v6 != nil
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9Step14() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9Then13() {
	__ractx._raeb8edaf9Step14()
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9If11() {
	if __ractx._raeb8edaf9Cond12() {
		__ractx._raeb8edaf9Then13()
	}
}
