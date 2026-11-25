package modelserver_test

import "reassay/modelserver"

func (__ractx *_ra8b0cbafcCtx) _ra8b0cbafcIf24() {
	if __ractx._ra8b0cbafcCond25() {
		__ractx._ra8b0cbafcThen26()
	}
}
func (__ractx *_ra8b0cbafcCtx) _ra8b0cbafcCond29() bool {
	return _raAny(func() bool {
		return __ractx.v14.Configuration != __ractx.v4
	}, func() bool {
		return __ractx.v14.ConfigurationRevision != __ractx.v5.Revision
	}, func() bool {
		return __ractx.v14.ConfigurationDigest != __ractx.v6
	}, func() bool {
		return __ractx.v14.ContextDigest != __ractx.v9
	})
}
func (__ractx *_ra8b0cbafcCtx) _ra8b0cbafcStep31() {
	__ractx.v0.Fatalf("the failure row did not record the configuration binding: %+v", __ractx.v14)
}
func (__ractx *_ra8b0cbafcCtx) _ra8b0cbafcThen30() {
	__ractx._ra8b0cbafcStep31()
}
func (__ractx *_ra8b0cbafcCtx) _ra8b0cbafcIf28() {
	if __ractx._ra8b0cbafcCond29() {
		__ractx._ra8b0cbafcThen30()
	}
}
func (__ractx *_ra8b0cbafcCtx) execute() {
	__ractx._ra8b0cbafcStep1()
	__ractx._ra8b0cbafcStep2()
	__ractx._ra8b0cbafcStep3()
	__ractx._ra8b0cbafcStep4()
	__ractx._ra8b0cbafcStep5()
	__ractx._ra8b0cbafcStep6()
	__ractx._ra8b0cbafcStep7()
	__ractx._ra8b0cbafcStep8()
	__ractx._ra8b0cbafcStep9()
	__ractx._ra8b0cbafcIf10()
	__ractx._ra8b0cbafcStep14()
	__ractx._ra8b0cbafcIf15()
	{
		__ractx.v14 = *new(modelserver.UsageLine)
	}
	__ractx._ra8b0cbafcIf19()
	__ractx._ra8b0cbafcIf24()
	__ractx._ra8b0cbafcIf28()
}

var _ra8b0cbafcReturn = &struct{}{}

type _ra8b0cbafcLoop struct {
	id        int
	breakLoop bool
}

func _ra8b0cbafcRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8b0cbafcRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8b0cbafcReturn {
		panic(value)
	}
}
func _ra8b0cbafcRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8b0cbafcRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8b0cbafcRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8b0cbafcLoop)
	if !_ra8b0cbafcLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8b0cbafcLoopMatches(signal _ra8b0cbafcLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8b0cbafcAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
