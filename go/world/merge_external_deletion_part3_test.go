package world

import "reflect"

func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9Range33() {
	__ractx._raeb8edaf9RangeValue34()
	for _, __ractx.v12 = range __ractx.t17 {
		if _raeb8edaf9RunLoop(3, func() {
			__ractx._raeb8edaf9Loop35()
		}) {
			return
		}
	}
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9Step37() {
	__ractx.v13 = []string{"a/b/c.txt", "a/d.txt", "top.txt"}
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9Cond39() bool {
	return !reflect.DeepEqual(__ractx.v11, __ractx.v13)
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9Step41() {
	__ractx.v0.Fatalf("removal order = %v, want %v", __ractx.v11, __ractx.v13)
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9Then40() {
	__ractx._raeb8edaf9Step41()
}
func (__ractx *_raeb8edaf9Ctx) _raeb8edaf9If38() {
	if __ractx._raeb8edaf9Cond39() {
		__ractx._raeb8edaf9Then40()
	}
}
func (__ractx *_raeb8edaf9Ctx) execute() {
	__ractx._raeb8edaf9Step1()
	__ractx._raeb8edaf9Range2()
	__ractx._raeb8edaf9Step10()
	__ractx._raeb8edaf9If11()
	__ractx._raeb8edaf9Range15()
	__ractx._raeb8edaf9Step23()
	__ractx._raeb8edaf9If24()
	__ractx._raeb8edaf9Step28()
	__ractx._raeb8edaf9If29()
	{
		__ractx.v11 = *new([]string)
	}
	__ractx._raeb8edaf9Range33()
	__ractx._raeb8edaf9Step37()
	__ractx._raeb8edaf9If38()
}

var _raeb8edaf9Return = &struct{}{}

type _raeb8edaf9Loop struct {
	id        int
	breakLoop bool
}

func _raeb8edaf9RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raeb8edaf9RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raeb8edaf9Return {
		panic(value)
	}
}
func _raeb8edaf9RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raeb8edaf9RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raeb8edaf9RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raeb8edaf9Loop)
	if !_raeb8edaf9LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raeb8edaf9LoopMatches(signal _raeb8edaf9Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raeb8edaf9All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
