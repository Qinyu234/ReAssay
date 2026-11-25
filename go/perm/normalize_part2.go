package perm

import "sort"

func (__ractx *_ra1491b6b0Ctx) _ra1491b6b0Range2() {
	__ractx._ra1491b6b0RangeValue3()
	for _, __ractx.v7 = range __ractx.t9 {
		if _ra1491b6b0RunLoop(1, func() {
			__ractx._ra1491b6b0Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra1491b6b0Ctx) _ra1491b6b0Cond16() bool {
	return __ractx.v1 && !__ractx.v5[KindDelegate]
}
func (__ractx *_ra1491b6b0Ctx) _ra1491b6b0Step18() {
	__ractx.v5[KindDelegate] = true
	__ractx.v6 = append(__ractx.v6, KindDelegate)
}
func (__ractx *_ra1491b6b0Ctx) _ra1491b6b0Then17() {
	__ractx._ra1491b6b0Step18()
}
func (__ractx *_ra1491b6b0Ctx) _ra1491b6b0If15() {
	if __ractx._ra1491b6b0Cond16() {
		__ractx._ra1491b6b0Then17()
	}
}
func (__ractx *_ra1491b6b0Ctx) _ra1491b6b0Step19() {
	sort.Slice(__ractx.v6, func(i, j int) bool {
		return __ractx.v6[i] < __ractx.v6[j]
	})
}
func (__ractx *_ra1491b6b0Ctx) execute() {
	__ractx._ra1491b6b0Step1()
	__ractx._ra1491b6b0Range2()
	__ractx._ra1491b6b0If15()
	__ractx._ra1491b6b0Step19()
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = __ractx.v6, __ractx.v1, nil
		panic(_ra1491b6b0Return)
	}
}

var _ra1491b6b0Return = &struct{}{}

type _ra1491b6b0Loop struct {
	id        int
	breakLoop bool
}

func _ra1491b6b0RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra1491b6b0RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra1491b6b0Return {
		panic(value)
	}
}
func _ra1491b6b0RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra1491b6b0RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra1491b6b0RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra1491b6b0Loop)
	if !_ra1491b6b0LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra1491b6b0LoopMatches(signal _ra1491b6b0Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra1491b6b0All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra1491b6b0Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
