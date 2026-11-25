package localtoken

import (
	"encoding/hex"
	"fmt"
	"os"
)

func (__ractx *_ra9f6e75c0Ctx) _ra9f6e75c0Then17() {
	{
		__ractx.t1, __ractx.t2 = "", fmt.Errorf("failed to generate token: %w", __ractx.v8)
		panic(_ra9f6e75c0Return)
	}
}
func (__ractx *_ra9f6e75c0Ctx) _ra9f6e75c0If14() {
	__ractx._ra9f6e75c0IfInit16()
	if __ractx._ra9f6e75c0Cond15() {
		__ractx._ra9f6e75c0Then17()
	}
}
func (__ractx *_ra9f6e75c0Ctx) _ra9f6e75c0Step18() {
	__ractx.v9 = hex.EncodeToString(__ractx.v7[:])
}
func (__ractx *_ra9f6e75c0Ctx) _ra9f6e75c0Cond20() bool {
	return __ractx.v10 != nil
}
func (__ractx *_ra9f6e75c0Ctx) _ra9f6e75c0IfInit21() {
	__ractx.v10 = os.WriteFile(__ractx.v3, []byte(__ractx.v9+"\n"), 0o600)
}
func (__ractx *_ra9f6e75c0Ctx) _ra9f6e75c0Then22() {
	{
		__ractx.t1, __ractx.t2 = "", fmt.Errorf("failed to write token %s: %w", __ractx.v3, __ractx.v10)
		panic(_ra9f6e75c0Return)
	}
}
func (__ractx *_ra9f6e75c0Ctx) _ra9f6e75c0If19() {
	__ractx._ra9f6e75c0IfInit21()
	if __ractx._ra9f6e75c0Cond20() {
		__ractx._ra9f6e75c0Then22()
	}
}
func (__ractx *_ra9f6e75c0Ctx) execute() {
	__ractx._ra9f6e75c0Step1()
	__ractx._ra9f6e75c0If2()
	{
		__ractx.v7 = *new([32]byte)
	}
	__ractx._ra9f6e75c0If14()
	__ractx._ra9f6e75c0Step18()
	__ractx._ra9f6e75c0If19()
	{
		__ractx.t1, __ractx.t2 = __ractx.v9, nil
		panic(_ra9f6e75c0Return)
	}
}

var _ra9f6e75c0Return = &struct{}{}

type _ra9f6e75c0Loop struct {
	id        int
	breakLoop bool
}

func _ra9f6e75c0RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra9f6e75c0RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra9f6e75c0Return {
		panic(value)
	}
}
func _ra9f6e75c0RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra9f6e75c0RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra9f6e75c0RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra9f6e75c0Loop)
	if !_ra9f6e75c0LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra9f6e75c0LoopMatches(signal _ra9f6e75c0Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra9f6e75c0All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
