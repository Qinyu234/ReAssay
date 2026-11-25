package perm

func (__ractx *_raed50e717Ctx) _raed50e717IfInit9() {
	__ractx.v4 = __ractx.v2.AllowsRead("src/pkg/main.go")
}
func (__ractx *_raed50e717Ctx) _raed50e717Step11() {
	__ractx.v0.Fatalf("the child capability should retain the parent's read permission: %v", __ractx.v4)
}
func (__ractx *_raed50e717Ctx) _raed50e717Then10() {
	__ractx._raed50e717Step11()
}
func (__ractx *_raed50e717Ctx) _raed50e717If7() {
	__ractx._raed50e717IfInit9()
	if __ractx._raed50e717Cond8() {
		__ractx._raed50e717Then10()
	}
}
func (__ractx *_raed50e717Ctx) _raed50e717Cond13() bool {
	return __ractx.v5 == nil
}
func (__ractx *_raed50e717Ctx) _raed50e717IfInit14() {
	__ractx.v5 = __ractx.v2.AllowsRead("lib/main.go")
}
func (__ractx *_raed50e717Ctx) _raed50e717Step16() {
	__ractx.v0.Fatal("the child capability should not read outside the parent path scope")
}
func (__ractx *_raed50e717Ctx) _raed50e717Then15() {
	__ractx._raed50e717Step16()
}
func (__ractx *_raed50e717Ctx) _raed50e717If12() {
	__ractx._raed50e717IfInit14()
	if __ractx._raed50e717Cond13() {
		__ractx._raed50e717Then15()
	}
}
func (__ractx *_raed50e717Ctx) _raed50e717Cond18() bool {
	return __ractx.v6 != nil
}
func (__ractx *_raed50e717Ctx) _raed50e717IfInit19() {
	__ractx.v6 = __ractx.v2.AllowsWrite("src/pkg/main.go")
}
func (__ractx *_raed50e717Ctx) _raed50e717Step21() {
	__ractx.v0.Fatalf("the child capability should retain the parent's write permission: %v", __ractx.v6)
}
func (__ractx *_raed50e717Ctx) _raed50e717Then20() {
	__ractx._raed50e717Step21()
}
func (__ractx *_raed50e717Ctx) _raed50e717If17() {
	__ractx._raed50e717IfInit19()
	if __ractx._raed50e717Cond18() {
		__ractx._raed50e717Then20()
	}
}
func (__ractx *_raed50e717Ctx) _raed50e717Cond23() bool {
	return __ractx.v7 == nil
}
func (__ractx *_raed50e717Ctx) _raed50e717IfInit24() {
	__ractx.v7 = __ractx.v2.AllowsWrite("lib/main.go")
}
func (__ractx *_raed50e717Ctx) _raed50e717Step26() {
	__ractx.v0.Fatal("the child capability should not write outside the parent path scope")
}
func (__ractx *_raed50e717Ctx) _raed50e717Then25() {
	__ractx._raed50e717Step26()
}
func (__ractx *_raed50e717Ctx) _raed50e717If22() {
	__ractx._raed50e717IfInit24()
	if __ractx._raed50e717Cond23() {
		__ractx._raed50e717Then25()
	}
}
func (__ractx *_raed50e717Ctx) _raed50e717Cond28() bool {
	return __ractx.v8 != nil
}
func (__ractx *_raed50e717Ctx) _raed50e717IfInit29() {
	__ractx.v8 = __ractx.v2.AllowsExec("go")
}
func (__ractx *_raed50e717Ctx) _raed50e717Step31() {
	__ractx.v0.Fatalf("the child capability should retain the parent's execute permission: %v", __ractx.v8)
}
