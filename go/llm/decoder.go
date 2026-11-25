package llm

import (
	"strings"
	"time"
)

type decoder struct {
	text    strings.Builder
	model   string
	usage   Usage
	start   time.Time
	ttft    time.Duration
	onDelta func(string)
	parts   map[int]*partialCall
}
type partialCall struct {
	id   string
	name string
	args strings.Builder
}

func (d *decoder) part(index int) *partialCall {
	if d.parts == nil {
		d.parts = map[int]*partialCall{}
	}
	p, ok := d.parts[index]
	if !ok {
		p = &partialCall{}
		d.parts[index] = p
	}
	return p
}
func (d *decoder) toolCalls() (result1 []ToolCall) {
	__ractx := &_rafe5070a2Ctx{v0: d}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_rafe5070a2RecoverReturn(value)
	}()
	defer func() {
		_rafe5070a2RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rafe5070a2Ctx struct {
	v0     *decoder
	t1     []ToolCall
	v2     []ToolCall
	v3     int
	v4     *partialCall
	v5     bool
	defers []func()
}

func (__ractx *_rafe5070a2Ctx) _rafe5070a2Cond2() bool {
	return len(__ractx.v0.parts) == 0
}
func (__ractx *_rafe5070a2Ctx) _rafe5070a2Then3() {
	{
		__ractx.t1 = nil
		panic(_rafe5070a2Return)
	}
}
func (__ractx *_rafe5070a2Ctx) _rafe5070a2If1() {
	if __ractx._rafe5070a2Cond2() {
		__ractx._rafe5070a2Then3()
	}
}
func (__ractx *_rafe5070a2Ctx) _rafe5070a2Step4() {
	__ractx.v2 = make([]ToolCall, 0, len(__ractx.v0.parts))
}
func (__ractx *_rafe5070a2Ctx) _rafe5070a2Init6() {
	__ractx.v3 = 0
}
func (__ractx *_rafe5070a2Ctx) _rafe5070a2Cond7() bool {
	return __ractx.v3 < len(__ractx.v0.parts)
}
func (__ractx *_rafe5070a2Ctx) _rafe5070a2Step9() {
	__ractx.v4, __ractx.v5 = __ractx.v0.parts[__ractx.v3]
}
func (__ractx *_rafe5070a2Ctx) _rafe5070a2Cond11() bool {
	return !__ractx.v5
}
func (__ractx *_rafe5070a2Ctx) _rafe5070a2Then12() {
	panic(_rafe5070a2Loop{id: 1, breakLoop: false})
}
func (__ractx *_rafe5070a2Ctx) _rafe5070a2If10() {
	if __ractx._rafe5070a2Cond11() {
		__ractx._rafe5070a2Then12()
	}
}
func (__ractx *_rafe5070a2Ctx) _rafe5070a2Step13() {
	__ractx.v2 = append(__ractx.v2, ToolCall{ID: __ractx.v4.id,
		Name: __ractx.v4.name, Arguments: __ractx.v4.args.String()})
}
func (__ractx *_rafe5070a2Ctx) _rafe5070a2Loop8() {
	__ractx._rafe5070a2Step9()
	__ractx._rafe5070a2If10()
	__ractx._rafe5070a2Step13()
}
