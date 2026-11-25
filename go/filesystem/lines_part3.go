package filesystem

import "strings"

func _ra26c74bb6All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra26c74bb6Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func splitLines(content string) (result1 []string) {
	__ractx := &_ra5abb15d9Ctx{v0: content}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra5abb15d9RecoverReturn(value)
	}()
	defer func() {
		_ra5abb15d9RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra5abb15d9Ctx struct {
	v0     string
	t1     []string
	v2     []string
	v3     int
	defers []func()
	t5     []string
}

func (__ractx *_ra5abb15d9Ctx) _ra5abb15d9Cond2() bool {
	return __ractx.v0 == ""
}
func (__ractx *_ra5abb15d9Ctx) _ra5abb15d9Then3() {
	{
		__ractx.t1 = nil
		panic(_ra5abb15d9Return)
	}
}
func (__ractx *_ra5abb15d9Ctx) _ra5abb15d9If1() {
	if __ractx._ra5abb15d9Cond2() {
		__ractx._ra5abb15d9Then3()
	}
}
func (__ractx *_ra5abb15d9Ctx) _ra5abb15d9Step4() {
	__ractx.v2 = strings.Split(__ractx.v0, "\n")
}
func (__ractx *_ra5abb15d9Ctx) _ra5abb15d9Cond6() bool {
	return len(__ractx.v2) > 0 && __ractx.v2[len(__ractx.v2)-1] == ""
}
func (__ractx *_ra5abb15d9Ctx) _ra5abb15d9Step8() {
	__ractx.v2 = __ractx.v2[:len(__ractx.v2)-1]
}
func (__ractx *_ra5abb15d9Ctx) _ra5abb15d9Then7() {
	__ractx._ra5abb15d9Step8()
}
func (__ractx *_ra5abb15d9Ctx) _ra5abb15d9If5() {
	if __ractx._ra5abb15d9Cond6() {
		__ractx._ra5abb15d9Then7()
	}
}
func (__ractx *_ra5abb15d9Ctx) _ra5abb15d9RangeValue10() {
	__ractx.t5 = __ractx.v2
}
func (__ractx *_ra5abb15d9Ctx) _ra5abb15d9Step12() {
	__ractx.v2[__ractx.v3] = strings.TrimSuffix(__ractx.v2[__ractx.v3], "\r")
}
func (__ractx *_ra5abb15d9Ctx) _ra5abb15d9Loop11() {
	__ractx._ra5abb15d9Step12()
}
func (__ractx *_ra5abb15d9Ctx) _ra5abb15d9Range9() {
	__ractx._ra5abb15d9RangeValue10()
	for __ractx.v3 = range __ractx.t5 {
		if _ra5abb15d9RunLoop(1, func() {
			__ractx._ra5abb15d9Loop11()
		}) {
			return
		}
	}
}
