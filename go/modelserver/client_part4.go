package modelserver

import (
	"encoding/json"
	"strings"
)

func _racd27a7bdRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _racd27a7bdRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _racd27a7bdRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_racd27a7bdLoop)
	if !_racd27a7bdLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _racd27a7bdLoopMatches(signal _racd27a7bdLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _racd27a7bdAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _racd27a7bdAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func errorSnippet(body []byte) (result1 string) {
	__ractx := &_rafa6f6be6Ctx{v0: body}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_rafa6f6be6RecoverReturn(value)
	}()
	defer func() {
		_rafa6f6be6RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rafa6f6be6Ctx struct {
	v0 []byte
	t1 string
	v2 string
	v3 struct {
		Error string "json:\"error\""
	}
	v4     error
	v5     []rune
	defers []func()
}

func (__ractx *_rafa6f6be6Ctx) _rafa6f6be6Step1() {
	__ractx.v2 = ""
}
func (__ractx *_rafa6f6be6Ctx) _rafa6f6be6Cond3() bool {
	return __ractx.v4 == nil
}
func (__ractx *_rafa6f6be6Ctx) _rafa6f6be6IfInit4() {
	__ractx.v4 = json.Unmarshal(__ractx.v0, &__ractx.v3)
}
func (__ractx *_rafa6f6be6Ctx) _rafa6f6be6Step6() {
	__ractx.v2 = __ractx.v3.Error
}
func (__ractx *_rafa6f6be6Ctx) _rafa6f6be6Then5() {
	__ractx._rafa6f6be6Step6()
}
func (__ractx *_rafa6f6be6Ctx) _rafa6f6be6If2() {
	__ractx._rafa6f6be6IfInit4()
	if __ractx._rafa6f6be6Cond3() {
		__ractx._rafa6f6be6Then5()
	}
}
func (__ractx *_rafa6f6be6Ctx) _rafa6f6be6Cond8() bool {
	return strings.TrimSpace(__ractx.v2) == ""
}
func (__ractx *_rafa6f6be6Ctx) _rafa6f6be6Step10() {
	__ractx.v2 = strings.TrimSpace(string(__ractx.v0))
}
func (__ractx *_rafa6f6be6Ctx) _rafa6f6be6Then9() {
	__ractx._rafa6f6be6Step10()
}
