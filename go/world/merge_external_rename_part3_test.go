package world

func (__ractx *_rac39258b6Ctx) _rac39258b6Cond41() bool {
	return __ractx.v10 != nil
}
func (__ractx *_rac39258b6Ctx) _rac39258b6IfInit42() {
	__ractx.v10 = __ractx.v9.Apply(__ractx.v1)
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Step44() {
	__ractx.v0.Fatal(__ractx.v10)
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Then43() {
	__ractx._rac39258b6Step44()
}
func (__ractx *_rac39258b6Ctx) _rac39258b6If40() {
	__ractx._rac39258b6IfInit42()
	if __ractx._rac39258b6Cond41() {
		__ractx._rac39258b6Then43()
	}
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Step45() {
	__ractx.v11, __ractx.v4 = __ractx.v1.ReadBytes("old.txt")
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Cond47() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Step49() {
	__ractx.v0.Fatalf("old.txt is missing after undo: %v", __ractx.v4)
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Then48() {
	__ractx._rac39258b6Step49()
}
func (__ractx *_rac39258b6Ctx) _rac39258b6If46() {
	if __ractx._rac39258b6Cond47() {
		__ractx._rac39258b6Then48()
	}
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Cond51() bool {
	return string(__ractx.v11) != "content\n"
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Step53() {
	__ractx.v0.Fatalf("content after undo = %q", __ractx.v11)
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Then52() {
	__ractx._rac39258b6Step53()
}
func (__ractx *_rac39258b6Ctx) _rac39258b6If50() {
	if __ractx._rac39258b6Cond51() {
		__ractx._rac39258b6Then52()
	}
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Cond55() bool {
	return __ractx.v13 != nil || __ractx.v12
}
func (__ractx *_rac39258b6Ctx) _rac39258b6IfInit56() {
	__ractx.v12, __ractx.v13 = __ractx.v1.ExistsFile("new.txt")
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Step58() {
	__ractx.v0.Fatalf("new.txt is still present after undo: %v, %v", __ractx.v12, __ractx.v13)
}
func (__ractx *_rac39258b6Ctx) _rac39258b6Then57() {
	__ractx._rac39258b6Step58()
}
func (__ractx *_rac39258b6Ctx) _rac39258b6If54() {
	__ractx._rac39258b6IfInit56()
	if __ractx._rac39258b6Cond55() {
		__ractx._rac39258b6Then57()
	}
}
