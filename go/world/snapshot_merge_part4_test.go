package world

import "reflect"

func (__ractx *_rad40ee158Ctx) _rad40ee158Step61() {
	__ractx.v14 = snapshotState(__ractx.v0, __ractx.v1)
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Step62() {
	__ractx.v15 = []string{"edit.txt=old", "gone.txt=gone", "keep.txt=keep"}
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Cond64() bool {
	return !reflect.DeepEqual(__ractx.v14, __ractx.v15)
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Step66() {
	__ractx.v0.Fatalf("state = %v, want %v", __ractx.v14, __ractx.v15)
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Then65() {
	__ractx._rad40ee158Step66()
}
func (__ractx *_rad40ee158Ctx) _rad40ee158If63() {
	if __ractx._rad40ee158Cond64() {
		__ractx._rad40ee158Then65()
	}
}
func (__ractx *_rad40ee158Ctx) execute() {
	__ractx._rad40ee158Step1()
	__ractx._rad40ee158If2()
	__ractx._rad40ee158If7()
	__ractx._rad40ee158If12()
	__ractx._rad40ee158Step17()
	__ractx._rad40ee158If18()
	__ractx._rad40ee158If22()
	__ractx._rad40ee158If27()
	__ractx._rad40ee158If32()
	__ractx._rad40ee158Step37()
	__ractx._rad40ee158If38()
	__ractx._rad40ee158Step42()
	__ractx._rad40ee158If43()
	__ractx._rad40ee158If47()
	__ractx._rad40ee158For51()
	__ractx._rad40ee158Step61()
	__ractx._rad40ee158Step62()
	__ractx._rad40ee158If63()
}

var _rad40ee158Return = &struct{}{}

type _rad40ee158Loop struct {
	id        int
	breakLoop bool
}

func _rad40ee158RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rad40ee158RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rad40ee158Return {
		panic(value)
	}
}
func _rad40ee158RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rad40ee158RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rad40ee158RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rad40ee158Loop)
	if !_rad40ee158LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rad40ee158LoopMatches(signal _rad40ee158Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rad40ee158All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
