package reversibility

type Class int

const (
	Reversible Class = iota
	Conditional
	Irreversible
)

func (c Class) String() (result1 string) {
	__ractx := &_ra313b95b7Ctx{v0: c}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra313b95b7RecoverReturn(value)
	}()
	defer func() {
		_ra313b95b7RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra313b95b7Ctx struct {
	v0     Class
	t1     string
	defers []func()
	t3     Class
}

func (__ractx *_ra313b95b7Ctx) _ra313b95b7Case2() bool {
	return __ractx.t3 == Reversible
}
func (__ractx *_ra313b95b7Ctx) _ra313b95b7CaseBody3() {
	{
		__ractx.t1 = "reversible"
		panic(_ra313b95b7Return)
	}
}
func (__ractx *_ra313b95b7Ctx) _ra313b95b7Case4() bool {
	return __ractx.t3 == Conditional
}
func (__ractx *_ra313b95b7Ctx) _ra313b95b7CaseBody5() {
	{
		__ractx.t1 = "conditional"
		panic(_ra313b95b7Return)
	}
}
func (__ractx *_ra313b95b7Ctx) _ra313b95b7Case6() bool {
	return __ractx.t3 == Irreversible
}
func (__ractx *_ra313b95b7Ctx) _ra313b95b7CaseBody7() {
	{
		__ractx.t1 = "irreversible"
		panic(_ra313b95b7Return)
	}
}
func (__ractx *_ra313b95b7Ctx) _ra313b95b7SwitchDefault8() {
	{
		__ractx.t1 = "unknown"
		panic(_ra313b95b7Return)
	}
}
func (__ractx *_ra313b95b7Ctx) _ra313b95b7Case9() {
	if __ractx._ra313b95b7Case6() {
		__ractx._ra313b95b7CaseBody7()
		return
	} else {
		__ractx._ra313b95b7SwitchDefault8()
	}
}
func (__ractx *_ra313b95b7Ctx) _ra313b95b7Case10() {
	if __ractx._ra313b95b7Case4() {
		__ractx._ra313b95b7CaseBody5()
		return
	} else {
		__ractx._ra313b95b7Case9()
	}
}
func (__ractx *_ra313b95b7Ctx) _ra313b95b7Case11() {
	if __ractx._ra313b95b7Case2() {
		__ractx._ra313b95b7CaseBody3()
		return
	} else {
		__ractx._ra313b95b7Case10()
	}
}
func (__ractx *_ra313b95b7Ctx) _ra313b95b7Switch1() {
	__ractx.t3 = __ractx.v0
	__ractx._ra313b95b7Case11()
}
func (__ractx *_ra313b95b7Ctx) execute() {
	__ractx._ra313b95b7Switch1()
}
