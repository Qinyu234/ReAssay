package store

import "fmt"

func (s *Session) Append(events ...Event) error {
	if s.store == nil {
		return fmt.Errorf("the session has no store")
	}
	return s.store.Append(s, events...)
}
func (s *Session) History() []Event {
	return s.Events
}
func (s *Session) Messages() []Event {
	out := make([]Event, 0, len(s.Events))
	for _, ev := range s.Events {
		if ev.Type == "message" {
			out = append(out, ev)
		}
	}
	return out
}
func (s *Session) Reads() (result1 []ReadRef) {
	__ractx := &_rac0b3c3c3Ctx{v0: s}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_rac0b3c3c3RecoverReturn(value)
	}()
	defer func() {
		_rac0b3c3c3RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rac0b3c3c3Ctx struct {
	v0     *Session
	t1     []ReadRef
	v2     []ReadRef
	v3     Event
	defers []func()
	t5     []Event
}

func (__ractx *_rac0b3c3c3Ctx) _rac0b3c3c3Step1() {
	__ractx.v2 = make([]ReadRef, 0, len(__ractx.v0.Events))
}
func (__ractx *_rac0b3c3c3Ctx) _rac0b3c3c3RangeValue3() {
	__ractx.t5 = __ractx.v0.Events
}
func (__ractx *_rac0b3c3c3Ctx) _rac0b3c3c3Cond6() bool {
	return __ractx.v3.Type == "read" && __ractx.v3.Read != nil
}
func (__ractx *_rac0b3c3c3Ctx) _rac0b3c3c3Step8() {
	__ractx.v2 = append(__ractx.v2, *__ractx.v3.Read)
}
func (__ractx *_rac0b3c3c3Ctx) _rac0b3c3c3Then7() {
	__ractx._rac0b3c3c3Step8()
}
func (__ractx *_rac0b3c3c3Ctx) _rac0b3c3c3If5() {
	if __ractx._rac0b3c3c3Cond6() {
		__ractx._rac0b3c3c3Then7()
	}
}
func (__ractx *_rac0b3c3c3Ctx) _rac0b3c3c3Loop4() {
	__ractx._rac0b3c3c3If5()
}
func (__ractx *_rac0b3c3c3Ctx) _rac0b3c3c3Range2() {
	__ractx._rac0b3c3c3RangeValue3()
	for _, __ractx.v3 = range __ractx.t5 {
		if _rac0b3c3c3RunLoop(1, func() {
			__ractx._rac0b3c3c3Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_rac0b3c3c3Ctx) execute() {
	__ractx._rac0b3c3c3Step1()
	__ractx._rac0b3c3c3Range2()
	{
		__ractx.t1 = __ractx.v2
		panic(_rac0b3c3c3Return)
	}
}

var _rac0b3c3c3Return = &struct{}{}

type _rac0b3c3c3Loop struct {
	id        int
	breakLoop bool
}

func _rac0b3c3c3RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
