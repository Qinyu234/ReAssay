package perm

import "testing"

func (__ractx *_ra2cea2002Ctx) execute() {
	__ractx._ra2cea2002Step1()
	__ractx._ra2cea2002Step2()
	__ractx._ra2cea2002Step3()
	__ractx._ra2cea2002Step4()
	__ractx._ra2cea2002Step5()
	__ractx._ra2cea2002Step6()
	__ractx._ra2cea2002Step7()
	__ractx._ra2cea2002Step8()
	__ractx._ra2cea2002If9()
	__ractx._ra2cea2002If13()
	__ractx._ra2cea2002If17()
	__ractx._ra2cea2002If22()
	__ractx._ra2cea2002If27()
}

var _ra2cea2002Return = &struct{}{}

type _ra2cea2002Loop struct {
	id        int
	breakLoop bool
}

func _ra2cea2002RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra2cea2002RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2cea2002Return {
		panic(value)
	}
}
func _ra2cea2002RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2cea2002RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra2cea2002RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2cea2002Loop)
	if !_ra2cea2002LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2cea2002LoopMatches(signal _ra2cea2002Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra2cea2002All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra2cea2002Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestAttenuateRejectsScopeWidening(t *testing.T) {
	parent := mustGrant(t, testOptions())
	cases := []struct {
		name   string
		mutate func(*Scope)
	}{{"path to root", func(s *Scope) {
		s.PathPrefix = ""
	}}, {"path sibling", func(s *Scope) {
		s.PathPrefix = "lib"
	}}, {"path shared prefix", func(s *Scope) {
		s.PathPrefix = "srcx"
	}}, {"workspace other", func(s *Scope) {
		s.WorkspaceID = "ws-2"
	}}, {"workspace wildcard", func(s *Scope) {
		s.WorkspaceID = ""
	}}, {"session other", func(s *Scope) {
		s.SessionID = "sess-2"
	}}, {"session wildcard", func(s *Scope) {
		s.SessionID = ""
	}}, {"configuration other", func(s *Scope) {
		s.ConfigurationID = "cfg-2"
	}}, {"configuration wildcard", func(s *Scope) {
		s.ConfigurationID = ""
	}}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			opts := testOptions()
			tc.mutate(&opts.Scope)
			child := mustGrant(t, opts)
			if _, err := Attenuate(parent, child); err == nil {
				t.Fatalf("widening the scope via %s should be rejected", tc.name)
			}
		})
	}
}
