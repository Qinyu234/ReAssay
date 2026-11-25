package world

func (__ractx *_ra706d6826Ctx) _ra706d6826IfInit19() {
	__ractx.v7, _ = __ractx.v1.IsDir("d")
}
func (__ractx *_ra706d6826Ctx) _ra706d6826Step21() {
	__ractx.v0.Fatal("rmdir left the directory")
}
func (__ractx *_ra706d6826Ctx) _ra706d6826Then20() {
	__ractx._ra706d6826Step21()
}
func (__ractx *_ra706d6826Ctx) _ra706d6826If17() {
	__ractx._ra706d6826IfInit19()
	if __ractx._ra706d6826Cond18() {
		__ractx._ra706d6826Then20()
	}
}
func (__ractx *_ra706d6826Ctx) _ra706d6826Cond23() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra706d6826Ctx) _ra706d6826IfInit24() {
	__ractx.v8 = __ractx.v4.Apply(__ractx.v1)
}
func (__ractx *_ra706d6826Ctx) _ra706d6826Step26() {
	__ractx.v0.Fatal(__ractx.v8)
}
func (__ractx *_ra706d6826Ctx) _ra706d6826Then25() {
	__ractx._ra706d6826Step26()
}
func (__ractx *_ra706d6826Ctx) _ra706d6826If22() {
	__ractx._ra706d6826IfInit24()
	if __ractx._ra706d6826Cond23() {
		__ractx._ra706d6826Then25()
	}
}
func (__ractx *_ra706d6826Ctx) _ra706d6826Cond28() bool {
	return !__ractx.v9
}
func (__ractx *_ra706d6826Ctx) _ra706d6826IfInit29() {
	__ractx.v9, _ = __ractx.v1.IsDir("d")
}
func (__ractx *_ra706d6826Ctx) _ra706d6826Step31() {
	__ractx.v0.Fatal("inverse did not restore the directory")
}
func (__ractx *_ra706d6826Ctx) _ra706d6826Then30() {
	__ractx._ra706d6826Step31()
}
func (__ractx *_ra706d6826Ctx) _ra706d6826If27() {
	__ractx._ra706d6826IfInit29()
	if __ractx._ra706d6826Cond28() {
		__ractx._ra706d6826Then30()
	}
}
func (__ractx *_ra706d6826Ctx) execute() {
	__ractx._ra706d6826Step1()
	__ractx._ra706d6826If2()
	__ractx._ra706d6826Step7()
	__ractx._ra706d6826If8()
	__ractx._ra706d6826If12()
	__ractx._ra706d6826If17()
	__ractx._ra706d6826If22()
	__ractx._ra706d6826If27()
}

var _ra706d6826Return = &struct{}{}

type _ra706d6826Loop struct {
	id        int
	breakLoop bool
}

func _ra706d6826RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra706d6826RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra706d6826Return {
		panic(value)
	}
}
func _ra706d6826RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra706d6826RecoverLoop(id, recover())
	}()
	fn()
	return
}
