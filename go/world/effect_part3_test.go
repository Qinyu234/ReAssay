package world

func (__ractx *_radf8ec899Ctx) _radf8ec899IfInit40() {
	__ractx.v8 = __ractx.v6.Forward.Apply(__ractx.v1)
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Step42() {
	__ractx.v0.Fatalf("ext.effect Apply: %v", __ractx.v8)
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Then41() {
	__ractx._radf8ec899Step42()
}
func (__ractx *_radf8ec899Ctx) _radf8ec899If38() {
	__ractx._radf8ec899IfInit40()
	if __ractx._radf8ec899Cond39() {
		__ractx._radf8ec899Then41()
	}
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Step43() {
	__ractx.v9, __ractx.v4 = __ractx.v1.List()
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Cond45() bool {
	return __ractx.v4 != nil
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Step47() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Then46() {
	__ractx._radf8ec899Step47()
}
func (__ractx *_radf8ec899Ctx) _radf8ec899If44() {
	if __ractx._radf8ec899Cond45() {
		__ractx._radf8ec899Then46()
	}
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Cond49() bool {
	return len(__ractx.v9) != len(__ractx.v3) || __ractx.v9[0] != __ractx.v3[0]
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Step51() {
	__ractx.v0.Fatalf("ext.effect Apply changed the world: %v -> %v", __ractx.v3, __ractx.v9)
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Then50() {
	__ractx._radf8ec899Step51()
}
func (__ractx *_radf8ec899Ctx) _radf8ec899If48() {
	if __ractx._radf8ec899Cond49() {
		__ractx._radf8ec899Then50()
	}
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Cond53() bool {
	return len(Record{Pairs: []Pair{__ractx.v6}}.Paths()) != 0
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Step55() {
	__ractx.v0.Fatal("the ext.effect footprint must be empty")
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Then54() {
	__ractx._radf8ec899Step55()
}
func (__ractx *_radf8ec899Ctx) _radf8ec899If52() {
	if __ractx._radf8ec899Cond53() {
		__ractx._radf8ec899Then54()
	}
}
func (__ractx *_radf8ec899Ctx) execute() {
	__ractx._radf8ec899Step1()
	__ractx._radf8ec899If2()
	__ractx._radf8ec899Step7()
	__ractx._radf8ec899If8()
	__ractx._radf8ec899Step12()
	__ractx._radf8ec899If13()
	__ractx._radf8ec899If17()
	__ractx._radf8ec899If21()
	__ractx._radf8ec899If25()
	__ractx._radf8ec899Step29()
	__ractx._radf8ec899If30()
	__ractx._radf8ec899If34()
	__ractx._radf8ec899If38()
	__ractx._radf8ec899Step43()
	__ractx._radf8ec899If44()
	__ractx._radf8ec899If48()
	__ractx._radf8ec899If52()
}

var _radf8ec899Return = &struct{}{}

type _radf8ec899Loop struct {
	id        int
	breakLoop bool
}
