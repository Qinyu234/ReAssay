package filesystem

import "fmt"

func (__ractx *_ra630508a4Ctx) _ra630508a4Then17() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = __ractx.v5, __ractx.v7, nil
		panic(_ra630508a4Return)
	}
}
func (__ractx *_ra630508a4Ctx) _ra630508a4If15() {
	if __ractx._ra630508a4Cond16() {
		__ractx._ra630508a4Then17()
	}
}
func (__ractx *_ra630508a4Ctx) _ra630508a4Cond19() bool {
	return len(__ractx.v5.Atoms) > maxAtoms
}
func (__ractx *_ra630508a4Ctx) _ra630508a4Then20() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = nil, nil,
			fmt.Errorf("script splits into %d parts, exceeding the limit of %d; spli"+"t it into multiple calls",
				len(__ractx.v5.Atoms), maxAtoms)
		panic(_ra630508a4Return)
	}
}
func (__ractx *_ra630508a4Ctx) _ra630508a4If18() {
	if __ractx._ra630508a4Cond19() {
		__ractx._ra630508a4Then20()
	}
}
func (__ractx *_ra630508a4Ctx) execute() {
	__ractx._ra630508a4If1()
	__ractx._ra630508a4If4()
	__ractx._ra630508a4Step7()
	__ractx._ra630508a4If8()
	__ractx._ra630508a4Step11()
	__ractx._ra630508a4If12()
	__ractx._ra630508a4If15()
	__ractx._ra630508a4If18()
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = __ractx.v5, __ractx.v7, nil
		panic(_ra630508a4Return)
	}
}

var _ra630508a4Return = &struct{}{}

type _ra630508a4Loop struct {
	id        int
	breakLoop bool
}

func _ra630508a4RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra630508a4RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra630508a4Return {
		panic(value)
	}
}
func _ra630508a4RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra630508a4RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra630508a4RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra630508a4Loop)
	if !_ra630508a4LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra630508a4LoopMatches(signal _ra630508a4Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra630508a4All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra630508a4Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
