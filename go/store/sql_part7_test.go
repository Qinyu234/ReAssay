package store

import "encoding/json"

func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11Cond39() bool {
	return __ractx.v9 != nil
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11IfInit40() {
	__ractx.v9 = json.Unmarshal([]byte(__ractx.v7), &__ractx.v6)
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11Step42() {
	__ractx.v0.Fatal(__ractx.v9)
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11Then41() {
	__ractx._rad9bb9e11Step42()
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11If38() {
	__ractx._rad9bb9e11IfInit40()
	if __ractx._rad9bb9e11Cond39() {
		__ractx._rad9bb9e11Then41()
	}
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11Cond44() bool {
	return _raAny(func() bool {
		return __ractx.v6.Seq != 0
	}, func() bool {
		return __ractx.v6.Role != "user"
	}, func() bool {
		return __ractx.v6.Content != "ask"
	}, func() bool {
		return __ractx.v6.Time == 0
	})
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11Step46() {
	__ractx.v0.Fatalf("payload restored incorrectly: %+v", __ractx.v6)
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11Then45() {
	__ractx._rad9bb9e11Step46()
}
func (__ractx *_rad9bb9e11Ctx) _rad9bb9e11If43() {
	if __ractx._rad9bb9e11Cond44() {
		__ractx._rad9bb9e11Then45()
	}
}
func (__ractx *_rad9bb9e11Ctx) execute() {
	__ractx._rad9bb9e11Step1()
	{
		deferFn := __ractx.v1.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._rad9bb9e11Step2()
	__ractx._rad9bb9e11If3()
	__ractx._rad9bb9e11If7()
	__ractx._rad9bb9e11Step12()
	__ractx._rad9bb9e11If13()
	__ractx._rad9bb9e11If17()
	__ractx._rad9bb9e11If21()
	__ractx._rad9bb9e11If25()
	__ractx._rad9bb9e11If29()
	{
		__ractx.v6 = *new(Event)
	}
	{
		__ractx.v7 = *new(string)
	}
	__ractx._rad9bb9e11If33()
	__ractx._rad9bb9e11If38()
	__ractx._rad9bb9e11If43()
}

var _rad9bb9e11Return = &struct{}{}

type _rad9bb9e11Loop struct {
	id        int
	breakLoop bool
}

func _rad9bb9e11RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rad9bb9e11RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rad9bb9e11Return {
		panic(value)
	}
}
func _rad9bb9e11RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rad9bb9e11RecoverLoop(id, recover())
	}()
	fn()
	return
}
