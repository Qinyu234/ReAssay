package world

func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7If37() {
	if __ractx._ra4e8c64c7Cond38() {
		__ractx._ra4e8c64c7Then39()
	}
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Else36() {
	__ractx._ra4e8c64c7If37()
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Step41() {
	__ractx.v10, __ractx.v3 = __ractx.v1.Read("a.txt")
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Cond43() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Step45() {
	__ractx.v0.Fatalf("cannot read a.txt after rollback: %v", __ractx.v3)
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Then44() {
	__ractx._ra4e8c64c7Step45()
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7If42() {
	if __ractx._ra4e8c64c7Cond43() {
		__ractx._ra4e8c64c7Then44()
	}
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Cond47() bool {
	return __ractx.v10 != __ractx.v8
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Step49() {
	__ractx.v0.Fatalf("a.txt after rollback = %q, want %q", __ractx.v10, __ractx.v8)
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Then48() {
	__ractx._ra4e8c64c7Step49()
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7If46() {
	if __ractx._ra4e8c64c7Cond47() {
		__ractx._ra4e8c64c7Then48()
	}
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Cond51() bool {
	return __ractx.v12 != nil || __ractx.v11 != 2
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7IfInit52() {
	__ractx.v11, __ractx.v12 = __ractx.v2.Head()
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Step54() {
	__ractx.v0.Fatalf("the failed undo appended to the chain: head = %d, %v", __ractx.v11, __ractx.v12)
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Then53() {
	__ractx._ra4e8c64c7Step54()
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7If50() {
	__ractx._ra4e8c64c7IfInit52()
	if __ractx._ra4e8c64c7Cond51() {
		__ractx._ra4e8c64c7Then53()
	}
}
func (__ractx *_ra4e8c64c7Ctx) execute() {
	__ractx._ra4e8c64c7Step1()
	__ractx._ra4e8c64c7If2()
	__ractx._ra4e8c64c7Step6()
	__ractx._ra4e8c64c7If7()
	__ractx._ra4e8c64c7If11()
	__ractx._ra4e8c64c7Step16()
	__ractx._ra4e8c64c7If17()
	__ractx._ra4e8c64c7If21()
	__ractx._ra4e8c64c7Step26()
	__ractx._ra4e8c64c7If27()
	__ractx._ra4e8c64c7If31()
	__ractx._ra4e8c64c7Step41()
	__ractx._ra4e8c64c7If42()
	__ractx._ra4e8c64c7If46()
	__ractx._ra4e8c64c7If50()
}

var _ra4e8c64c7Return = &struct{}{}

type _ra4e8c64c7Loop struct {
	id        int
	breakLoop bool
}

func _ra4e8c64c7RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
