package agent

import "reassay/llm"

func (__ractx *_ra812e9cb1Ctx) _ra812e9cb1Then17() {
	__ractx._ra812e9cb1Step18()
}
func (__ractx *_ra812e9cb1Ctx) _ra812e9cb1If15() {
	if __ractx._ra812e9cb1Cond16() {
		__ractx._ra812e9cb1Then17()
	}
}
func (__ractx *_ra812e9cb1Ctx) _ra812e9cb1Cond20() bool {
	return len(__ractx.v10.ToolCalls) == 0
}
func (__ractx *_ra812e9cb1Ctx) _ra812e9cb1Step22() {
	__ractx.v10.Usage = __ractx.v7
	__ractx.v10.TTFT = __ractx.v8
	__ractx.v2.Messages = append(__ractx.v2.Messages, llm.Message{Role: "assistant", Text: __ractx.v10.Text})
	__ractx.v0.Transcript = __ractx.v2.Messages
}
func (__ractx *_ra812e9cb1Ctx) _ra812e9cb1Then21() {
	__ractx._ra812e9cb1Step22()
	{
		__ractx.t5, __ractx.t6 = __ractx.v10, nil
		panic(_ra812e9cb1Return)
	}
}
func (__ractx *_ra812e9cb1Ctx) _ra812e9cb1If19() {
	if __ractx._ra812e9cb1Cond20() {
		__ractx._ra812e9cb1Then21()
	}
}
func (__ractx *_ra812e9cb1Ctx) _ra812e9cb1Step23() {
	__ractx.v2.Messages = append(__ractx.v2.Messages,
		llm.Message{Role: "assistant", Text: __ractx.v10.Text, ToolCalls: __ractx.v10.ToolCalls})
}
func (__ractx *_ra812e9cb1Ctx) _ra812e9cb1RangeValue25() {
	__ractx.t15 = __ractx.v10.ToolCalls
}
func (__ractx *_ra812e9cb1Ctx) _ra812e9cb1Step27() {
	__ractx.v13 = __ractx.v0.runOne(__ractx.v1, __ractx.v12)
}
func (__ractx *_ra812e9cb1Ctx) _ra812e9cb1Step28() {
	__ractx.v2.Messages = append(__ractx.v2.Messages,
		llm.Message{Role: "tool", ToolCallID: __ractx.v12.ID, Text: formatForModel(__ractx.v13)})
}
func (__ractx *_ra812e9cb1Ctx) _ra812e9cb1Loop26() {
	__ractx._ra812e9cb1Step27()
	__ractx._ra812e9cb1Step28()
}
func (__ractx *_ra812e9cb1Ctx) _ra812e9cb1Range24() {
	__ractx._ra812e9cb1RangeValue25()
	for _, __ractx.v12 = range __ractx.t15 {
		if _ra812e9cb1RunLoop(2, func() {
			__ractx._ra812e9cb1Loop26()
		}) {
			return
		}
	}
}
func (__ractx *_ra812e9cb1Ctx) _ra812e9cb1Loop4() {
	__ractx._ra812e9cb1Step5()
	__ractx._ra812e9cb1If6()
	__ractx._ra812e9cb1Step9()
	__ractx._ra812e9cb1Step10()
	__ractx._ra812e9cb1If11()
	__ractx._ra812e9cb1If15()
	__ractx._ra812e9cb1If19()
	__ractx._ra812e9cb1Step23()
	__ractx._ra812e9cb1Range24()
}
func (__ractx *_ra812e9cb1Ctx) _ra812e9cb1Post29() {
	__ractx.v9++
}
func (__ractx *_ra812e9cb1Ctx) _ra812e9cb1For1() {
	__ractx._ra812e9cb1Init2()
	for __ractx._ra812e9cb1Cond3() {
		if _ra812e9cb1RunLoop(1, func() {
			__ractx._ra812e9cb1Loop4()
		}) {
			return
		}
		__ractx._ra812e9cb1Post29()
	}
}
func (__ractx *_ra812e9cb1Ctx) _ra812e9cb1Step30() {
	__ractx.v0.Transcript = __ractx.v2.Messages
}
