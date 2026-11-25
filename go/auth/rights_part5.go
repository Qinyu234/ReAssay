package auth

func _radf5c7c7dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_radf5c7c7dLoop)
	if !_radf5c7c7dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _radf5c7c7dLoopMatches(signal _radf5c7c7dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _radf5c7c7dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _radf5c7c7dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func Attenuate(parent, child Rights) (Rights, error) {
	if err := child.Within(parent); err != nil {
		return Rights{}, err
	}
	return Rights{read: cloneStrings(child.read),
		write: cloneStrings(child.write), exec: cloneStrings(child.exec),
		net: child.net, maxBytes: child.maxBytes, maxAtoms: child.maxAtoms}, nil
}
func (r Rights) MaxBytes() int64 {
	return r.maxBytes
}
func (r Rights) MaxAtoms() int {
	return r.maxAtoms
}
