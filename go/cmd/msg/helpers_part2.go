package main

import "os"

func (__ractx *_raad177f23Ctx) _raad177f23Case12() {
	if __ractx._raad177f23Case8() {
		__ractx._raad177f23CaseBody9()
		return
	} else {
		__ractx._raad177f23SwitchDefault11()
	}
}
func (__ractx *_raad177f23Ctx) _raad177f23Case13() {
	if __ractx._raad177f23Case5() {
		__ractx._raad177f23CaseBody6()
		return
	} else {
		__ractx._raad177f23Case12()
	}
}
func (__ractx *_raad177f23Ctx) _raad177f23Case14() {
	if __ractx._raad177f23Case2() {
		__ractx._raad177f23CaseBody3()
		return
	} else {
		__ractx._raad177f23Case13()
	}
}
func (__ractx *_raad177f23Ctx) _raad177f23Switch1() {
	__ractx._raad177f23Case14()
}
func (__ractx *_raad177f23Ctx) execute() {
	__ractx._raad177f23Switch1()
}

var _raad177f23Return = &struct{}{}

type _raad177f23Loop struct {
	id        int
	breakLoop bool
}

func _raad177f23RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raad177f23RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raad177f23Return {
		panic(value)
	}
}
func _raad177f23RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raad177f23RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raad177f23RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raad177f23Loop)
	if !_raad177f23LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raad177f23LoopMatches(signal _raad177f23Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raad177f23All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raad177f23Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func isFile(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}
