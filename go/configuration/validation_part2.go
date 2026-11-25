package configuration

import (
	"unicode"
	"unicode/utf8"
)

func _rab88d1428RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab88d1428RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab88d1428Return {
		panic(value)
	}
}
func _rab88d1428RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab88d1428RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab88d1428RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab88d1428Loop)
	if !_rab88d1428LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab88d1428LoopMatches(signal _rab88d1428Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab88d1428All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab88d1428Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func validateOptionalText(field, value string) (result1 error) {
	__ractx := &_ra30a67e37Ctx{v0: field, v1: value}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra30a67e37RecoverReturn(value)
	}()
	defer func() {
		_ra30a67e37RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra30a67e37Ctx struct {
	v0     string
	v1     string
	t2     error
	v3     rune
	defers []func()
	t5     string
}

func (__ractx *_ra30a67e37Ctx) _ra30a67e37Cond2() bool {
	return utf8.RuneCountInString(__ractx.v1) > 200
}
func (__ractx *_ra30a67e37Ctx) _ra30a67e37Then3() {
	{
		__ractx.t2 = &ValidationError{Field: __ractx.v0, Reason: "must be at most 200 characters"}
		panic(_ra30a67e37Return)
	}
}
func (__ractx *_ra30a67e37Ctx) _ra30a67e37If1() {
	if __ractx._ra30a67e37Cond2() {
		__ractx._ra30a67e37Then3()
	}
}
func (__ractx *_ra30a67e37Ctx) _ra30a67e37RangeValue5() {
	__ractx.t5 = __ractx.v1
}
func (__ractx *_ra30a67e37Ctx) _ra30a67e37Cond8() bool {
	return unicode.IsControl(__ractx.v3)
}
func (__ractx *_ra30a67e37Ctx) _ra30a67e37Then9() {
	{
		__ractx.t2 = &ValidationError{Field: __ractx.v0, Reason: "must not contain control characters"}
		panic(_ra30a67e37Return)
	}
}
