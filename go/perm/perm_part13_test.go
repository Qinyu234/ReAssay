package perm

import "testing"

func (__ractx *_ra164738baCtx) _ra164738baStep33() {
	__ractx.v9 = []struct {
		name   string
		mutate func(*Options)
	}{{"path", func(o *Options) {
		o.Scope.PathPrefix = "src/pkg"
	}}, {"workspace", func(o *Options) {
		o.Scope.WorkspaceID = "ws-2"
	}}, {"session", func(o *Options) {
		o.Scope.SessionID = "sess-2"
	}}, {"configuration", func(o *Options) {
		o.Scope.ConfigurationID = "cfg-2"
	}}, {"delegate", func(o *Options) {
		o.Delegate = true
	}}, {"budget", func(o *Options) {
		o.MaxBytes = 1
	}}, {"kinds", func(o *Options) {
		o.Kinds = []Kind{KindRead}
	}}}
}
func (__ractx *_ra164738baCtx) _ra164738baRangeValue35() {
	__ractx.t12 = __ractx.v9
}
func (__ractx *_ra164738baCtx) _ra164738baStep37() {
	__ractx.v0.Run(__ractx.v10.name, func(t *testing.T) {
		opts := testOptions()
		__ractx.v10.mutate(&opts)
		if got := mustGrant(t, opts).Digest(); got == __ractx.v3 {
			t.Fatalf("changing %s should change the digest", __ractx.v10.name)
		}
	})
}
func (__ractx *_ra164738baCtx) _ra164738baLoop36() {
	__ractx._ra164738baStep37()
}
func (__ractx *_ra164738baCtx) _ra164738baRange34() {
	__ractx._ra164738baRangeValue35()
	for _, __ractx.v10 = range __ractx.t12 {
		if _ra164738baRunLoop(1, func() {
			__ractx._ra164738baLoop36()
		}) {
			return
		}
	}
}
func (__ractx *_ra164738baCtx) execute() {
	__ractx._ra164738baStep1()
	__ractx._ra164738baStep2()
	__ractx._ra164738baStep3()
	__ractx._ra164738baIf4()
	__ractx._ra164738baIf8()
	__ractx._ra164738baIf13()
	__ractx._ra164738baStep17()
	__ractx._ra164738baStep18()
	__ractx._ra164738baStep19()
	__ractx._ra164738baIf20()
	__ractx._ra164738baStep25()
	__ractx._ra164738baStep26()
	__ractx._ra164738baStep27()
	__ractx._ra164738baIf28()
	__ractx._ra164738baStep33()
	__ractx._ra164738baRange34()
}

var _ra164738baReturn = &struct{}{}

type _ra164738baLoop struct {
	id        int
	breakLoop bool
}

func _ra164738baRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra164738baRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra164738baReturn {
		panic(value)
	}
}
func _ra164738baRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra164738baRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra164738baRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra164738baLoop)
	if !_ra164738baLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra164738baLoopMatches(signal _ra164738baLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
