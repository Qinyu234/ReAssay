package telemetry

import (
	"net/http"
	"strings"
)

type _rab410ba5eLoop struct {
	id        int
	breakLoop bool
}

func _rab410ba5eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab410ba5eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab410ba5eReturn {
		panic(value)
	}
}
func _rab410ba5eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab410ba5eRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab410ba5eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab410ba5eLoop)
	if !_rab410ba5eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab410ba5eLoopMatches(signal _rab410ba5eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab410ba5eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab410ba5eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func langfuseEndpoint(host string) string {
	trimmed := strings.TrimRight(strings.TrimSpace(host), "/")
	if strings.HasSuffix(trimmed, langfuseTracesPath) {
		return trimmed
	}
	return trimmed + langfuseTracesPath
}
func otlpEndpoint(raw string) string {
	trimmed := strings.TrimRight(strings.TrimSpace(raw), "/")
	if strings.HasSuffix(trimmed, otlpTracesPath) {
		return trimmed
	}
	return trimmed + otlpTracesPath
}
func applyHeaderSpec(headers http.Header, raw string) {
	__ractx := &_raf164bdf7Ctx{v0: headers, v1: raw}
	defer func() {
		value := recover()
		_raf164bdf7RecoverReturn(value)
	}()
	defer func() {
		_raf164bdf7RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raf164bdf7Ctx struct {
	v0     http.Header
	v1     string
	v2     string
	v3     string
	v4     string
	v5     bool
	defers []func()
	t7     []string
}

func (__ractx *_raf164bdf7Ctx) _raf164bdf7Cond2() bool {
	return __ractx.v0 == nil || strings.TrimSpace(__ractx.v1) == ""
}
func (__ractx *_raf164bdf7Ctx) _raf164bdf7Then3() {
	{
		panic(_raf164bdf7Return)
	}
}
