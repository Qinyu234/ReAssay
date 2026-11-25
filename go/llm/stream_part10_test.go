package llm

import (
	"strings"
	"testing"
)

func (__ractx *_ra6afced61Ctx) _ra6afced61Then23() {
	__ractx._ra6afced61Step24()
}
func (__ractx *_ra6afced61Ctx) _ra6afced61If21() {
	if __ractx._ra6afced61Cond22() {
		__ractx._ra6afced61Then23()
	}
}
func (__ractx *_ra6afced61Ctx) execute() {
	__ractx._ra6afced61Step1()
	__ractx._ra6afced61Step2()
	__ractx._ra6afced61Step3()
	__ractx._ra6afced61If4()
	__ractx._ra6afced61If8()
	__ractx._ra6afced61If12()
	__ractx._ra6afced61If16()
	__ractx._ra6afced61Step20()
	__ractx._ra6afced61If21()
}

var _ra6afced61Return = &struct{}{}

type _ra6afced61Loop struct {
	id        int
	breakLoop bool
}

func _ra6afced61RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra6afced61RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra6afced61Return {
		panic(value)
	}
}
func _ra6afced61RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra6afced61RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra6afced61RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra6afced61Loop)
	if !_ra6afced61LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra6afced61LoopMatches(signal _ra6afced61Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra6afced61All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra6afced61Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestStreamErrorFrame(t *testing.T) {
	srv, _ := sse(t, []string{`data: {"error":{"message":"rate limited"}}` + "\n\n"})
	register(t, "t-err", srv.URL, OpenAIChat, authBearer)
	_, err := streamInto(t, "t-err", nil)
	if err == nil || !strings.Contains(err.Error(), "rate limited") {
		t.Fatalf("error frame was swallowed: %v", err)
	}
}
func TestStreamWithoutTextIsAnError(t *testing.T) {
	srv, _ := sse(t, []string{"data: [DONE]\n\n"})
	register(t, "t-empty", srv.URL, OpenAIChat, authBearer)
	if _, err := streamInto(t, "t-empty", nil); err == nil {
		t.Fatal("no text was produced, yet it was treated as success")
	}
}
