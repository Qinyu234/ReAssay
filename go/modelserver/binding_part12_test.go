package modelserver_test

import (
	"reassay/modelserver"
	"testing"
)

func (__ractx *_ra8cb6fde9Ctx) execute() {
	__ractx._ra8cb6fde9Step1()
	__ractx._ra8cb6fde9Step2()
	__ractx._ra8cb6fde9Step3()
	__ractx._ra8cb6fde9Step4()
	__ractx._ra8cb6fde9Step5()
	__ractx._ra8cb6fde9Step6()
	__ractx._ra8cb6fde9If7()
	{
		__ractx.v12 = *new(struct {
			Configuration *modelserver.ConfigurationBinding `json:"configuration"`
			Tools         []modelserver.Tool                `json:"tools"`
			Unavailable   []string                          `json:"unavailable"`
		})
	}
	__ractx._ra8cb6fde9If11()
	__ractx._ra8cb6fde9If16()
	__ractx._ra8cb6fde9Step20()
	__ractx._ra8cb6fde9Range21()
	__ractx._ra8cb6fde9Step25()
	__ractx._ra8cb6fde9If26()
	__ractx._ra8cb6fde9If30()
}

var _ra8cb6fde9Return = &struct{}{}

type _ra8cb6fde9Loop struct {
	id        int
	breakLoop bool
}

func _ra8cb6fde9RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8cb6fde9RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8cb6fde9Return {
		panic(value)
	}
}
func _ra8cb6fde9RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8cb6fde9RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8cb6fde9RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8cb6fde9Loop)
	if !_ra8cb6fde9LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8cb6fde9LoopMatches(signal _ra8cb6fde9Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8cb6fde9All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8cb6fde9Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestCatalogWithoutToolComponentsIsEmpty(t *testing.T) {
	__ractx := &_ra98128027Ctx{v0: t}
	defer func() {
		value := recover()
		_ra98128027RecoverReturn(value)
	}()
	defer func() {
		_ra98128027RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
