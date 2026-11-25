package world

func _raafe698c3RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raafe698c3RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raafe698c3RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raafe698c3Loop)
	if !_raafe698c3LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raafe698c3LoopMatches(signal _raafe698c3Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raafe698c3All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raafe698c3Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (o Op) inverseSpliceRestore(prior []byte) (Op, error) {
	at, err := locateSplice(prior, o.Post, o.Off, o.Hint)
	if err != nil {
		return Op{}, err
	}
	return Op{Kind: KindSplice, Path: o.Path, Off: uint64(at),
		Drop: uint64(len(o.Post)), Content: append([]byte(nil), o.Pre...)}, nil
}
