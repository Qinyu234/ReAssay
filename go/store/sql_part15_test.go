package store

func (__ractx *_ra711bba47Ctx) _ra711bba47Step7() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Then6() {
	__ractx._ra711bba47Step7()
}
func (__ractx *_ra711bba47Ctx) _ra711bba47If4() {
	if __ractx._ra711bba47Cond5() {
		__ractx._ra711bba47Then6()
	}
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Step8() {
	__ractx.v5 = openAt(__ractx.v0, __ractx.v1)
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Step9() {
	__ractx.v6, __ractx.v4 = __ractx.v2.Load(__ractx.v3.ID())
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Cond11() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Step13() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Then12() {
	__ractx._ra711bba47Step13()
}
func (__ractx *_ra711bba47Ctx) _ra711bba47If10() {
	if __ractx._ra711bba47Cond11() {
		__ractx._ra711bba47Then12()
	}
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Step14() {
	__ractx.v7, __ractx.v4 = __ractx.v5.Load(__ractx.v3.ID())
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Cond16() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Step18() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Then17() {
	__ractx._ra711bba47Step18()
}
func (__ractx *_ra711bba47Ctx) _ra711bba47If15() {
	if __ractx._ra711bba47Cond16() {
		__ractx._ra711bba47Then17()
	}
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Step19() {
	__ractx.v9 = make(chan error, 2)
}
func (__ractx *_ra711bba47Ctx) _ra711bba47RangeValue21() {
	__ractx.t16 = []struct {
		session *Session
		content string
	}{{__ractx.v6, "alpha"}, {__ractx.v7, "beta"}}
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Step23() {
	__ractx.v8.Add(1)
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Step24() {
	go func(session *Session, content string) {
		defer __ractx.v8.Done()
		__ractx.v9 <- session.Append(Event{Role: "user", Content: content})
	}(__ractx.v10.session, __ractx.v10.content)
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Loop22() {
	__ractx._ra711bba47Step23()
	__ractx._ra711bba47Step24()
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Range20() {
	__ractx._ra711bba47RangeValue21()
	for _, __ractx.v10 = range __ractx.t16 {
		if _ra711bba47RunLoop(1, func() {
			__ractx._ra711bba47Loop22()
		}) {
			return
		}
	}
}
func (__ractx *_ra711bba47Ctx) _ra711bba47Step25() {
	__ractx.v8.Wait()
}
