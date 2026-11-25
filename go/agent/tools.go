package agent

import (
	"context"
	"reassay/filesystem"
	"reassay/store"
	"strings"
)

type TodoItem = store.TodoItem

const maxTodoItems = 50

type Toolbox interface {
	Read(ctx context.Context, path string, offset, limit int) Result
	Write(ctx context.Context, call, path, content string) Result
	Edit(ctx context.Context, call, path, old, new string) Result
	Todo(ctx context.Context, items []TodoItem) Result
}
type Files struct{ Manager *filesystem.Manager }

func (f Files) Read(_ context.Context, path string, offset, limit int) Result {
	return fromReply(f.Manager.Read(path, offset, limit))
}
func (f Files) Write(ctx context.Context, call, path, content string) Result {
	return fromReply(f.Manager.Write(ctx, path, content, call))
}
func (f Files) Edit(ctx context.Context, call, path, old, new string) Result {
	return fromReply(f.Manager.Edit(ctx, path, old, new, call))
}
func fromReply(reply filesystem.Reply) (result1 Result) {
	__ractx := &_ra48d1a8c8Ctx{v0: reply}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra48d1a8c8RecoverReturn(value)
	}()
	defer func() {
		_ra48d1a8c8RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra48d1a8c8Ctx struct {
	v0     filesystem.Reply
	t1     Result
	v2     Result
	defers []func()
}

func (__ractx *_ra48d1a8c8Ctx) _ra48d1a8c8Step1() {
	__ractx.v2 = Result{Output: __ractx.v0.Output,
		ExitCode: __ractx.v0.Exit, Wall: __ractx.v0.Wall,
		Seq: __ractx.v0.Seq, Changed: __ractx.v0.Changed,
		Group: __ractx.v0.Group, Atoms: __ractx.v0.Atoms, Cwd: __ractx.v0.Cwd, Reads: __ractx.v0.Reads}
}
func (__ractx *_ra48d1a8c8Ctx) _ra48d1a8c8Cond3() bool {
	return __ractx.v0.Err != nil
}
func (__ractx *_ra48d1a8c8Ctx) _ra48d1a8c8Cond6() bool {
	return __ractx.v2.Output != "" && !strings.HasSuffix(__ractx.v2.Output, "\n")
}
func (__ractx *_ra48d1a8c8Ctx) _ra48d1a8c8Step8() {
	__ractx.v2.Output += "\n"
}
func (__ractx *_ra48d1a8c8Ctx) _ra48d1a8c8Then7() {
	__ractx._ra48d1a8c8Step8()
}
func (__ractx *_ra48d1a8c8Ctx) _ra48d1a8c8If5() {
	if __ractx._ra48d1a8c8Cond6() {
		__ractx._ra48d1a8c8Then7()
	}
}
func (__ractx *_ra48d1a8c8Ctx) _ra48d1a8c8Step9() {
	__ractx.v2.Output += __ractx.v0.Err.Error()
}
func (__ractx *_ra48d1a8c8Ctx) _ra48d1a8c8Then4() {
	__ractx._ra48d1a8c8If5()
	__ractx._ra48d1a8c8Step9()
}
func (__ractx *_ra48d1a8c8Ctx) _ra48d1a8c8If2() {
	if __ractx._ra48d1a8c8Cond3() {
		__ractx._ra48d1a8c8Then4()
	}
}
func (__ractx *_ra48d1a8c8Ctx) execute() {
	__ractx._ra48d1a8c8Step1()
	__ractx._ra48d1a8c8If2()
	{
		__ractx.t1 = __ractx.v2
		panic(_ra48d1a8c8Return)
	}
}

var _ra48d1a8c8Return = &struct{}{}
