package modelserver

import "reassay/store"

func summarizeSession(session *store.Session) SessionSummary {
	return SessionSummary{ID: session.ID(), Project: session.Header.Project,
		Cwd: session.Header.Cwd, Provider: session.Header.Provider,
		Model: session.Header.Model, CreatedAt: session.Header.CreatedAt,
		Events: len(session.Events), Killed: session.Killed()}
}
func viewSession(session *store.Session) SessionView {
	records := make([]SessionEvent, 0, len(session.Events))
	for _, event := range session.Events {
		records = append(records, fromStoreEvent(event))
	}
	return SessionView{SessionSummary: summarizeSession(session), Records: records}
}
func fromStoreEvent(event store.Event) (result1 SessionEvent) {
	__ractx := &_rac566af72Ctx{v0: event}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_rac566af72RecoverReturn(value)
	}()
	defer func() {
		_rac566af72RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rac566af72Ctx struct {
	v0     store.Event
	t1     SessionEvent
	v2     SessionEvent
	v3     store.ToolCall
	defers []func()
	t5     []store.ToolCall
}

func (__ractx *_rac566af72Ctx) _rac566af72Step1() {
	__ractx.v2 = SessionEvent{ID: __ractx.v0.ID, Type: __ractx.v0.Type,
		Dir: __ractx.v0.Dir, Role: __ractx.v0.Role, Content: __ractx.v0.Content,
		ToolCallID: __ractx.v0.ToolCallID, FsSeq: __ractx.v0.FsSeq,
		FsGroup: __ractx.v0.FsGroup, ContextDigest: __ractx.v0.ContextDigest,
		PrefixDigest: __ractx.v0.PrefixDigest, UserID: __ractx.v0.UserID,
		BaseSeq: __ractx.v0.BaseSeq, RequestDigest: __ractx.v0.RequestDigest}
}
func (__ractx *_rac566af72Ctx) _rac566af72RangeValue3() {
	__ractx.t5 = __ractx.v0.ToolCalls
}
func (__ractx *_rac566af72Ctx) _rac566af72Step5() {
	__ractx.v2.ToolCalls = append(__ractx.v2.ToolCalls,
		ToolCall{ID: __ractx.v3.ID, Name: __ractx.v3.Name, Arguments: __ractx.v3.Arguments})
}
func (__ractx *_rac566af72Ctx) _rac566af72Loop4() {
	__ractx._rac566af72Step5()
}
func (__ractx *_rac566af72Ctx) _rac566af72Range2() {
	__ractx._rac566af72RangeValue3()
	for _, __ractx.v3 = range __ractx.t5 {
		if _rac566af72RunLoop(1, func() {
			__ractx._rac566af72Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_rac566af72Ctx) _rac566af72Cond7() bool {
	return __ractx.v0.Read != nil
}
func (__ractx *_rac566af72Ctx) _rac566af72Step9() {
	__ractx.v2.Read = &ReadReceipt{Path: __ractx.v0.Read.Path,
		Digest: __ractx.v0.Read.Digest, Bytes: __ractx.v0.Read.Bytes,
		Lines: __ractx.v0.Read.Lines, Offset: __ractx.v0.Read.Offset,
		Limit: __ractx.v0.Read.Limit, Via: __ractx.v0.Read.Via, Call: __ractx.v0.Read.Call, Dir: __ractx.v0.Read.Dir}
}
func (__ractx *_rac566af72Ctx) _rac566af72Then8() {
	__ractx._rac566af72Step9()
}
func (__ractx *_rac566af72Ctx) _rac566af72If6() {
	if __ractx._rac566af72Cond7() {
		__ractx._rac566af72Then8()
	}
}
func (__ractx *_rac566af72Ctx) _rac566af72Cond11() bool {
	return _raAny(func() bool {
		return __ractx.v0.Input != 0
	}, func() bool {
		return __ractx.v0.Output != 0
	}, func() bool {
		return __ractx.v0.Cached != 0
	}, func() bool {
		return __ractx.v0.CacheWrite != 0
	}, func() bool {
		return __ractx.v0.Reasoning != 0
	})
}
func (__ractx *_rac566af72Ctx) _rac566af72Step13() {
	__ractx.v2.Usage = &Usage{Input: __ractx.v0.Input,
		Output: __ractx.v0.Output, CacheRead: __ractx.v0.Cached,
		CacheWrite: __ractx.v0.CacheWrite, Reasoning: __ractx.v0.Reasoning}
}
func (__ractx *_rac566af72Ctx) _rac566af72Then12() {
	__ractx._rac566af72Step13()
}
