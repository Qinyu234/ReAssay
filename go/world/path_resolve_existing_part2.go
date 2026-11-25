package world

import "path/filepath"

func (__ractx *_ra18b035a1Ctx) _ra18b035a1If15() {
	if __ractx._ra18b035a1Cond16() {
		__ractx._ra18b035a1Then17()
	}
}
func (__ractx *_ra18b035a1Ctx) _ra18b035a1Then14() {
	__ractx._ra18b035a1If15()
	{
		__ractx.t5, __ractx.t6, __ractx.t7 = "", false, ErrNotRegular
		panic(_ra18b035a1Return)
	}
}
func (__ractx *_ra18b035a1Ctx) _ra18b035a1If12() {
	if __ractx._ra18b035a1Cond13() {
		__ractx._ra18b035a1Then14()
	}
}
func (__ractx *_ra18b035a1Ctx) _ra18b035a1Cond19() bool {
	return !__ractx.v4.IsDir()
}
func (__ractx *_ra18b035a1Ctx) _ra18b035a1Then20() {
	{
		__ractx.t5, __ractx.t6, __ractx.t7 = "", false, ErrInvalidPath
		panic(_ra18b035a1Return)
	}
}
func (__ractx *_ra18b035a1Ctx) _ra18b035a1If18() {
	if __ractx._ra18b035a1Cond19() {
		__ractx._ra18b035a1Then20()
	}
}
func (__ractx *_ra18b035a1Ctx) execute() {
	__ractx._ra18b035a1Step1()
	__ractx._ra18b035a1If2()
	__ractx._ra18b035a1Step5()
	__ractx._ra18b035a1If6()
	__ractx._ra18b035a1If9()
	__ractx._ra18b035a1If12()
	__ractx._ra18b035a1If18()
	{
		__ractx.t5, __ractx.t6, __ractx.t7 = filepath.Join(__ractx.v1, __ractx.v2), false, nil
		panic(_ra18b035a1Return)
	}
}

var _ra18b035a1Return = &struct{}{}

type _ra18b035a1Loop struct {
	id        int
	breakLoop bool
}

func _ra18b035a1RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra18b035a1RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra18b035a1Return {
		panic(value)
	}
}
func _ra18b035a1RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra18b035a1RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra18b035a1RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra18b035a1Loop)
	if !_ra18b035a1LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra18b035a1LoopMatches(signal _ra18b035a1Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra18b035a1All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
