package main

import "fmt"

func (__ractx *_ra245246c7Ctx) _ra245246c7Loop25() {
	__ractx._ra245246c7Step26()
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Range23() {
	__ractx._ra245246c7RangeValue24()
	for _, __ractx.v8 = range __ractx.t13 {
		if _ra245246c7RunLoop(2, func() {
			__ractx._ra245246c7Loop25()
		}) {
			return
		}
	}
}
func (__ractx *_ra245246c7Ctx) _ra245246c7CaseBody18() {
	__ractx._ra245246c7If19()
	__ractx._ra245246c7Range23()
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Case27() bool {
	return __ractx.v4.Role == "tool"
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Step29() {
	fmt.Printf("%s tool(%s): %s\n", __ractx.v5, __ractx.v4.ToolCallID, indentTail(__ractx.v4.Content))
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Cond31() bool {
	return __ractx.v9 != ""
}
func (__ractx *_ra245246c7Ctx) _ra245246c7IfInit32() {
	__ractx.v9 = fsNote(__ractx.v4)
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Step34() {
	fmt.Printf("   fs: %s\n", __ractx.v9)
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Then33() {
	__ractx._ra245246c7Step34()
}
func (__ractx *_ra245246c7Ctx) _ra245246c7If30() {
	__ractx._ra245246c7IfInit32()
	if __ractx._ra245246c7Cond31() {
		__ractx._ra245246c7Then33()
	}
}
func (__ractx *_ra245246c7Ctx) _ra245246c7CaseBody28() {
	__ractx._ra245246c7Step29()
	__ractx._ra245246c7If30()
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Step36() {
	fmt.Printf("%s %s: %s\n", __ractx.v5, __ractx.v4.Role, __ractx.v4.Content)
}
func (__ractx *_ra245246c7Ctx) _ra245246c7SwitchDefault35() {
	__ractx._ra245246c7Step36()
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Case37() {
	if __ractx._ra245246c7Case27() {
		__ractx._ra245246c7CaseBody28()
		return
	} else {
		__ractx._ra245246c7SwitchDefault35()
	}
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Case38() {
	if __ractx._ra245246c7Case17() {
		__ractx._ra245246c7CaseBody18()
		return
	} else {
		__ractx._ra245246c7Case37()
	}
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Case39() {
	if __ractx._ra245246c7Case14() {
		__ractx._ra245246c7CaseBody15()
		return
	} else {
		__ractx._ra245246c7Case38()
	}
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Switch12() {
	__ractx._ra245246c7SwitchInit13()
	__ractx._ra245246c7Case39()
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Cond41() bool {
	return __ractx.v4.Role == "assistant" && len(__ractx.v4.ToolCalls) == 0
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Step43() {
	__ractx.v10 = ""
}
