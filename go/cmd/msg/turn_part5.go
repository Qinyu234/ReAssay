package main

import (
	"fmt"
	"os"
	"reassay/agent"
	"reassay/llm"
	"reassay/store"
	"strings"
	"time"
)

func _raecdeaefbLoopMatches(signal _raecdeaefbLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raecdeaefbAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raecdeaefbAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func printToolCall(results map[string]agent.Result) func(llm.ToolCall, agent.Result) {
	return func(call llm.ToolCall, res agent.Result) {
		results[call.ID] = res
		if call.Name == "todo" {
			fmt.Fprintf(os.Stderr, "\n  ⟩ todo\n    %s\n%s\n", atomNote(res), strings.TrimRight(res.Output, "\n"))
			return
		}
		fmt.Fprintf(os.Stderr, "\n  ⟩ %s %s\n    %s\n", call.Name, firstLine(call.Arguments), atomNote(res))
	}
}

type logTurnArgs struct {
	session    *store.Session
	history    []store.Event
	messages   []store.Event
	text       string
	resp       *llm.Response
	transcript []llm.Message
	fsResults  map[string]agent.Result
	elapsed    time.Duration
	err        error
	raw        bool
}

func logTurn(args logTurnArgs) (result1 error) {
	__ractx := &_ra5711ae89Ctx{v0: args.session, v1: args.history,
		v2: args.messages, v3: args.text, v4: args.resp, v5: args.transcript,
		v6: args.fsResults, v7: args.elapsed, v8: args.err, v9: args.raw}
	defer func() {
		value := recover()
		result1 = __ractx.t10
		_ra5711ae89RecoverReturn(value)
	}()
	defer func() {
		_ra5711ae89RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra5711ae89Ctx struct {
	v0     *store.Session
	v1     []store.Event
	v2     []store.Event
	v3     string
	v4     *llm.Response
	v5     []llm.Message
	v6     map[string]agent.Result
	v7     time.Duration
	v8     error
	v9     bool
	t10    error
	v11    []llm.Message
	v12    []store.Event
	v13    error
	v14    error
	defers []func()
}

func (__ractx *_ra5711ae89Ctx) _ra5711ae89Step1() {
	__ractx.v11 = __ractx.v5
}
func (__ractx *_ra5711ae89Ctx) _ra5711ae89Cond3() bool {
	return len(__ractx.v11) > len(__ractx.v2)
}
func (__ractx *_ra5711ae89Ctx) _ra5711ae89Step5() {
	__ractx.v11 = __ractx.v11[len(__ractx.v2):]
}
func (__ractx *_ra5711ae89Ctx) _ra5711ae89Then4() {
	__ractx._ra5711ae89Step5()
}
func (__ractx *_ra5711ae89Ctx) _ra5711ae89If2() {
	if __ractx._ra5711ae89Cond3() {
		__ractx._ra5711ae89Then4()
	}
}
func (__ractx *_ra5711ae89Ctx) _ra5711ae89Cond7() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra5711ae89Ctx) _ra5711ae89Cond10() bool {
	return len(__ractx.v11) > 0
}
