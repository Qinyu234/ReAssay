package world

import "os"

func (__ractx *_ra55317267Ctx) execute() {
	__ractx._ra55317267Step1()
	__ractx._ra55317267If2()
	__ractx._ra55317267Step5()
	__ractx._ra55317267Range6()
	{
		__ractx.t1, __ractx.t2 = __ractx.v5, nil
		panic(_ra55317267Return)
	}
}

var _ra55317267Return = &struct{}{}

type _ra55317267Loop struct {
	id        int
	breakLoop bool
}

func _ra55317267RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra55317267RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra55317267Return {
		panic(value)
	}
}
func _ra55317267RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra55317267RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra55317267RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra55317267Loop)
	if !_ra55317267LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra55317267LoopMatches(signal _ra55317267Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra55317267All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra55317267Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func copyFile(from, to string) error {
	bytes, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	return os.WriteFile(to, bytes, 0o644)
}
