package modelserver

import "strings"

func validateAppend(event AppendEventRequest) (result1 error) {
	__ractx := &_ra80cae6c7Ctx{v0: event}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra80cae6c7RecoverReturn(value)
	}()
	defer func() {
		_ra80cae6c7RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra80cae6c7Ctx struct {
	v0     AppendEventRequest
	t1     error
	defers []func()
}

func (__ractx *_ra80cae6c7Ctx) _ra80cae6c7Cond2() bool {
	return strings.Contains(__ractx.v0.ID, ":")
}
func (__ractx *_ra80cae6c7Ctx) _ra80cae6c7Then3() {
	{
		__ractx.t1 = fail(errInvalid, "event id uses a reserved server namespace")
		panic(_ra80cae6c7Return)
	}
}
func (__ractx *_ra80cae6c7Ctx) _ra80cae6c7If1() {
	if __ractx._ra80cae6c7Cond2() {
		__ractx._ra80cae6c7Then3()
	}
}
func (__ractx *_ra80cae6c7Ctx) _ra80cae6c7Cond5() bool {
	return __ractx.v0.Type == "message"
}
func (__ractx *_ra80cae6c7Ctx) _ra80cae6c7Then6() {
	{
		__ractx.t1 = validateMessage(__ractx.v0)
		panic(_ra80cae6c7Return)
	}
}
func (__ractx *_ra80cae6c7Ctx) _ra80cae6c7If4() {
	if __ractx._ra80cae6c7Cond5() {
		__ractx._ra80cae6c7Then6()
	}
}
func (__ractx *_ra80cae6c7Ctx) _ra80cae6c7Cond8() bool {
	return __ractx.v0.Type == "tool" || __ractx.v0.Type == "skill_return"
}
func (__ractx *_ra80cae6c7Ctx) _ra80cae6c7Then9() {
	{
		__ractx.t1 = validateReturn(__ractx.v0)
		panic(_ra80cae6c7Return)
	}
}
func (__ractx *_ra80cae6c7Ctx) _ra80cae6c7If7() {
	if __ractx._ra80cae6c7Cond8() {
		__ractx._ra80cae6c7Then9()
	}
}
func (__ractx *_ra80cae6c7Ctx) execute() {
	__ractx._ra80cae6c7If1()
	__ractx._ra80cae6c7If4()
	__ractx._ra80cae6c7If7()
	{
		__ractx.t1 = fail(errInvalid, "append accepts only message, tool, or skill_return events")
		panic(_ra80cae6c7Return)
	}
}

var _ra80cae6c7Return = &struct{}{}

type _ra80cae6c7Loop struct {
	id        int
	breakLoop bool
}

func _ra80cae6c7RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra80cae6c7RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra80cae6c7Return {
		panic(value)
	}
}
