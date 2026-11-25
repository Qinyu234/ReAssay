package telemetry

import (
	"net/http"
	"strings"
)

var _ra83719a04Return = &struct{}{}

type _ra83719a04Loop struct {
	id        int
	breakLoop bool
}

func _ra83719a04RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra83719a04RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra83719a04Return {
		panic(value)
	}
}
func _ra83719a04RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra83719a04RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra83719a04RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra83719a04Loop)
	if !_ra83719a04LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra83719a04LoopMatches(signal _ra83719a04Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra83719a04All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra83719a04Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func resolveOTLPEndpoint(getenv func(string) string, headers http.Header) (result1 string) {
	__ractx := &_rab410ba5eCtx{v0: getenv, v1: headers}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_rab410ba5eRecoverReturn(value)
	}()
	defer func() {
		_rab410ba5eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rab410ba5eCtx struct {
	v0     func(string) string
	v1     http.Header
	t2     string
	v3     string
	v4     string
	v5     string
	v6     string
	v7     string
	defers []func()
}

func (__ractx *_rab410ba5eCtx) _rab410ba5eStep1() {
	__ractx.v3 = strings.TrimSpace(__ractx.v0("LANGFUSE_PUBLIC_KEY"))
}
func (__ractx *_rab410ba5eCtx) _rab410ba5eStep2() {
	__ractx.v4 = strings.TrimSpace(__ractx.v0("LANGFUSE_SECRET_KEY"))
}
func (__ractx *_rab410ba5eCtx) _rab410ba5eCond4() bool {
	return __ractx.v3 != "" && __ractx.v4 != ""
}
func (__ractx *_rab410ba5eCtx) _rab410ba5eStep6() {
	__ractx.v5 = strings.TrimSpace(__ractx.v0("LANGFUSE_HOST"))
}
