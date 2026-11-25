package bash

func (a Atom) Blocked() bool {
	for scope := a.scope; scope != nil; scope = scope.parent {
		if !scope.entered {
			return true
		}
	}
	return false
}
