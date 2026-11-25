package reversibility

import "strings"

func (__ractx *_ra5736bcc6Ctx) _ra5736bcc6If8() {
	if __ractx._ra5736bcc6Cond9() {
		__ractx._ra5736bcc6Then10()
	}
}
func (__ractx *_ra5736bcc6Ctx) _ra5736bcc6Cond13() bool {
	return !__ractx.v3.NeedsCheckpoint
}
func (__ractx *_ra5736bcc6Ctx) _ra5736bcc6Step15() {
	__ractx.v0.Fatal("unknown kinds must require a checkpoint")
}
func (__ractx *_ra5736bcc6Ctx) _ra5736bcc6Then14() {
	__ractx._ra5736bcc6Step15()
}
func (__ractx *_ra5736bcc6Ctx) _ra5736bcc6If12() {
	if __ractx._ra5736bcc6Cond13() {
		__ractx._ra5736bcc6Then14()
	}
}
func (__ractx *_ra5736bcc6Ctx) _ra5736bcc6Cond17() bool {
	return !strings.Contains(__ractx.v3.Reason, "unknown")
}
func (__ractx *_ra5736bcc6Ctx) _ra5736bcc6Step19() {
	__ractx.v0.Fatalf("unknown kind reason = %q, does not mention unknown", __ractx.v3.Reason)
}
func (__ractx *_ra5736bcc6Ctx) _ra5736bcc6Then18() {
	__ractx._ra5736bcc6Step19()
}
func (__ractx *_ra5736bcc6Ctx) _ra5736bcc6If16() {
	if __ractx._ra5736bcc6Cond17() {
		__ractx._ra5736bcc6Then18()
	}
}
func (__ractx *_ra5736bcc6Ctx) _ra5736bcc6Cond21() bool {
	return len(__ractx.v3.Residuals) != 1 || !strings.Contains(__ractx.v3.Residuals[0], "fs.future")
}
func (__ractx *_ra5736bcc6Ctx) _ra5736bcc6Step23() {
	__ractx.v0.Fatalf("unknown kind residuals = %v, do not mention the kind", __ractx.v3.Residuals)
}
func (__ractx *_ra5736bcc6Ctx) _ra5736bcc6Then22() {
	__ractx._ra5736bcc6Step23()
}
func (__ractx *_ra5736bcc6Ctx) _ra5736bcc6If20() {
	if __ractx._ra5736bcc6Cond21() {
		__ractx._ra5736bcc6Then22()
	}
}
func (__ractx *_ra5736bcc6Ctx) execute() {
	__ractx._ra5736bcc6Step1()
	__ractx._ra5736bcc6If2()
	__ractx._ra5736bcc6Step7()
	__ractx._ra5736bcc6If8()
	__ractx._ra5736bcc6If12()
	__ractx._ra5736bcc6If16()
	__ractx._ra5736bcc6If20()
}

var _ra5736bcc6Return = &struct{}{}

type _ra5736bcc6Loop struct {
	id        int
	breakLoop bool
}

func _ra5736bcc6RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5736bcc6RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5736bcc6Return {
		panic(value)
	}
}
func _ra5736bcc6RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5736bcc6RecoverLoop(id, recover())
	}()
	fn()
	return
}
