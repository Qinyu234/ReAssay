package filesystem

import (
	"errors"
	"fmt"
	"reassay/bash"
	"reassay/hlc"
	"reassay/world"
	"sync"
)

type Manager struct {
	world     *world.World
	chain     *world.Chain
	mount     bash.Mount
	rw        sync.RWMutex
	Clock     *hlc.Clock
	call      sync.Mutex
	mu        sync.Mutex
	cond      *sync.Cond
	next      uint64
	serving   uint64
	submitted uint64
	applied   uint64
}

func New(w *world.World, chain *world.Chain, mount bash.Mount) (result1 *Manager, result2 error) {
	__ractx := &_ra7341f1a8Ctx{v0: w, v1: chain, v2: mount}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		_ra7341f1a8RecoverReturn(value)
	}()
	defer func() {
		_ra7341f1a8RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra7341f1a8Ctx struct {
	v0     *world.World
	v1     *world.Chain
	v2     bash.Mount
	t3     *Manager
	t4     error
	v5     error
	v6     *Manager
	defers []func()
}

func (__ractx *_ra7341f1a8Ctx) _ra7341f1a8Cond2() bool {
	return __ractx.v0 == nil || __ractx.v1 == nil
}
func (__ractx *_ra7341f1a8Ctx) _ra7341f1a8Then3() {
	{
		__ractx.t3, __ractx.t4 = nil, errors.New("filesystem: world and chain are both required")
		panic(_ra7341f1a8Return)
	}
}
func (__ractx *_ra7341f1a8Ctx) _ra7341f1a8If1() {
	if __ractx._ra7341f1a8Cond2() {
		__ractx._ra7341f1a8Then3()
	}
}
func (__ractx *_ra7341f1a8Ctx) _ra7341f1a8Cond5() bool {
	return !__ractx.v2.Valid()
}
func (__ractx *_ra7341f1a8Ctx) _ra7341f1a8Then6() {
	{
		__ractx.t3, __ractx.t4 = nil,
			fmt.Errorf("filesystem: invalid mount point (owner=%q project=%q): both "+
				"names must be non-empty valid path segments (letters, digits"+", - and _; not . or ..)",
				__ractx.v2.Owner, __ractx.v2.Project)
		panic(_ra7341f1a8Return)
	}
}
func (__ractx *_ra7341f1a8Ctx) _ra7341f1a8If4() {
	if __ractx._ra7341f1a8Cond5() {
		__ractx._ra7341f1a8Then6()
	}
}
func (__ractx *_ra7341f1a8Ctx) _ra7341f1a8Cond8() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra7341f1a8Ctx) _ra7341f1a8IfInit9() {
	__ractx.v5 = __ractx.v1.Verify()
}
func (__ractx *_ra7341f1a8Ctx) _ra7341f1a8Then10() {
	{
		__ractx.t3, __ractx.t4 = nil, fmt.Errorf("filesystem: chain verification failed, refusing to record: %w", __ractx.v5)
		panic(_ra7341f1a8Return)
	}
}
func (__ractx *_ra7341f1a8Ctx) _ra7341f1a8If7() {
	__ractx._ra7341f1a8IfInit9()
	if __ractx._ra7341f1a8Cond8() {
		__ractx._ra7341f1a8Then10()
	}
}
func (__ractx *_ra7341f1a8Ctx) _ra7341f1a8Step11() {
	__ractx.v6 = &Manager{world: __ractx.v0, chain: __ractx.v1, mount: __ractx.v2}
}
