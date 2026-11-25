package modelserver

import "reassay/configuration"

func (__ractx *_ra84777952Ctx) execute() {
	__ractx._ra84777952If1()
	__ractx._ra84777952Step4()
	__ractx._ra84777952If5()
	__ractx._ra84777952If8()
	__ractx._ra84777952Step12()
	{
		__ractx.t2 = nil
		panic(_ra84777952Return)
	}
}

var _ra84777952Return = &struct{}{}

type _ra84777952Loop struct {
	id        int
	breakLoop bool
}

func _ra84777952RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra84777952RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra84777952Return {
		panic(value)
	}
}
func _ra84777952RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra84777952RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra84777952RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra84777952Loop)
	if !_ra84777952LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra84777952LoopMatches(signal _ra84777952Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra84777952All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra84777952Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func validateBindingIdentity(req *ChatRequest, revision configuration.Revision) error {
	if providerMismatch(req.Provider, revision.Provider) {
		return fail(errConflict, "provider conflicts with configuration %s", revision.Provider)
	}
	if modelMismatch(req.Model, revision.Model) {
		return fail(errConflict, "model conflicts with configuration %s", revision.Model)
	}
	return nil
}
func providerMismatch(requested, bound string) bool {
	return _raAll(func() bool {
		return requested != ""
	}, func() bool {
		return bound != ""
	}, func() bool {
		return requested != bound
	})
}
func modelMismatch(requested, bound string) bool {
	return _raAll(func() bool {
		return requested != ""
	}, func() bool {
		return bound != ""
	}, func() bool {
		return requested != bound
	})
}
func applyBindingIdentity(req *ChatRequest, revision configuration.Revision) {
	if req.Provider == "" {
		req.Provider = revision.Provider
	}
	if req.Model == "" {
		req.Model = revision.Model
	}
}
