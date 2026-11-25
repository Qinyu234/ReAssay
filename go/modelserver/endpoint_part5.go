package modelserver

import (
	"os"
	"reassay/llm"
)

func (__ractx *_ra1aa4d4e0Ctx) _ra1aa4d4e0Step9() {
	__ractx.v8 = os.Getenv(__ractx.v7)
}
func (__ractx *_ra1aa4d4e0Ctx) _ra1aa4d4e0Cond11() bool {
	return __ractx.v8 == ""
}
func (__ractx *_ra1aa4d4e0Ctx) _ra1aa4d4e0Then12() {
	{
		__ractx.t3, __ractx.t4 = "", fail(errInvalid, "%s is not set for provider endpoint %s", __ractx.v7, __ractx.v2)
		panic(_ra1aa4d4e0Return)
	}
}
func (__ractx *_ra1aa4d4e0Ctx) _ra1aa4d4e0If10() {
	if __ractx._ra1aa4d4e0Cond11() {
		__ractx._ra1aa4d4e0Then12()
	}
}
func (__ractx *_ra1aa4d4e0Ctx) execute() {
	__ractx._ra1aa4d4e0If1()
	__ractx._ra1aa4d4e0If5()
	__ractx._ra1aa4d4e0Step8()
	__ractx._ra1aa4d4e0Step9()
	__ractx._ra1aa4d4e0If10()
	{
		__ractx.t3, __ractx.t4 = __ractx.v8, nil
		panic(_ra1aa4d4e0Return)
	}
}

var _ra1aa4d4e0Return = &struct{}{}

type _ra1aa4d4e0Loop struct {
	id        int
	breakLoop bool
}

func _ra1aa4d4e0RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra1aa4d4e0RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra1aa4d4e0Return {
		panic(value)
	}
}
func _ra1aa4d4e0RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra1aa4d4e0RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra1aa4d4e0RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra1aa4d4e0Loop)
	if !_ra1aa4d4e0LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra1aa4d4e0LoopMatches(signal _ra1aa4d4e0Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra1aa4d4e0All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra1aa4d4e0Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func credentialEnv(provider string) string {
	vendor, ok := llm.Vendors[provider]
	if ok {
		return vendor.Env
	}
	return "LLM_API_KEY"
}
