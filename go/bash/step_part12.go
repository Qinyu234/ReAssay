package bash

import "strings"

func _ra4a008db5Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func parseEcho(args []string) (result1 *step, result2 error) {
	__ractx := &_ra68488ef5Ctx{v0: args}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra68488ef5RecoverReturn(value)
	}()
	defer func() {
		_ra68488ef5RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra68488ef5Ctx struct {
	v0     []string
	t1     *step
	t2     error
	v3     bool
	v4     string
	defers []func()
}

func (__ractx *_ra68488ef5Ctx) _ra68488ef5Step1() {
	__ractx.v3 = true
}
func (__ractx *_ra68488ef5Ctx) _ra68488ef5Cond3() bool {
	return len(__ractx.v0) > 0 && __ractx.v0[0] == "-n"
}
func (__ractx *_ra68488ef5Ctx) _ra68488ef5Step5() {
	__ractx.v0 = __ractx.v0[1:]
}
func (__ractx *_ra68488ef5Ctx) _ra68488ef5Step6() {
	__ractx.v3 = false
}
func (__ractx *_ra68488ef5Ctx) _ra68488ef5Then4() {
	__ractx._ra68488ef5Step5()
	__ractx._ra68488ef5Step6()
}
func (__ractx *_ra68488ef5Ctx) _ra68488ef5If2() {
	if __ractx._ra68488ef5Cond3() {
		__ractx._ra68488ef5Then4()
	}
}
func (__ractx *_ra68488ef5Ctx) _ra68488ef5Step7() {
	__ractx.v4 = unescapeEcho(strings.Join(__ractx.v0, " "))
}
func (__ractx *_ra68488ef5Ctx) _ra68488ef5Cond9() bool {
	return __ractx.v3
}
func (__ractx *_ra68488ef5Ctx) _ra68488ef5Step11() {
	__ractx.v4 += "\n"
}
func (__ractx *_ra68488ef5Ctx) _ra68488ef5Then10() {
	__ractx._ra68488ef5Step11()
}
func (__ractx *_ra68488ef5Ctx) _ra68488ef5If8() {
	if __ractx._ra68488ef5Cond9() {
		__ractx._ra68488ef5Then10()
	}
}
func (__ractx *_ra68488ef5Ctx) execute() {
	__ractx._ra68488ef5Step1()
	__ractx._ra68488ef5If2()
	__ractx._ra68488ef5Step7()
	__ractx._ra68488ef5If8()
	{
		__ractx.t1, __ractx.t2 = &step{kind: stepEcho, text: []byte(__ractx.v4)}, nil
		panic(_ra68488ef5Return)
	}
}

var _ra68488ef5Return = &struct{}{}

type _ra68488ef5Loop struct {
	id        int
	breakLoop bool
}

func _ra68488ef5RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
