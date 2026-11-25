package cases

import (
	"context"
	"os/exec"
	"time"
)

func _raa0e96fe2RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa0e96fe2RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa0e96fe2Return {
		panic(value)
	}
}
func _raa0e96fe2RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa0e96fe2RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa0e96fe2RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa0e96fe2Loop)
	if !_raa0e96fe2LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa0e96fe2LoopMatches(signal _raa0e96fe2Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa0e96fe2All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa0e96fe2Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func probeAvailable(ctx context.Context, variant Variant) bool {
	if len(variant.Probe) == 0 {
		return true
	}
	if _, err := exec.LookPath(variant.Probe[0]); err != nil {
		return false
	}
	probeCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(probeCtx, variant.Probe[0], variant.Probe[1:]...)
	cmd.Env = commandEnv(Command{}, "")
	return cmd.Run() == nil
}
