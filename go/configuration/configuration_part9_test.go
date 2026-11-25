package configuration_test

import "encoding/json"

func (__ractx *_ra6c3ca0cdCtx) execute() {
	__ractx._ra6c3ca0cdStep1()
	__ractx._ra6c3ca0cdStep2()
	__ractx._ra6c3ca0cdStep3()
	__ractx._ra6c3ca0cdStep4()
	__ractx._ra6c3ca0cdIf5()
	__ractx._ra6c3ca0cdIf9()
	__ractx._ra6c3ca0cdIf13()
	__ractx._ra6c3ca0cdIf17()
	__ractx._ra6c3ca0cdIf21()
	__ractx._ra6c3ca0cdIf25()
	__ractx._ra6c3ca0cdIf29()
	__ractx._ra6c3ca0cdStep33()
	__ractx._ra6c3ca0cdStep34()
	__ractx._ra6c3ca0cdIf35()
	__ractx._ra6c3ca0cdIf39()
	__ractx._ra6c3ca0cdStep43()
	__ractx._ra6c3ca0cdIf44()
	__ractx._ra6c3ca0cdIf48()
	__ractx._ra6c3ca0cdStep52()
	__ractx._ra6c3ca0cdIf53()
	__ractx._ra6c3ca0cdIf57()
	__ractx._ra6c3ca0cdStep61()
	__ractx._ra6c3ca0cdIf62()
	__ractx._ra6c3ca0cdIf66()
	__ractx._ra6c3ca0cdStep70()
	__ractx._ra6c3ca0cdIf71()
	__ractx._ra6c3ca0cdIf75()
	__ractx._ra6c3ca0cdStep93()
	__ractx._ra6c3ca0cdIf94()
	{
		__ractx.v18 = *new(struct {
			Configurations []map[string]json.RawMessage `json:"configurations"`
		})
	}
	__ractx._ra6c3ca0cdIf98()
	__ractx._ra6c3ca0cdIf103()
	__ractx._ra6c3ca0cdRange107()
	{
		__ractx.v22 = *new(map[string]json.RawMessage)
	}
	__ractx._ra6c3ca0cdIf115()
	{
		__ractx.v24 = *new([]map[string]json.RawMessage)
	}
	__ractx._ra6c3ca0cdIf120()
	__ractx._ra6c3ca0cdRange125()
	__ractx._ra6c3ca0cdIf133()
	__ractx._ra6c3ca0cdStep138()
	__ractx._ra6c3ca0cdStep139()
	__ractx._ra6c3ca0cdIf140()
	__ractx._ra6c3ca0cdIf144()
}

var _ra6c3ca0cdReturn = &struct{}{}

type _ra6c3ca0cdLoop struct {
	id        int
	breakLoop bool
}

func _ra6c3ca0cdRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra6c3ca0cdRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra6c3ca0cdReturn {
		panic(value)
	}
}
func _ra6c3ca0cdRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra6c3ca0cdRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra6c3ca0cdRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra6c3ca0cdLoop)
	if !_ra6c3ca0cdLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra6c3ca0cdLoopMatches(signal _ra6c3ca0cdLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra6c3ca0cdAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
