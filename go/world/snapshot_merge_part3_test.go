package world

func (__ractx *_rad40ee158Ctx) _rad40ee158Step41() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Then40() {
	__ractx._rad40ee158Step41()
}
func (__ractx *_rad40ee158Ctx) _rad40ee158If38() {
	if __ractx._rad40ee158Cond39() {
		__ractx._rad40ee158Then40()
	}
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Step42() {
	__ractx.v11, __ractx.v6 = __ractx.v1.MergeExternal(__ractx.v5, __ractx.v10)
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Cond44() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Step46() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Then45() {
	__ractx._rad40ee158Step46()
}
func (__ractx *_rad40ee158Ctx) _rad40ee158If43() {
	if __ractx._rad40ee158Cond44() {
		__ractx._rad40ee158Then45()
	}
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Cond48() bool {
	return len(__ractx.v11) != 3
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Step50() {
	__ractx.v0.Fatalf("pairs = %d, want 3", len(__ractx.v11))
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Then49() {
	__ractx._rad40ee158Step50()
}
func (__ractx *_rad40ee158Ctx) _rad40ee158If47() {
	if __ractx._rad40ee158Cond48() {
		__ractx._rad40ee158Then49()
	}
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Init52() {
	__ractx.v12 = len(__ractx.v11) - 1
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Cond53() bool {
	return __ractx.v12 >= 0
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Cond56() bool {
	return __ractx.v13 != nil
}
func (__ractx *_rad40ee158Ctx) _rad40ee158IfInit57() {
	__ractx.v13 = __ractx.v11[__ractx.v12].Inverse.Apply(__ractx.v1)
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Step59() {
	__ractx.v0.Fatalf("undo %s: %v", __ractx.v11[__ractx.v12].Forward.Path, __ractx.v13)
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Then58() {
	__ractx._rad40ee158Step59()
}
func (__ractx *_rad40ee158Ctx) _rad40ee158If55() {
	__ractx._rad40ee158IfInit57()
	if __ractx._rad40ee158Cond56() {
		__ractx._rad40ee158Then58()
	}
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Loop54() {
	__ractx._rad40ee158If55()
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Post60() {
	__ractx.v12--
}
func (__ractx *_rad40ee158Ctx) _rad40ee158For51() {
	__ractx._rad40ee158Init52()
	for __ractx._rad40ee158Cond53() {
		if _rad40ee158RunLoop(1, func() {
			__ractx._rad40ee158Loop54()
		}) {
			return
		}
		__ractx._rad40ee158Post60()
	}
}
