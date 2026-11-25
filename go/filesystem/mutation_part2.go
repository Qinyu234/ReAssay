package filesystem

import (
	"context"
	"fmt"
	"reassay/world"
)

func (__ractx *_ra4dc66983Ctx) execute() {
	__ractx._ra4dc66983Step1()
	__ractx._ra4dc66983If2()
	__ractx._ra4dc66983Step5()
	__ractx._ra4dc66983If6()
	__ractx._ra4dc66983If10()
	{
		__ractx.t2, __ractx.t3 = __ractx.v6, nil
		panic(_ra4dc66983Return)
	}
}

var _ra4dc66983Return = &struct{}{}

type _ra4dc66983Loop struct {
	id        int
	breakLoop bool
}

func _ra4dc66983RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra4dc66983RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra4dc66983Return {
		panic(value)
	}
}
func _ra4dc66983RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra4dc66983RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra4dc66983RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra4dc66983Loop)
	if !_ra4dc66983LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra4dc66983LoopMatches(signal _ra4dc66983Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra4dc66983All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra4dc66983Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}

type recordMutationArgs struct {
	ctx    context.Context
	userID string
	cmd    string
	call   string
	group  string
	pair   world.Pair
}

func (m *Manager) recordMutation(args recordMutationArgs) (world.Record, error) {
	record, err := m.appendRecord(appendRecordArgs{ctx: args.ctx,
		userID: args.userID, cmd: args.cmd, call: args.call, group: args.group, stage: 1, pairs: []world.Pair{args.pair}})
	if err != nil {
		return record, m.rollbackWrite([]world.Pair{args.pair}, err)
	}
	return record, nil
}
func (m *Manager) endMutation(cause error) error {
	if err := m.chain.End(); err != nil {
		if cause == nil {
			return fmt.Errorf("cannot clear the interrupt marker: %w", err)
		}
		return fmt.Errorf("%w; the interrupt marker could not be cleared: %v", cause, err)
	}
	return cause
}
