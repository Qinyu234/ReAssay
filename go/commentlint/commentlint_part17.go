package commentlint

func _ra386e0d85RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra386e0d85Loop)
	if !_ra386e0d85LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra386e0d85LoopMatches(signal _ra386e0d85Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra386e0d85All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra386e0d85Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func scanPython(path string, data []byte) (result1 []Finding) {
	__ractx := &_ra6e5d2142Ctx{v0: path, v1: data}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra6e5d2142RecoverReturn(value)
	}()
	defer func() {
		_ra6e5d2142RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra6e5d2142Ctx struct {
	v0     string
	v1     []byte
	t2     []Finding
	v3     []Finding
	v4     int
	v5     string
	v6     int
	defers []func()
	t8     byte
}

func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142Step1() {
	__ractx.v3 = make([]Finding, 0)
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142Init3() {
	__ractx.v4 = 0
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142Cond4() bool {
	return __ractx.v4 < len(__ractx.v1)
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142Cond7() bool {
	return __ractx.v4+3 <= len(__ractx.v1) &&
		(string(__ractx.v1[__ractx.v4:__ractx.v4+3]) == `"""` || string(__ractx.v1[__ractx.v4:__ractx.v4+3]) == `'''`)
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142Step9() {
	__ractx.v5 = string(__ractx.v1[__ractx.v4 : __ractx.v4+3])
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142Step10() {
	__ractx.v4 += 3
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142Cond12() bool {
	return __ractx.v4+3 <= len(__ractx.v1)
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142Cond15() bool {
	return __ractx.v1[__ractx.v4] == '\\'
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142Step17() {
	__ractx.v4 += 2
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142Then16() {
	__ractx._ra6e5d2142Step17()
	panic(_ra6e5d2142Loop{id: 2, breakLoop: false})
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142If14() {
	if __ractx._ra6e5d2142Cond15() {
		__ractx._ra6e5d2142Then16()
	}
}
