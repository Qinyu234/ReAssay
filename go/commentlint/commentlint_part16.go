package commentlint

func (__ractx *_ra386e0d85Ctx) _ra386e0d85CaseBody23() {
	__ractx._ra386e0d85Step24()
	__ractx._ra386e0d85Step25()
	__ractx._ra386e0d85For26()
	__ractx._ra386e0d85If30()
	__ractx._ra386e0d85Step36()
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85Step38() {
	__ractx.v4++
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85SwitchDefault37() {
	__ractx._ra386e0d85Step38()
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85Case39() {
	if __ractx._ra386e0d85Case22() {
		__ractx._ra386e0d85CaseBody23()
		return
	} else {
		__ractx._ra386e0d85SwitchDefault37()
	}
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85Case40() {
	if __ractx._ra386e0d85Case13() {
		__ractx._ra386e0d85CaseBody14()
		return
	} else {
		__ractx._ra386e0d85Case39()
	}
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85Case41() {
	if __ractx._ra386e0d85Case10() {
		__ractx._ra386e0d85CaseBody11()
		return
	} else {
		__ractx._ra386e0d85Case40()
	}
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85Case42() {
	if __ractx._ra386e0d85Case7() {
		__ractx._ra386e0d85CaseBody8()
		return
	} else {
		__ractx._ra386e0d85Case41()
	}
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85Switch6() {
	__ractx._ra386e0d85Case42()
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85Loop5() {
	__ractx._ra386e0d85Switch6()
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85For2() {
	__ractx._ra386e0d85Init3()
	for __ractx._ra386e0d85Cond4() {
		if _ra386e0d85RunLoop(1, func() {
			__ractx._ra386e0d85Loop5()
		}) {
			return
		}
	}
}
func (__ractx *_ra386e0d85Ctx) execute() {
	__ractx._ra386e0d85Step1()
	__ractx._ra386e0d85For2()
	{
		__ractx.t2 = __ractx.v3
		panic(_ra386e0d85Return)
	}
}

var _ra386e0d85Return = &struct{}{}

type _ra386e0d85Loop struct {
	id        int
	breakLoop bool
}

func _ra386e0d85RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra386e0d85RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra386e0d85Return {
		panic(value)
	}
}
func _ra386e0d85RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra386e0d85RecoverLoop(id, recover())
	}()
	fn()
	return
}
