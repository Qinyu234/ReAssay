package llm

import "fmt"

func (__ractx *_ra4d7743afCtx) _ra4d7743afCase15() bool {
	return __ractx.t13 == OpenAIChat
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afStep17() {
	__ractx.v8 = __ractx.v11.openAIChat(__ractx.v9.Body)
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afCaseBody16() {
	__ractx._ra4d7743afStep17()
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afCase18() bool {
	return __ractx.t13 == Anthropic
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afStep20() {
	__ractx.v8 = __ractx.v11.anthropic(__ractx.v9.Body)
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afCaseBody19() {
	__ractx._ra4d7743afStep20()
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afCase21() bool {
	return __ractx.t13 == Gemini
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afStep23() {
	__ractx.v8 = __ractx.v11.gemini(__ractx.v9.Body)
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afCaseBody22() {
	__ractx._ra4d7743afStep23()
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afCase24() bool {
	return __ractx.t13 == OpenAIResponses
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afStep26() {
	__ractx.v8 = __ractx.v11.openAIResponses(__ractx.v9.Body)
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afCaseBody25() {
	__ractx._ra4d7743afStep26()
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afStep28() {
	__ractx.v8 = fmt.Errorf("unknown wire %q", __ractx.v6.Wire)
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afSwitchDefault27() {
	__ractx._ra4d7743afStep28()
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afCase29() {
	if __ractx._ra4d7743afCase24() {
		__ractx._ra4d7743afCaseBody25()
		return
	} else {
		__ractx._ra4d7743afSwitchDefault27()
	}
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afCase30() {
	if __ractx._ra4d7743afCase21() {
		__ractx._ra4d7743afCaseBody22()
		return
	} else {
		__ractx._ra4d7743afCase29()
	}
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afCase31() {
	if __ractx._ra4d7743afCase18() {
		__ractx._ra4d7743afCaseBody19()
		return
	} else {
		__ractx._ra4d7743afCase30()
	}
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afCase32() {
	if __ractx._ra4d7743afCase15() {
		__ractx._ra4d7743afCaseBody16()
		return
	} else {
		__ractx._ra4d7743afCase31()
	}
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afSwitch14() {
	__ractx.t13 = __ractx.v6.Wire
	__ractx._ra4d7743afCase32()
}
func (__ractx *_ra4d7743afCtx) _ra4d7743afCond34() bool {
	return __ractx.v8 != nil
}
