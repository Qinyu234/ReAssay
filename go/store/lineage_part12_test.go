package store

func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6If69() {
	if __ractx._ra1e0d99a6Cond70() {
		__ractx._ra1e0d99a6Then71()
	}
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Cond74() bool {
	return len(__ractx.v15) != 0
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Step76() {
	__ractx.v0.Fatalf("a missing parent session returned %d sessions", len(__ractx.v15))
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Then75() {
	__ractx._ra1e0d99a6Step76()
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6If73() {
	if __ractx._ra1e0d99a6Cond74() {
		__ractx._ra1e0d99a6Then75()
	}
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Step77() {
	__ractx.v16, __ractx.v3 = __ractx.v1.Children("")
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Cond79() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Step81() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Then80() {
	__ractx._ra1e0d99a6Step81()
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6If78() {
	if __ractx._ra1e0d99a6Cond79() {
		__ractx._ra1e0d99a6Then80()
	}
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Cond83() bool {
	return len(__ractx.v16) != 0
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Step85() {
	__ractx.v0.Fatalf("an empty parent session returned %d sessions, want 0", len(__ractx.v16))
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Then84() {
	__ractx._ra1e0d99a6Step85()
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6If82() {
	if __ractx._ra1e0d99a6Cond83() {
		__ractx._ra1e0d99a6Then84()
	}
}
func (__ractx *_ra1e0d99a6Ctx) execute() {
	__ractx._ra1e0d99a6Step1()
	{
		deferFn := __ractx.v1.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra1e0d99a6Step2()
	__ractx._ra1e0d99a6If3()
	__ractx._ra1e0d99a6Step7()
	__ractx._ra1e0d99a6If8()
	__ractx._ra1e0d99a6Step12()
	__ractx._ra1e0d99a6If13()
	__ractx._ra1e0d99a6Step17()
	__ractx._ra1e0d99a6If18()
	__ractx._ra1e0d99a6Step22()
	__ractx._ra1e0d99a6If23()
	__ractx._ra1e0d99a6If27()
	__ractx._ra1e0d99a6If32()
	__ractx._ra1e0d99a6Step37()
	__ractx._ra1e0d99a6If38()
	__ractx._ra1e0d99a6If42()
	__ractx._ra1e0d99a6Step46()
	__ractx._ra1e0d99a6Range47()
	__ractx._ra1e0d99a6If55()
	__ractx._ra1e0d99a6Step59()
	__ractx._ra1e0d99a6If60()
	__ractx._ra1e0d99a6If64()
	__ractx._ra1e0d99a6Step68()
	__ractx._ra1e0d99a6If69()
	__ractx._ra1e0d99a6If73()
	__ractx._ra1e0d99a6Step77()
	__ractx._ra1e0d99a6If78()
	__ractx._ra1e0d99a6If82()
}

var _ra1e0d99a6Return = &struct{}{}
