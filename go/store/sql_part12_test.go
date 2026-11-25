package store

func (__ractx *_ra4d3697fCtx) _ra4d3697fStep7() {
	__ractx.v4 = []TodoItem{{Content: "write main.go", Status: "pending"}, {Content: "run tests", Status: "in_progress"}}
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fStep8() {
	__ractx.v5 = []TodoItem{{Content: "review", Status: "done"}}
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fCond10() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fIfInit11() {
	__ractx.v6 = __ractx.v2.Append(Event{Role: "user", Content: "ask"},
		Event{Role: "tool", FsSeq: 3}, Event{Type: "todo", Dir: "in",
			Items: __ractx.v4}, Event{Type: "todo", Dir: "in",
			Items: __ractx.v5}, Event{Type: "notice", Dir: "out",
			Content: "the world was rolled back"}, Event{Role: "assistant",
			Content: "answer", FsSeq: 9}, Event{Role: "tool", FsSeq: 4})
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fStep13() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fThen12() {
	__ractx._ra4d3697fStep13()
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fIf9() {
	__ractx._ra4d3697fIfInit11()
	if __ractx._ra4d3697fCond10() {
		__ractx._ra4d3697fThen12()
	}
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fStep14() {
	__ractx.v7, __ractx.v3 = __ractx.v1.Load(__ractx.v2.ID())
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fCond16() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fStep18() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fThen17() {
	__ractx._ra4d3697fStep18()
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fIf15() {
	if __ractx._ra4d3697fCond16() {
		__ractx._ra4d3697fThen17()
	}
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fCond20() bool {
	return __ractx.v8 != 9
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fIfInit21() {
	__ractx.v8 = __ractx.v7.LastFsSeq()
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fStep23() {
	__ractx.v0.Fatalf("LastFsSeq = %d, want 9", __ractx.v8)
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fThen22() {
	__ractx._ra4d3697fStep23()
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fIf19() {
	__ractx._ra4d3697fIfInit21()
	if __ractx._ra4d3697fCond20() {
		__ractx._ra4d3697fThen22()
	}
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fStep24() {
	__ractx.v9, __ractx.v10 = __ractx.v7.LastTodo()
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fCond26() bool {
	return _raAny(func() bool {
		return !__ractx.v10
	}, func() bool {
		return len(__ractx.v9) != 1
	}, func() bool {
		return __ractx.v9[0].Content != "review"
	})
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fStep28() {
	__ractx.v0.Fatalf("LastTodo = %+v, %v", __ractx.v9, __ractx.v10)
}
func (__ractx *_ra4d3697fCtx) _ra4d3697fThen27() {
	__ractx._ra4d3697fStep28()
}
