package modelserver

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func (__ractx *_rab6cd4505Ctx) _rab6cd4505Step18() {
	__ractx.v5.Flush()
}
func (__ractx *_rab6cd4505Ctx) _rab6cd4505Then17() {
	__ractx._rab6cd4505Step18()
}
func (__ractx *_rab6cd4505Ctx) _rab6cd4505If15() {
	if __ractx._rab6cd4505Cond16() {
		__ractx._rab6cd4505Then17()
	}
}
func (__ractx *_rab6cd4505Ctx) execute() {
	__ractx._rab6cd4505If1()
	__ractx._rab6cd4505Step5()
	__ractx._rab6cd4505If6()
	__ractx._rab6cd4505Range10()
	__ractx._rab6cd4505Step14()
	__ractx._rab6cd4505If15()
}

var _rab6cd4505Return = &struct{}{}

type _rab6cd4505Loop struct {
	id        int
	breakLoop bool
}

func _rab6cd4505RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab6cd4505RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab6cd4505Return {
		panic(value)
	}
}
func _rab6cd4505RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab6cd4505RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab6cd4505RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab6cd4505Loop)
	if !_rab6cd4505LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab6cd4505LoopMatches(signal _rab6cd4505Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab6cd4505All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab6cd4505Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func writeStreamHeader(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
}
func writeEvent(w http.ResponseWriter, payload any) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return
	}
	fmt.Fprintf(w, "data: %s\n\n", raw)
}
