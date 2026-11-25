package world

func (__ractx *_ra4067e956Ctx) _ra4067e956Cond40() bool {
	return __ractx.v10 == nil
}
func (__ractx *_ra4067e956Ctx) _ra4067e956IfInit41() {
	__ractx.v9, __ractx.v10 = __ractx.v2.UndoGroup(__ractx.v1, "")
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Step43() {
	__ractx.v0.Fatalf("UndoGroup(\"\") undid %d records, treating undo records as a group", __ractx.v9)
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Then42() {
	__ractx._ra4067e956Step43()
}
func (__ractx *_ra4067e956Ctx) _ra4067e956If39() {
	__ractx._ra4067e956IfInit41()
	if __ractx._ra4067e956Cond40() {
		__ractx._ra4067e956Then42()
	}
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Step44() {
	__ractx.v11, __ractx.v3 = __ractx.v2.Records()
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Cond46() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Step48() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Then47() {
	__ractx._ra4067e956Step48()
}
func (__ractx *_ra4067e956Ctx) _ra4067e956If45() {
	if __ractx._ra4067e956Cond46() {
		__ractx._ra4067e956Then47()
	}
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Cond50() bool {
	return len(__ractx.v11) != len(__ractx.v6)
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Step52() {
	__ractx.v0.Fatalf("a rejected UndoGroup changed the chain: %d records → %d records", len(__ractx.v6), len(__ractx.v11))
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Then51() {
	__ractx._ra4067e956Step52()
}
func (__ractx *_ra4067e956Ctx) _ra4067e956If49() {
	if __ractx._ra4067e956Cond50() {
		__ractx._ra4067e956Then51()
	}
}
func (__ractx *_ra4067e956Ctx) execute() {
	__ractx._ra4067e956Step1()
	__ractx._ra4067e956If2()
	__ractx._ra4067e956Step6()
	__ractx._ra4067e956If7()
	__ractx._ra4067e956If12()
	__ractx._ra4067e956Step17()
	__ractx._ra4067e956If18()
	__ractx._ra4067e956If22()
	__ractx._ra4067e956Step26()
	__ractx._ra4067e956If27()
	__ractx._ra4067e956If31()
	__ractx._ra4067e956If35()
	__ractx._ra4067e956If39()
	__ractx._ra4067e956Step44()
	__ractx._ra4067e956If45()
	__ractx._ra4067e956If49()
}

var _ra4067e956Return = &struct{}{}

type _ra4067e956Loop struct {
	id        int
	breakLoop bool
}

func _ra4067e956RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra4067e956RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra4067e956Return {
		panic(value)
	}
}
