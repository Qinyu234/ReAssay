package bash

func (a Atom) Blocked() bool {
	for scope := a.scope; scope != nil; scope = scope.parent {
		if scope.entered || atomEnters(a, scope) {
			continue
		}
		return true
	}
	return false
}

func atomEnters(atom Atom, target *scope) bool {
	for _, scope := range atom.enters {
		if scope == target {
			return true
		}
	}
	return false
}
