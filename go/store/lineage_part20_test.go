package store

func (__ractx *_racff9f2f7Ctx) _racff9f2f7Then43() {
	__ractx._racff9f2f7Step44()
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7If41() {
	if __ractx._racff9f2f7Cond42() {
		__ractx._racff9f2f7Then43()
	}
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Step45() {
	__ractx.v10, __ractx.v3 = __ractx.v8.CreateChild(`/w`, "deepseek", "flash", "s1", 1)
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Cond47() bool {
	return __ractx.v3 != nil
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Step49() {
	__ractx.v0.Fatalf("the legacy session cannot be used as a parent: %v", __ractx.v3)
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Then48() {
	__ractx._racff9f2f7Step49()
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7If46() {
	if __ractx._racff9f2f7Cond47() {
		__ractx._racff9f2f7Then48()
	}
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Step50() {
	assertLineage(assertLineageArgs{t: __ractx.v0,
		header: __ractx.v10.Header, parent: "s1", root: "s1", depth: 1, kind: "subagent"})
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Cond52() bool {
	return _raAny(func() bool {
		return __ractx.v11 != "s1"
	}, func() bool {
		return __ractx.v12 != "s1"
	}, func() bool {
		return __ractx.v13 != 1
	}, func() bool {
		return __ractx.v14 != "subagent"
	})
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7IfInit53() {
	__ractx.v11, __ractx.v12, __ractx.v13, __ractx.v14 = metaRow(__ractx.v0, __ractx.v8, __ractx.v10.ID())
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Step55() {
	__ractx.v0.Fatalf("child session meta = %q %q %d %q", __ractx.v11, __ractx.v12, __ractx.v13, __ractx.v14)
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Then54() {
	__ractx._racff9f2f7Step55()
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7If51() {
	__ractx._racff9f2f7IfInit53()
	if __ractx._racff9f2f7Cond52() {
		__ractx._racff9f2f7Then54()
	}
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Step56() {
	__ractx.v15, __ractx.v3 = __ractx.v8.Children("s1")
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Cond58() bool {
	return __ractx.v3 != nil
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Step60() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Then59() {
	__ractx._racff9f2f7Step60()
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7If57() {
	if __ractx._racff9f2f7Cond58() {
		__ractx._racff9f2f7Then59()
	}
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Cond62() bool {
	return len(__ractx.v15) != 1 || __ractx.v15[0].ID() != __ractx.v10.ID()
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Step64() {
	__ractx.v0.Fatalf("Children of the legacy session = %+v", __ractx.v15)
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Then63() {
	__ractx._racff9f2f7Step64()
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7If61() {
	if __ractx._racff9f2f7Cond62() {
		__ractx._racff9f2f7Then63()
	}
}
