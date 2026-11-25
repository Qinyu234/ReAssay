package bash

import "testing"

func (__ractx *_ra1da63116Ctx) _ra1da63116If14() {
	__ractx._ra1da63116IfInit16()
	if __ractx._ra1da63116Cond15() {
		__ractx._ra1da63116Then17()
	}
}
func (__ractx *_ra1da63116Ctx) execute() {
	__ractx._ra1da63116If1()
	__ractx._ra1da63116Step5()
	__ractx._ra1da63116If6()
	__ractx._ra1da63116If10()
	__ractx._ra1da63116If14()
}

var _ra1da63116Return = &struct{}{}

type _ra1da63116Loop struct {
	id        int
	breakLoop bool
}

func _ra1da63116RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra1da63116RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra1da63116Return {
		panic(value)
	}
}
func _ra1da63116RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra1da63116RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra1da63116RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra1da63116Loop)
	if !_ra1da63116LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra1da63116LoopMatches(signal _ra1da63116Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra1da63116All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra1da63116Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestEffectPrograms(t *testing.T) {
	want := []string{"git", "docker", "docker-compose", "kubectl", "helm", "kind", "k3s", "curl"}
	pinMap(t, "effectPrograms", effectPrograms, want)
}
func pinMap(t *testing.T, name string, table map[string]bool, want []string) {
	__ractx := &_ra5a862123Ctx{v0: t, v1: name, v2: table, v3: want}
	defer func() {
		value := recover()
		_ra5a862123RecoverReturn(value)
	}()
	defer func() {
		_ra5a862123RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
