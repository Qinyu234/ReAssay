package agent

import (
	"context"
	"testing"
)

type fakeToolbox struct {
	calls   []string
	callIDs []string
}

func (f *fakeToolbox) Read(_ context.Context, path string, _, _ int) Result {
	f.calls = append(f.calls, "read:"+path)
	return Result{Output: "read " + path}
}
func (f *fakeToolbox) Write(_ context.Context, call, path, content string) Result {
	f.calls = append(f.calls, "write:"+path)
	f.callIDs = append(f.callIDs, call)
	return Result{Output: "wrote " + path + " " + content}
}
func (f *fakeToolbox) Edit(_ context.Context, call, path, old, new string) Result {
	f.calls = append(f.calls, "edit:"+path)
	f.callIDs = append(f.callIDs, call)
	return Result{Output: "edited " + path}
}
func (f *fakeToolbox) Todo(_ context.Context, items []TodoItem) Result {
	f.calls = append(f.calls, "todo")
	return Result{Output: "list"}
}
func TestTodoNormalizesStatusAliases(t *testing.T) {
	__ractx := &_rabaa73e74Ctx{v0: t}
	defer func() {
		value := recover()
		_rabaa73e74RecoverReturn(value)
	}()
	defer func() {
		_rabaa73e74RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rabaa73e74Ctx struct {
	v0     *testing.T
	v1     Files
	v2     Result
	v3     []string
	v4     int
	v5     string
	v6     Result
	defers []func()
	t8     []string
}

func (__ractx *_rabaa73e74Ctx) _rabaa73e74Step1() {
	__ractx.v1 = Files{}
}
func (__ractx *_rabaa73e74Ctx) _rabaa73e74Step2() {
	__ractx.v2 = __ractx.v1.Todo(context.Background(),
		[]TodoItem{{Content: "a", Status: "completed"}, {Content: "b",
			Status: "in-progress"}, {Content: "c", Status: "TODO"}, {Content: "d", Status: "finished"}})
}
func (__ractx *_rabaa73e74Ctx) _rabaa73e74Cond4() bool {
	return __ractx.v2.ExitCode != 0
}
func (__ractx *_rabaa73e74Ctx) _rabaa73e74Step6() {
	__ractx.v0.Fatalf("rejected aliases: %s", __ractx.v2.Output)
}
func (__ractx *_rabaa73e74Ctx) _rabaa73e74Then5() {
	__ractx._rabaa73e74Step6()
}
func (__ractx *_rabaa73e74Ctx) _rabaa73e74If3() {
	if __ractx._rabaa73e74Cond4() {
		__ractx._rabaa73e74Then5()
	}
}
func (__ractx *_rabaa73e74Ctx) _rabaa73e74Step7() {
	__ractx.v3 = []string{"done", "in_progress", "pending", "done"}
}
func (__ractx *_rabaa73e74Ctx) _rabaa73e74RangeValue9() {
	__ractx.t8 = __ractx.v3
}
func (__ractx *_rabaa73e74Ctx) _rabaa73e74Cond12() bool {
	return __ractx.v2.Todo[__ractx.v4].Status != __ractx.v5
}
func (__ractx *_rabaa73e74Ctx) _rabaa73e74Step14() {
	__ractx.v0.Errorf("item %d status = %q, want %q", __ractx.v4, __ractx.v2.Todo[__ractx.v4].Status, __ractx.v5)
}
func (__ractx *_rabaa73e74Ctx) _rabaa73e74Then13() {
	__ractx._rabaa73e74Step14()
}
