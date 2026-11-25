package store

func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6If50() {
	if __ractx._ra1e0d99a6Cond51() {
		__ractx._ra1e0d99a6Then52()
	}
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Step54() {
	assertLineage(assertLineageArgs{t: __ractx.v0,
		header: __ractx.v13.Header, parent: __ractx.v2.ID(), root: __ractx.v2.ID(), depth: 1, kind: "subagent"})
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Loop49() {
	__ractx._ra1e0d99a6If50()
	__ractx._ra1e0d99a6Step54()
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Range47() {
	__ractx._ra1e0d99a6RangeValue48()
	for __ractx.v12, __ractx.v13 = range __ractx.t18 {
		if _ra1e0d99a6RunLoop(1, func() {
			__ractx._ra1e0d99a6Loop49()
		}) {
			return
		}
	}
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Cond56() bool {
	return len(__ractx.v10[0].Events) != 1 || __ractx.v10[0].Events[0].Content != "subtask question"
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Step58() {
	__ractx.v0.Fatalf("Children did not include events: %+v", __ractx.v10[0].Events)
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Then57() {
	__ractx._ra1e0d99a6Step58()
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6If55() {
	if __ractx._ra1e0d99a6Cond56() {
		__ractx._ra1e0d99a6Then57()
	}
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Step59() {
	__ractx.v14, __ractx.v3 = __ractx.v1.Children(__ractx.v4.ID())
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Cond61() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Step63() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Then62() {
	__ractx._ra1e0d99a6Step63()
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6If60() {
	if __ractx._ra1e0d99a6Cond61() {
		__ractx._ra1e0d99a6Then62()
	}
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Cond65() bool {
	return __ractx.v14 == nil || len(__ractx.v14) != 0
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Step67() {
	__ractx.v0.Fatalf("a session with no children should return an empty list, got %#v", __ractx.v14)
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Then66() {
	__ractx._ra1e0d99a6Step67()
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6If64() {
	if __ractx._ra1e0d99a6Cond65() {
		__ractx._ra1e0d99a6Then66()
	}
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Step68() {
	__ractx.v15, __ractx.v3 = __ractx.v1.Children("s999")
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Cond70() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Step72() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra1e0d99a6Ctx) _ra1e0d99a6Then71() {
	__ractx._ra1e0d99a6Step72()
}
