package commentlint

func (__ractx *_ra250ca643Ctx) _ra250ca643Loop5() {
	__ractx._ra250ca643Step6()
}
func (__ractx *_ra250ca643Ctx) _ra250ca643Range3() {
	__ractx._ra250ca643RangeValue4()
	for _, __ractx.v3 = range __ractx.t7 {
		if _ra250ca643RunLoop(1, func() {
			__ractx._ra250ca643Loop5()
		}) {
			return
		}
	}
}
func (__ractx *_ra250ca643Ctx) _ra250ca643Step7() {
	writeFile(__ractx.v0, __ractx.v1, "notes.md", "<!-- markdown note -->\n")
	writeFile(__ractx.v0, __ractx.v1, "tool.ps1", "Write-Host 'ok'\n")
	writeFile(__ractx.v0, __ractx.v1, "data.json", "{\"url\":\"http://x//y\"}\n")
	writeFile(__ractx.v0, __ractx.v1, "ok.go", "package main\n")
}
func (__ractx *_ra250ca643Ctx) _ra250ca643Step8() {
	__ractx.v4, __ractx.v5 = Scan(__ractx.v1)
}
func (__ractx *_ra250ca643Ctx) _ra250ca643Cond10() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra250ca643Ctx) _ra250ca643Step12() {
	__ractx.v0.Fatalf("scan: %v", __ractx.v5)
}
func (__ractx *_ra250ca643Ctx) _ra250ca643Then11() {
	__ractx._ra250ca643Step12()
}
func (__ractx *_ra250ca643Ctx) _ra250ca643If9() {
	if __ractx._ra250ca643Cond10() {
		__ractx._ra250ca643Then11()
	}
}
func (__ractx *_ra250ca643Ctx) _ra250ca643Cond14() bool {
	return len(__ractx.v4) != 0
}
func (__ractx *_ra250ca643Ctx) _ra250ca643Step16() {
	__ractx.v0.Fatalf("unexpected findings: %#v", __ractx.v4)
}
func (__ractx *_ra250ca643Ctx) _ra250ca643Then15() {
	__ractx._ra250ca643Step16()
}
func (__ractx *_ra250ca643Ctx) _ra250ca643If13() {
	if __ractx._ra250ca643Cond14() {
		__ractx._ra250ca643Then15()
	}
}
func (__ractx *_ra250ca643Ctx) execute() {
	__ractx._ra250ca643Step1()
	__ractx._ra250ca643Step2()
	__ractx._ra250ca643Range3()
	__ractx._ra250ca643Step7()
	__ractx._ra250ca643Step8()
	__ractx._ra250ca643If9()
	__ractx._ra250ca643If13()
}

var _ra250ca643Return = &struct{}{}

type _ra250ca643Loop struct {
	id        int
	breakLoop bool
}

func _ra250ca643RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra250ca643RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra250ca643Return {
		panic(value)
	}
}
func _ra250ca643RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra250ca643RecoverLoop(id, recover())
	}()
	fn()
	return
}
