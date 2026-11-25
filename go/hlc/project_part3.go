package hlc

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

func _raa21d479cRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa21d479cLoop)
	if !_raa21d479cLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa21d479cLoopMatches(signal _raa21d479cLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa21d479cAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa21d479cAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func randomID() (string, error) {
	var raw [6]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", fmt.Errorf("hlc: generate node id: %w", err)
	}
	return hex.EncodeToString(raw[:]), nil
}
