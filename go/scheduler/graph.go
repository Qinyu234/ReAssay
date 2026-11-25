package scheduler

func graph(tasks []Task) (result1 []int, result2 [][]int) {
	__ractx := &_ra8b6b8b66Ctx{v0: tasks}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra8b6b8b66RecoverReturn(value)
	}()
	defer func() {
		_ra8b6b8b66RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra8b6b8b66Ctx struct {
	v0     []Task
	t1     []int
	t2     [][]int
	v3     []int
	v4     [][]int
	v5     int
	v6     int
	defers []func()
}

func (__ractx *_ra8b6b8b66Ctx) _ra8b6b8b66Step1() {
	__ractx.v3 = make([]int, len(__ractx.v0))
	__ractx.v4 = make([][]int, len(__ractx.v0))
}
func (__ractx *_ra8b6b8b66Ctx) _ra8b6b8b66Init3() {
	__ractx.v5 = 0
}
func (__ractx *_ra8b6b8b66Ctx) _ra8b6b8b66Cond4() bool {
	return __ractx.v5 < len(__ractx.v0)
}
func (__ractx *_ra8b6b8b66Ctx) _ra8b6b8b66Init7() {
	__ractx.v6 = 0
}
func (__ractx *_ra8b6b8b66Ctx) _ra8b6b8b66Cond8() bool {
	return __ractx.v6 < __ractx.v5
}
func (__ractx *_ra8b6b8b66Ctx) _ra8b6b8b66Cond11() bool {
	return conflicts(__ractx.v0[__ractx.v6], __ractx.v0[__ractx.v5])
}
func (__ractx *_ra8b6b8b66Ctx) _ra8b6b8b66Step13() {
	__ractx.v3[__ractx.v5]++
	__ractx.v4[__ractx.v6] = append(__ractx.v4[__ractx.v6], __ractx.v5)
}
func (__ractx *_ra8b6b8b66Ctx) _ra8b6b8b66Then12() {
	__ractx._ra8b6b8b66Step13()
}
func (__ractx *_ra8b6b8b66Ctx) _ra8b6b8b66If10() {
	if __ractx._ra8b6b8b66Cond11() {
		__ractx._ra8b6b8b66Then12()
	}
}
func (__ractx *_ra8b6b8b66Ctx) _ra8b6b8b66Loop9() {
	__ractx._ra8b6b8b66If10()
}
func (__ractx *_ra8b6b8b66Ctx) _ra8b6b8b66Post14() {
	__ractx.v6++
}
func (__ractx *_ra8b6b8b66Ctx) _ra8b6b8b66For6() {
	__ractx._ra8b6b8b66Init7()
	for __ractx._ra8b6b8b66Cond8() {
		if _ra8b6b8b66RunLoop(2, func() {
			__ractx._ra8b6b8b66Loop9()
		}) {
			return
		}
		__ractx._ra8b6b8b66Post14()
	}
}
func (__ractx *_ra8b6b8b66Ctx) _ra8b6b8b66Loop5() {
	__ractx._ra8b6b8b66For6()
}
func (__ractx *_ra8b6b8b66Ctx) _ra8b6b8b66Post15() {
	__ractx.v5++
}
func (__ractx *_ra8b6b8b66Ctx) _ra8b6b8b66For2() {
	__ractx._ra8b6b8b66Init3()
	for __ractx._ra8b6b8b66Cond4() {
		if _ra8b6b8b66RunLoop(1, func() {
			__ractx._ra8b6b8b66Loop5()
		}) {
			return
		}
		__ractx._ra8b6b8b66Post15()
	}
}
