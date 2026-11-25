package world

func (__ractx *_raff28f11cCtx) _raff28f11cStep5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_raff28f11cCtx) _raff28f11cThen4() {
	__ractx._raff28f11cStep5()
}
func (__ractx *_raff28f11cCtx) _raff28f11cIf2() {
	if __ractx._raff28f11cCond3() {
		__ractx._raff28f11cThen4()
	}
}
func (__ractx *_raff28f11cCtx) _raff28f11cCond7() bool {
	return __ractx.v5 != nil || __ractx.v4
}
func (__ractx *_raff28f11cCtx) _raff28f11cIfInit8() {
	_, __ractx.v4, __ractx.v5 = __ractx.v2.Tail()
}
func (__ractx *_raff28f11cCtx) _raff28f11cStep10() {
	__ractx.v0.Fatalf("empty chain Tail ok = %v, %v", __ractx.v4, __ractx.v5)
}
func (__ractx *_raff28f11cCtx) _raff28f11cThen9() {
	__ractx._raff28f11cStep10()
}
func (__ractx *_raff28f11cCtx) _raff28f11cIf6() {
	__ractx._raff28f11cIfInit8()
	if __ractx._raff28f11cCond7() {
		__ractx._raff28f11cThen9()
	}
}
func (__ractx *_raff28f11cCtx) _raff28f11cStep11() {
	appendWrite(__ractx.v0, __ractx.v1, __ractx.v2, "a.txt", "a", "g1")
	__ractx.v6, __ractx.v7, __ractx.v3 = __ractx.v2.Tail()
}
func (__ractx *_raff28f11cCtx) _raff28f11cCond13() bool {
	return _raAny(func() bool {
		return __ractx.v3 != nil
	}, func() bool {
		return !__ractx.v7
	}, func() bool {
		return __ractx.v6.Seq != 1
	}, func() bool {
		return __ractx.v6.Kind != ""
	})
}
func (__ractx *_raff28f11cCtx) _raff28f11cStep15() {
	__ractx.v0.Fatalf("plain write Tail = %+v, %v, %v", __ractx.v6, __ractx.v7, __ractx.v3)
}
func (__ractx *_raff28f11cCtx) _raff28f11cThen14() {
	__ractx._raff28f11cStep15()
}
func (__ractx *_raff28f11cCtx) _raff28f11cIf12() {
	if __ractx._raff28f11cCond13() {
		__ractx._raff28f11cThen14()
	}
}
func (__ractx *_raff28f11cCtx) _raff28f11cCond17() bool {
	return __ractx.v8 != nil
}
func (__ractx *_raff28f11cCtx) _raff28f11cIfInit18() {
	_, __ractx.v8 = __ractx.v2.Undo(__ractx.v1)
}
func (__ractx *_raff28f11cCtx) _raff28f11cStep20() {
	__ractx.v0.Fatal(__ractx.v8)
}
func (__ractx *_raff28f11cCtx) _raff28f11cThen19() {
	__ractx._raff28f11cStep20()
}
func (__ractx *_raff28f11cCtx) _raff28f11cIf16() {
	__ractx._raff28f11cIfInit18()
	if __ractx._raff28f11cCond17() {
		__ractx._raff28f11cThen19()
	}
}
func (__ractx *_raff28f11cCtx) _raff28f11cStep21() {
	__ractx.v6, __ractx.v7, __ractx.v3 = __ractx.v2.Tail()
}
func (__ractx *_raff28f11cCtx) _raff28f11cCond23() bool {
	return _raAny(func() bool {
		return __ractx.v3 != nil
	}, func() bool {
		return !__ractx.v7
	}, func() bool {
		return __ractx.v6.Seq != 2
	}, func() bool {
		return __ractx.v6.Kind != KindUndo
	})
}
func (__ractx *_raff28f11cCtx) _raff28f11cStep25() {
	__ractx.v0.Fatalf("post-undo Tail = %+v, %v, %v", __ractx.v6, __ractx.v7, __ractx.v3)
}
func (__ractx *_raff28f11cCtx) _raff28f11cThen24() {
	__ractx._raff28f11cStep25()
}
