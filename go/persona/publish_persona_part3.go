package persona

import "fmt"

func (__ractx *_raddbb36ceCtx) _raddbb36ceIf20() {
	if __ractx._raddbb36ceCond21() {
		__ractx._raddbb36ceThen22()
	}
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceCond34() bool {
	return int64(len(__ractx.v9)) != __ractx.v2
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceThen35() {
	{
		__ractx.t3, __ractx.t4 = Persona{},
			fmt.Errorf("%w: latest revision of persona %q is %d, not %d",
				ErrConflict, __ractx.v1.ID, len(__ractx.v9), __ractx.v2)
		panic(_raddbb36ceReturn)
	}
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceIf33() {
	if __ractx._raddbb36ceCond34() {
		__ractx._raddbb36ceThen35()
	}
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceStep36() {
	__ractx.v12 = clonePersona(__ractx.v1)
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceStep37() {
	__ractx.v12.Revision = __ractx.v2 + 1
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceStep38() {
	__ractx.v0.personas[__ractx.v1.ID] = append(__ractx.v9, __ractx.v12)
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceCond40() bool {
	return __ractx.v13 != nil
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceIfInit41() {
	__ractx.v13 = __ractx.v0.saveLocked()
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceStep43() {
	__ractx.v0.personas[__ractx.v1.ID] = __ractx.v9
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceThen42() {
	__ractx._raddbb36ceStep43()
	{
		__ractx.t3, __ractx.t4 = Persona{}, __ractx.v13
		panic(_raddbb36ceReturn)
	}
}
func (__ractx *_raddbb36ceCtx) _raddbb36ceIf39() {
	__ractx._raddbb36ceIfInit41()
	if __ractx._raddbb36ceCond40() {
		__ractx._raddbb36ceThen42()
	}
}
func (__ractx *_raddbb36ceCtx) execute() {
	__ractx._raddbb36ceIf1()
	__ractx._raddbb36ceIf5()
	__ractx._raddbb36ceStep8()
	{
		deferFn := __ractx.v0.mu.Unlock
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._raddbb36ceRange9()
	__ractx._raddbb36ceStep19()
	__ractx._raddbb36ceIf20()
	__ractx._raddbb36ceIf33()
	__ractx._raddbb36ceStep36()
	__ractx._raddbb36ceStep37()
	__ractx._raddbb36ceStep38()
	__ractx._raddbb36ceIf39()
	{
		__ractx.t3, __ractx.t4 = clonePersona(__ractx.v12), nil
		panic(_raddbb36ceReturn)
	}
}

var _raddbb36ceReturn = &struct{}{}

type _raddbb36ceLoop struct {
	id        int
	breakLoop bool
}

func _raddbb36ceRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
