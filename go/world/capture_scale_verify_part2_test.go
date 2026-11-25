package world

func (__ractx *_rac7e916d6Ctx) _rac7e916d6For2() {
	__ractx._rac7e916d6Init3()
	for __ractx._rac7e916d6Cond4() {
		if _rac7e916d6RunLoop(1, func() {
			__ractx._rac7e916d6Loop5()
		}) {
			return
		}
		__ractx._rac7e916d6Post16()
	}
}
func (__ractx *_rac7e916d6Ctx) _rac7e916d6Step17() {
	__ractx.v6 += int64(len(__ractx.v3))
}
func (__ractx *_rac7e916d6Ctx) _rac7e916d6Cond19() bool {
	return !__ractx.v14 || __ractx.v13 != digestOf(__ractx.v3)
}
func (__ractx *_rac7e916d6Ctx) _rac7e916d6IfInit20() {
	__ractx.v13, __ractx.v14 = __ractx.v1.Files["shared.txt"]
}
func (__ractx *_rac7e916d6Ctx) _rac7e916d6Step22() {
	__ractx.v0.Fatalf("shared.txt = %q ok=%v, want %s", __ractx.v13, __ractx.v14, digestOf(__ractx.v3))
}
func (__ractx *_rac7e916d6Ctx) _rac7e916d6Then21() {
	__ractx._rac7e916d6Step22()
}
func (__ractx *_rac7e916d6Ctx) _rac7e916d6If18() {
	__ractx._rac7e916d6IfInit20()
	if __ractx._rac7e916d6Cond19() {
		__ractx._rac7e916d6Then21()
	}
}
func (__ractx *_rac7e916d6Ctx) _rac7e916d6Cond24() bool {
	return __ractx.v4.Files["shared.txt"] != __ractx.v1.Files["shared.txt"]
}
func (__ractx *_rac7e916d6Ctx) _rac7e916d6Step26() {
	__ractx.v0.Fatalf("the same file has different digests: single-file world %s, multi-file world %s",
		__ractx.v4.Files["shared.txt"], __ractx.v1.Files["shared.txt"])
}
func (__ractx *_rac7e916d6Ctx) _rac7e916d6Then25() {
	__ractx._rac7e916d6Step26()
}
func (__ractx *_rac7e916d6Ctx) _rac7e916d6If23() {
	if __ractx._rac7e916d6Cond24() {
		__ractx._rac7e916d6Then25()
	}
}
func (__ractx *_rac7e916d6Ctx) execute() {
	__ractx._rac7e916d6Step1()
	{
		__ractx.v6 = *new(int64)
	}
	__ractx._rac7e916d6For2()
	__ractx._rac7e916d6Step17()
	__ractx._rac7e916d6If18()
	__ractx._rac7e916d6If23()
	{
		__ractx.t5 = __ractx.v6
		panic(_rac7e916d6Return)
	}
}

var _rac7e916d6Return = &struct{}{}

type _rac7e916d6Loop struct {
	id        int
	breakLoop bool
}

func _rac7e916d6RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac7e916d6RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac7e916d6Return {
		panic(value)
	}
}
func _rac7e916d6RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac7e916d6RecoverLoop(id, recover())
	}()
	fn()
	return
}
