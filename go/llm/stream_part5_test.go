package llm

func (__ractx *_ra5e6d3592Ctx) _ra5e6d3592Cond17() bool {
	return _raAny(func() bool {
		return __ractx.v3.Usage.Input != 12
	}, func() bool {
		return __ractx.v3.Usage.CacheRead != 900
	}, func() bool {
		return __ractx.v3.Usage.Output != 3
	})
}
func (__ractx *_ra5e6d3592Ctx) _ra5e6d3592Step19() {
	__ractx.v0.Fatalf("usage is not aligned: %+v", __ractx.v3.Usage)
}
func (__ractx *_ra5e6d3592Ctx) _ra5e6d3592Then18() {
	__ractx._ra5e6d3592Step19()
}
func (__ractx *_ra5e6d3592Ctx) _ra5e6d3592If16() {
	if __ractx._ra5e6d3592Cond17() {
		__ractx._ra5e6d3592Then18()
	}
}
func (__ractx *_ra5e6d3592Ctx) _ra5e6d3592Step20() {
	__ractx.v5 = decodeBody(__ractx.v0, __ractx.v2.body)
}
func (__ractx *_ra5e6d3592Ctx) _ra5e6d3592Cond22() bool {
	return __ractx.v5["stream"] != true
}
func (__ractx *_ra5e6d3592Ctx) _ra5e6d3592Step24() {
	__ractx.v0.Fatal("streaming was not requested")
}
func (__ractx *_ra5e6d3592Ctx) _ra5e6d3592Then23() {
	__ractx._ra5e6d3592Step24()
}
func (__ractx *_ra5e6d3592Ctx) _ra5e6d3592If21() {
	if __ractx._ra5e6d3592Cond22() {
		__ractx._ra5e6d3592Then23()
	}
}
func (__ractx *_ra5e6d3592Ctx) _ra5e6d3592Cond26() bool {
	return __ractx.v2.header.Get("anthropic-version") == ""
}
func (__ractx *_ra5e6d3592Ctx) _ra5e6d3592Step28() {
	__ractx.v0.Fatal("missing anthropic-version")
}
func (__ractx *_ra5e6d3592Ctx) _ra5e6d3592Then27() {
	__ractx._ra5e6d3592Step28()
}
func (__ractx *_ra5e6d3592Ctx) _ra5e6d3592If25() {
	if __ractx._ra5e6d3592Cond26() {
		__ractx._ra5e6d3592Then27()
	}
}
func (__ractx *_ra5e6d3592Ctx) execute() {
	__ractx._ra5e6d3592Step1()
	__ractx._ra5e6d3592Step2()
	__ractx._ra5e6d3592Step3()
	__ractx._ra5e6d3592If4()
	__ractx._ra5e6d3592If8()
	__ractx._ra5e6d3592If12()
	__ractx._ra5e6d3592If16()
	__ractx._ra5e6d3592Step20()
	__ractx._ra5e6d3592If21()
	__ractx._ra5e6d3592If25()
}

var _ra5e6d3592Return = &struct{}{}

type _ra5e6d3592Loop struct {
	id        int
	breakLoop bool
}

func _ra5e6d3592RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5e6d3592RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5e6d3592Return {
		panic(value)
	}
}
func _ra5e6d3592RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5e6d3592RecoverLoop(id, recover())
	}()
	fn()
	return
}
