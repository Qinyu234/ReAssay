package world

import "os"

func (__ractx *_ra37898e72Ctx) _ra37898e72Range22() {
	__ractx._ra37898e72RangeValue23()
	for _, __ractx.v10 = range __ractx.t16 {
		if _ra37898e72RunLoop(1, func() {
			__ractx._ra37898e72Loop24()
		}) {
			return
		}
	}
}
func (__ractx *_ra37898e72Ctx) _ra37898e72Step33() {
	__ractx.v14, __ractx.v5 = os.Lstat(__ractx.v1)
}
func (__ractx *_ra37898e72Ctx) _ra37898e72Cond35() bool {
	return __ractx.v5 == nil && __ractx.v14.ModTime().Equal(__ractx.v6)
}
func (__ractx *_ra37898e72Ctx) _ra37898e72Step37() {
	__ractx.v0.nameMu.Lock()
	__ractx.v0.names[__ractx.v1] = __ractx.v9
}
func (__ractx *_ra37898e72Ctx) _ra37898e72Step38() {
	__ractx.v0.nameMu.Unlock()
}
func (__ractx *_ra37898e72Ctx) _ra37898e72Then36() {
	__ractx._ra37898e72Step37()
	__ractx._ra37898e72Step38()
}
func (__ractx *_ra37898e72Ctx) _ra37898e72If34() {
	if __ractx._ra37898e72Cond35() {
		__ractx._ra37898e72Then36()
	}
}
func (__ractx *_ra37898e72Ctx) execute() {
	__ractx._ra37898e72Step1()
	__ractx._ra37898e72If2()
	__ractx._ra37898e72If5()
	__ractx._ra37898e72If8()
	__ractx._ra37898e72Step11()
	__ractx._ra37898e72Step12()
	__ractx._ra37898e72Step13()
	__ractx._ra37898e72If14()
	__ractx._ra37898e72Step17()
	__ractx._ra37898e72If18()
	__ractx._ra37898e72Step21()
	__ractx._ra37898e72Range22()
	__ractx._ra37898e72Step33()
	__ractx._ra37898e72If34()
	{
		__ractx.t2, __ractx.t3 = __ractx.v9, nil
		panic(_ra37898e72Return)
	}
}

var _ra37898e72Return = &struct{}{}

type _ra37898e72Loop struct {
	id        int
	breakLoop bool
}

func _ra37898e72RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra37898e72RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra37898e72Return {
		panic(value)
	}
}
func _ra37898e72RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra37898e72RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra37898e72RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra37898e72Loop)
	if !_ra37898e72LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra37898e72LoopMatches(signal _ra37898e72Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
