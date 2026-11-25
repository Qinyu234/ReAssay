package store

func (__ractx *_raa2f3e417Ctx) _raa2f3e417Step8() {
	__ractx.v5 = []Event{{Type: "message", Dir: "out", ID: "a",
		Role: "user", Content: "ask"}, {Type: "message", Dir: "in",
		ID: "b", Parent: "a", Role: "assistant", Content: "answer",
		Ms: 900, TTFTMs: 300, Input: 100, Cached: 40, CacheWrite: 5,
		Output: 20, FsSeq: 9, FsChanged: []string{"a.txt", "b.txt"},
		FsGroup: "g1", FsAtoms: []AtomRef{{Stage: 1, Seq: 7, Exit: 0},
			{Stage: 2, Seq: 8, Exit: 1}, {Stage: 3, Skipped: true}},
		ToolCalls: []ToolCall{{ID: "c1", Name: "bash",
			Arguments: `{"command":"echo hi"}`}}}, {Type: "todo", Dir: "in",
		ID: "c", Parent: "b", Items: []TodoItem{{Content: "write main.go",
			Status: "pending"}, {Content: "run tests", Status: "in_progress"}}},
		{Type: "message", Dir: "out", ID: "d", Parent: "c", Role: "tool",
			Content: "ok", ToolCallID: "c1", FsSeq: 7, FsGroup: "g1"},
		{Type: "message", Dir: "in", ID: "e", Parent: "d",
			Role: "assistant", Content: "done", Ms: 100, TTFTMs: 50, Input: 10, Cached: 2, Output: 3}}
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417Cond10() bool {
	return __ractx.v6 != nil
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417IfInit11() {
	__ractx.v6 = __ractx.v3.Append(__ractx.v5...)
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417Step13() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417Then12() {
	__ractx._raa2f3e417Step13()
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417If9() {
	__ractx._raa2f3e417IfInit11()
	if __ractx._raa2f3e417Cond10() {
		__ractx._raa2f3e417Then12()
	}
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417Cond15() bool {
	return __ractx.v7 != nil
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417IfInit16() {
	__ractx.v7 = __ractx.v2.Close()
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417Step18() {
	__ractx.v0.Fatal(__ractx.v7)
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417Then17() {
	__ractx._raa2f3e417Step18()
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417If14() {
	__ractx._raa2f3e417IfInit16()
	if __ractx._raa2f3e417Cond15() {
		__ractx._raa2f3e417Then17()
	}
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417Step19() {
	__ractx.v8 = openAt(__ractx.v0, __ractx.v1)
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417Step20() {
	__ractx.v9, __ractx.v4 = __ractx.v8.Load(__ractx.v3.ID())
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417Cond22() bool {
	return __ractx.v4 != nil
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417Step24() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_raa2f3e417Ctx) _raa2f3e417Then23() {
	__ractx._raa2f3e417Step24()
}
