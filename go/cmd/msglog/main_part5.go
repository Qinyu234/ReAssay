package main

import (
	"fmt"
	"reassay/store"
)

func (__ractx *_rabb025cf6Ctx) execute() {
	__ractx._rabb025cf6Step1()
	__ractx._rabb025cf6If2()
	__ractx._rabb025cf6Range6()
	{
		__ractx.t2 = nil
		panic(_rabb025cf6Return)
	}
}

var _rabb025cf6Return = &struct{}{}

type _rabb025cf6Loop struct {
	id        int
	breakLoop bool
}

func _rabb025cf6RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rabb025cf6RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rabb025cf6Return {
		panic(value)
	}
}
func _rabb025cf6RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rabb025cf6RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rabb025cf6RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rabb025cf6Loop)
	if !_rabb025cf6LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rabb025cf6LoopMatches(signal _rabb025cf6Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rabb025cf6All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rabb025cf6Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func list(sessions []*store.Session) {
	sums := make([]store.Summary, 0, len(sessions))
	for _, session := range sessions {
		sums = append(sums, store.Summarize(session))
	}
	fmt.Printf("%-8s %-34s %-22s %5s %8s %8s %7s %8s %8s\n",
		"session", "provider/model", "project", "turns", "input", "cached", "output", "TTFT", "total")
	var totalIn, totalCached, totalOut, turns int
	for _, s := range sums {
		fmt.Printf("%-8s %-34s %-22s %5d %8d %8d %7d %8s %8s\n",
			s.Session, s.Provider+"/"+s.Model, workspaceLabel(s.Cwd),
			s.Turns, s.Input, s.Cached, s.Output, dur(s.AvgTTFT()), dur(s.AvgMs()))
		totalIn += s.Input
		totalCached += s.Cached
		totalOut += s.Output
		turns += s.Turns
	}
	fmt.Printf("\n%d sessions, %d turns, input %d uncached + %d cached (%.0f%"+"% hit rate), output %d\n",
		len(sums), turns, totalIn, totalCached, pct(totalCached, totalIn+totalCached), totalOut)
}
func show(session *store.Session) {
	__ractx := &_ra245246c7Ctx{v0: session}
	defer func() {
		value := recover()
		_ra245246c7RecoverReturn(value)
	}()
	defer func() {
		_ra245246c7RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
