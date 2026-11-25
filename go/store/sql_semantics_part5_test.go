package store

import (
	"strings"
	"testing"
)

func TestTextSurvivesExactly(t *testing.T) {
	__ractx := &_raa5f54f93Ctx{v0: t}
	defer func() {
		value := recover()
		_raa5f54f93RecoverReturn(value)
	}()
	defer func() {
		_raa5f54f93RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raa5f54f93Ctx struct {
	v0     *testing.T
	v1     *Store
	v2     string
	v3     *Session
	v4     error
	v5     error
	v6     *Session
	v7     []Event
	defers []func()
}

func (__ractx *_raa5f54f93Ctx) _raa5f54f93Step1() {
	__ractx.v1 = openTest(__ractx.v0)
}
func (__ractx *_raa5f54f93Ctx) _raa5f54f93Step2() {
	__ractx.v2 = "café\nemoji 🙂\nbackslash \\ quotes \" ' tab\t NUL:\x00 end\n" + strings.Repeat("é", 40000)
}
func (__ractx *_raa5f54f93Ctx) _raa5f54f93Step3() {
	__ractx.v3, __ractx.v4 = __ractx.v1.Resume("/w", "deepseek", "bytes")
}
func (__ractx *_raa5f54f93Ctx) _raa5f54f93Cond5() bool {
	return __ractx.v4 != nil
}
func (__ractx *_raa5f54f93Ctx) _raa5f54f93Step7() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_raa5f54f93Ctx) _raa5f54f93Then6() {
	__ractx._raa5f54f93Step7()
}
func (__ractx *_raa5f54f93Ctx) _raa5f54f93If4() {
	if __ractx._raa5f54f93Cond5() {
		__ractx._raa5f54f93Then6()
	}
}
func (__ractx *_raa5f54f93Ctx) _raa5f54f93Cond9() bool {
	return __ractx.v5 != nil
}
func (__ractx *_raa5f54f93Ctx) _raa5f54f93IfInit10() {
	__ractx.v5 = __ractx.v3.Append(Event{Type: "message", Role: "user", Content: __ractx.v2})
}
func (__ractx *_raa5f54f93Ctx) _raa5f54f93Step12() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_raa5f54f93Ctx) _raa5f54f93Then11() {
	__ractx._raa5f54f93Step12()
}
func (__ractx *_raa5f54f93Ctx) _raa5f54f93If8() {
	__ractx._raa5f54f93IfInit10()
	if __ractx._raa5f54f93Cond9() {
		__ractx._raa5f54f93Then11()
	}
}
func (__ractx *_raa5f54f93Ctx) _raa5f54f93Step13() {
	__ractx.v6, __ractx.v4 = __ractx.v1.Load(__ractx.v3.ID())
}
func (__ractx *_raa5f54f93Ctx) _raa5f54f93Cond15() bool {
	return __ractx.v4 != nil
}
func (__ractx *_raa5f54f93Ctx) _raa5f54f93Step17() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_raa5f54f93Ctx) _raa5f54f93Then16() {
	__ractx._raa5f54f93Step17()
}
func (__ractx *_raa5f54f93Ctx) _raa5f54f93If14() {
	if __ractx._raa5f54f93Cond15() {
		__ractx._raa5f54f93Then16()
	}
}
func (__ractx *_raa5f54f93Ctx) _raa5f54f93Step18() {
	__ractx.v7 = __ractx.v6.Messages()
}
