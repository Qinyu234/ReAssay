package store

import "errors"

func (__ractx *_ra3705eda2Ctx) _ra3705eda2If16() {
	if __ractx._ra3705eda2Cond17() {
		__ractx._ra3705eda2Then18()
	}
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Cond21() bool {
	return len(__ractx.v2.Events) != 1
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Step23() {
	__ractx.v0.Fatalf("in-memory record count is %d, want 1", len(__ractx.v2.Events))
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Then22() {
	__ractx._ra3705eda2Step23()
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2If20() {
	if __ractx._ra3705eda2Cond21() {
		__ractx._ra3705eda2Then22()
	}
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Step24() {
	__ractx.v5 = __ractx.v2.Events[0]
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Cond26() bool {
	return _raAny(func() bool {
		return __ractx.v5.Type != "kill"
	}, func() bool {
		return __ractx.v5.Dir != "out"
	}, func() bool {
		return __ractx.v5.Content != "user cancelled"
	}, func() bool {
		return __ractx.v5.Seq != 0
	}, func() bool {
		return __ractx.v5.Time == 0
	})
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Step28() {
	__ractx.v0.Fatalf("kill event is wrong: %+v", __ractx.v5)
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Then27() {
	__ractx._ra3705eda2Step28()
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2If25() {
	if __ractx._ra3705eda2Cond26() {
		__ractx._ra3705eda2Then27()
	}
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Step29() {
	__ractx.v6, __ractx.v3 = __ractx.v1.Load(__ractx.v2.ID())
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Cond31() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Step33() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Then32() {
	__ractx._ra3705eda2Step33()
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2If30() {
	if __ractx._ra3705eda2Cond31() {
		__ractx._ra3705eda2Then32()
	}
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Cond35() bool {
	return _raAny(func() bool {
		return !__ractx.v6.Killed()
	}, func() bool {
		return len(__ractx.v6.Events) != 1
	}, func() bool {
		return __ractx.v6.Events[0].Content != "user cancelled"
	})
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Step37() {
	__ractx.v0.Fatalf("events read back from the database are wrong: %+v", __ractx.v6.Events)
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Then36() {
	__ractx._ra3705eda2Step37()
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2If34() {
	if __ractx._ra3705eda2Cond35() {
		__ractx._ra3705eda2Then36()
	}
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Cond39() bool {
	return !errors.Is(__ractx.v7, ErrKilled)
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2IfInit40() {
	__ractx.v7 = __ractx.v2.Kill("cancel again")
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Step42() {
	__ractx.v0.Fatalf("second Kill returned error = %v, want ErrKilled", __ractx.v7)
}
func (__ractx *_ra3705eda2Ctx) _ra3705eda2Then41() {
	__ractx._ra3705eda2Step42()
}
