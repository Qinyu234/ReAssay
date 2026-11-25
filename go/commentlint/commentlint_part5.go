package commentlint

func (__ractx *_rad19f4a51Ctx) _rad19f4a51Case71() {
	if __ractx._rad19f4a51Case43() {
		__ractx._rad19f4a51CaseBody44()
		return
	} else {
		__ractx._rad19f4a51Case70()
	}
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Case72() {
	if __ractx._rad19f4a51Case37() {
		__ractx._rad19f4a51CaseBody38()
		return
	} else {
		__ractx._rad19f4a51Case71()
	}
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Switch36() {
	__ractx.t16 = __ractx.v12
	__ractx._rad19f4a51Case72()
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Step73() {
	__ractx.v7 = append(__ractx.v7, __ractx.v13...)
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Then35() {
	{
		__ractx.v13 = *new([]Finding)
	}
	__ractx._rad19f4a51Switch36()
	__ractx._rad19f4a51Step73()
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51If33() {
	if __ractx._rad19f4a51Cond34() {
		__ractx._rad19f4a51Then35()
	}
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Cond75() bool {
	return __ractx.v11 != "README_zh.md" && isTextData(__ractx.v9)
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Step77() {
	__ractx.v7 = append(__ractx.v7, scanHan(__ractx.v11, __ractx.v9)...)
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Then76() {
	__ractx._rad19f4a51Step77()
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51If74() {
	if __ractx._rad19f4a51Cond75() {
		__ractx._rad19f4a51Then76()
	}
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Loop21() {
	__ractx._rad19f4a51Step22()
	__ractx._rad19f4a51If23()
	__ractx._rad19f4a51Step26()
	__ractx._rad19f4a51If27()
	__ractx._rad19f4a51Step31()
	__ractx._rad19f4a51Step32()
	__ractx._rad19f4a51If33()
	__ractx._rad19f4a51If74()
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Range19() {
	__ractx._rad19f4a51RangeValue20()
	for _, __ractx.v8 = range __ractx.t15 {
		if _rad19f4a51RunLoop(1, func() {
			__ractx._rad19f4a51Loop21()
		}) {
			return
		}
	}
}
func (__ractx *_rad19f4a51Ctx) execute() {
	__ractx._rad19f4a51Step1()
	__ractx._rad19f4a51If2()
	__ractx._rad19f4a51Step5()
	__ractx._rad19f4a51If6()
	__ractx._rad19f4a51If9()
	__ractx._rad19f4a51Step12()
	__ractx._rad19f4a51Step13()
	__ractx._rad19f4a51If14()
	__ractx._rad19f4a51Step17()
	__ractx._rad19f4a51Step18()
	__ractx._rad19f4a51Range19()
	{
		__ractx.t1, __ractx.t2 = __ractx.v7, nil
		panic(_rad19f4a51Return)
	}
}

var _rad19f4a51Return = &struct{}{}

type _rad19f4a51Loop struct {
	id        int
	breakLoop bool
}
