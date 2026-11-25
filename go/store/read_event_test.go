package store

import "testing"

func TestReadEventsRoundTrip(t *testing.T) {
	__ractx := &_rab816ebf0Ctx{v0: t}
	defer func() {
		value := recover()
		_rab816ebf0RecoverReturn(value)
	}()
	defer func() {
		_rab816ebf0RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rab816ebf0Ctx struct {
	v0     *testing.T
	v1     *Store
	v2     *Session
	v3     error
	v4     ReadRef
	v5     ReadRef
	v6     error
	v7     *Session
	v8     int
	v9     Event
	v10    []ReadRef
	v11    int
	defers []func()
	t13    []Event
}

func (__ractx *_rab816ebf0Ctx) _rab816ebf0Step1() {
	__ractx.v1 = openTest(__ractx.v0)
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Step2() {
	__ractx.v2, __ractx.v3 = __ractx.v1.Resume(`/work/a`, "deepseek", "flash")
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Cond4() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Step6() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Then5() {
	__ractx._rab816ebf0Step6()
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0If3() {
	if __ractx._rab816ebf0Cond4() {
		__ractx._rab816ebf0Then5()
	}
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Step7() {
	__ractx.v4 = ReadRef{Path: "a.txt", Digest: "aaa", Bytes: 8,
		Lines: 2, Offset: 1, Limit: 2000, Via: "bash:cat", Call: "c1"}
	__ractx.v5 = ReadRef{Path: "a.txt", Digest: "aaa", Via: "read", Call: "c1"}
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Cond9() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0IfInit10() {
	__ractx.v6 = __ractx.v2.Append(Event{Type: "message", Dir: "in",
		Role: "assistant", ToolCalls: []ToolCall{{ID: "c1",
			Name: "bash"}}}, Event{Type: "read", Dir: "out", Read: &__ractx.v4},
		Event{Type: "message", Dir: "out", Role: "tool", ToolCallID: "c1",
			Content: "ok"}, Event{Type: "read", Dir: "out", Read: &__ractx.v5},
		Event{Type: "message", Dir: "in", Role: "assistant", Content: "done"})
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Step12() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Then11() {
	__ractx._rab816ebf0Step12()
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0If8() {
	__ractx._rab816ebf0IfInit10()
	if __ractx._rab816ebf0Cond9() {
		__ractx._rab816ebf0Then11()
	}
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Step13() {
	__ractx.v7, __ractx.v3 = __ractx.v1.Load(__ractx.v2.ID())
}
func (__ractx *_rab816ebf0Ctx) _rab816ebf0Cond15() bool {
	return __ractx.v3 != nil
}
