package filesystem

func (__ractx *_ra2ea45112Ctx) _ra2ea45112Step2() {
	runScript(__ractx.v0, __ractx.v1, "echo a > a.txt && echo b > b.txt")
}
func (__ractx *_ra2ea45112Ctx) _ra2ea45112Step3() {
	__ractx.v3, __ractx.v4 = __ractx.v2.Records()
}
func (__ractx *_ra2ea45112Ctx) _ra2ea45112Cond5() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra2ea45112Ctx) _ra2ea45112Step7() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra2ea45112Ctx) _ra2ea45112Then6() {
	__ractx._ra2ea45112Step7()
}
func (__ractx *_ra2ea45112Ctx) _ra2ea45112If4() {
	if __ractx._ra2ea45112Cond5() {
		__ractx._ra2ea45112Then6()
	}
}
func (__ractx *_ra2ea45112Ctx) _ra2ea45112Step8() {
	__ractx.v5 = []string{"echo a > a.txt", "echo b > b.txt"}
}
func (__ractx *_ra2ea45112Ctx) _ra2ea45112Cond10() bool {
	return len(__ractx.v3) != len(__ractx.v5)
}
func (__ractx *_ra2ea45112Ctx) _ra2ea45112Step12() {
	__ractx.v0.Fatalf("records = %d", len(__ractx.v3))
}
func (__ractx *_ra2ea45112Ctx) _ra2ea45112Then11() {
	__ractx._ra2ea45112Step12()
}
func (__ractx *_ra2ea45112Ctx) _ra2ea45112If9() {
	if __ractx._ra2ea45112Cond10() {
		__ractx._ra2ea45112Then11()
	}
}
func (__ractx *_ra2ea45112Ctx) _ra2ea45112RangeValue14() {
	__ractx.t9 = __ractx.v3
}
func (__ractx *_ra2ea45112Ctx) _ra2ea45112Cond17() bool {
	return __ractx.v7.Cmd != __ractx.v5[__ractx.v6]
}
func (__ractx *_ra2ea45112Ctx) _ra2ea45112Step19() {
	__ractx.v0.Errorf("record %d cmd = %q, want %q", __ractx.v7.Seq, __ractx.v7.Cmd, __ractx.v5[__ractx.v6])
}
func (__ractx *_ra2ea45112Ctx) _ra2ea45112Then18() {
	__ractx._ra2ea45112Step19()
}
func (__ractx *_ra2ea45112Ctx) _ra2ea45112If16() {
	if __ractx._ra2ea45112Cond17() {
		__ractx._ra2ea45112Then18()
	}
}
func (__ractx *_ra2ea45112Ctx) _ra2ea45112Loop15() {
	__ractx._ra2ea45112If16()
}
func (__ractx *_ra2ea45112Ctx) _ra2ea45112Range13() {
	__ractx._ra2ea45112RangeValue14()
	for __ractx.v6, __ractx.v7 = range __ractx.t9 {
		if _ra2ea45112RunLoop(1, func() {
			__ractx._ra2ea45112Loop15()
		}) {
			return
		}
	}
}
func (__ractx *_ra2ea45112Ctx) execute() {
	__ractx._ra2ea45112Step1()
	__ractx._ra2ea45112Step2()
	__ractx._ra2ea45112Step3()
	__ractx._ra2ea45112If4()
	__ractx._ra2ea45112Step8()
	__ractx._ra2ea45112If9()
	__ractx._ra2ea45112Range13()
}

var _ra2ea45112Return = &struct{}{}

type _ra2ea45112Loop struct {
	id        int
	breakLoop bool
}
