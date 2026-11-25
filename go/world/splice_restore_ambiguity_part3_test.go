package world

func (__ractx *_rabcb33a83Ctx) _rabcb33a83If37() {
	__ractx._rabcb33a83IfInit39()
	if __ractx._rabcb33a83Cond38() {
		__ractx._rabcb33a83Then40()
	}
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Step42() {
	__ractx.v9 = Op{Kind: KindSpliceRestore, Path: "p", Pre: []byte("Z"), Post: []byte("ab"), Off: 0, Hint: 99}
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Cond44() bool {
	return __ractx.v10 != nil
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83IfInit45() {
	__ractx.v10 = __ractx.v9.Apply(__ractx.v1)
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Step47() {
	__ractx.v0.Fatalf("Off exact hit failed: %v", __ractx.v10)
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Then46() {
	__ractx._rabcb33a83Step47()
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83If43() {
	__ractx._rabcb33a83IfInit45()
	if __ractx._rabcb33a83Cond44() {
		__ractx._rabcb33a83Then46()
	}
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Step48() {
	__ractx.v5, __ractx.v6 = __ractx.v1.ReadBytes("p")
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Cond50() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Step52() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Then51() {
	__ractx._rabcb33a83Step52()
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83If49() {
	if __ractx._rabcb33a83Cond50() {
		__ractx._rabcb33a83Then51()
	}
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Cond54() bool {
	return string(__ractx.v5) != "Z--ab"
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Step56() {
	__ractx.v0.Fatalf("Off exact hit result = %q", __ractx.v5)
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Then55() {
	__ractx._rabcb33a83Step56()
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83If53() {
	if __ractx._rabcb33a83Cond54() {
		__ractx._rabcb33a83Then55()
	}
}
func (__ractx *_rabcb33a83Ctx) execute() {
	__ractx._rabcb33a83Step1()
	__ractx._rabcb33a83If2()
	__ractx._rabcb33a83Step7()
	__ractx._rabcb33a83If8()
	__ractx._rabcb33a83Step13()
	__ractx._rabcb33a83If14()
	__ractx._rabcb33a83If18()
	__ractx._rabcb33a83Step22()
	__ractx._rabcb33a83If23()
	__ractx._rabcb33a83Step28()
	__ractx._rabcb33a83If29()
	__ractx._rabcb33a83If33()
	__ractx._rabcb33a83If37()
	__ractx._rabcb33a83Step42()
	__ractx._rabcb33a83If43()
	__ractx._rabcb33a83Step48()
	__ractx._rabcb33a83If49()
	__ractx._rabcb33a83If53()
}

var _rabcb33a83Return = &struct{}{}

type _rabcb33a83Loop struct {
	id        int
	breakLoop bool
}
