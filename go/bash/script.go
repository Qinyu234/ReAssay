package bash

const maxNesting = 8

type Op int

const (
	OpStart Op = iota
	OpSeq
	OpAnd
	OpOr
)

func (o Op) String() (result1 string) {
	__ractx := &_raa640cb14Ctx{v0: o}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_raa640cb14RecoverReturn(value)
	}()
	defer func() {
		_raa640cb14RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raa640cb14Ctx struct {
	v0     Op
	t1     string
	defers []func()
	t3     Op
}

func (__ractx *_raa640cb14Ctx) _raa640cb14Case2() bool {
	return __ractx.t3 == OpAnd
}
func (__ractx *_raa640cb14Ctx) _raa640cb14CaseBody3() {
	{
		__ractx.t1 = "&&"
		panic(_raa640cb14Return)
	}
}
func (__ractx *_raa640cb14Ctx) _raa640cb14Case4() bool {
	return __ractx.t3 == OpOr
}
func (__ractx *_raa640cb14Ctx) _raa640cb14CaseBody5() {
	{
		__ractx.t1 = "||"
		panic(_raa640cb14Return)
	}
}
func (__ractx *_raa640cb14Ctx) _raa640cb14Case6() bool {
	return __ractx.t3 == OpSeq
}
func (__ractx *_raa640cb14Ctx) _raa640cb14CaseBody7() {
	{
		__ractx.t1 = ";"
		panic(_raa640cb14Return)
	}
}
func (__ractx *_raa640cb14Ctx) _raa640cb14SwitchEnd8() {
}
func (__ractx *_raa640cb14Ctx) _raa640cb14Case9() {
	if __ractx._raa640cb14Case6() {
		__ractx._raa640cb14CaseBody7()
		return
	} else {
		__ractx._raa640cb14SwitchEnd8()
	}
}
func (__ractx *_raa640cb14Ctx) _raa640cb14Case10() {
	if __ractx._raa640cb14Case4() {
		__ractx._raa640cb14CaseBody5()
		return
	} else {
		__ractx._raa640cb14Case9()
	}
}
func (__ractx *_raa640cb14Ctx) _raa640cb14Case11() {
	if __ractx._raa640cb14Case2() {
		__ractx._raa640cb14CaseBody3()
		return
	} else {
		__ractx._raa640cb14Case10()
	}
}
func (__ractx *_raa640cb14Ctx) _raa640cb14Switch1() {
	__ractx.t3 = __ractx.v0
	__ractx._raa640cb14Case11()
}
