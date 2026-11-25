package filesystem

import (
	"errors"
	"fmt"
	"sync"

	"reassay/bash"
	"reassay/hlc"
	"reassay/world"
)

type Manager struct {
	world *world.World
	chain *world.Chain
	mount bash.Mount

	rw sync.RWMutex

	Clock *hlc.Clock

	call sync.Mutex
	mu   sync.Mutex
	cond *sync.Cond

	next      uint64
	serving   uint64
	submitted uint64
	applied   uint64
}

func New(w *world.World, chain *world.Chain, mount bash.Mount) (*Manager, error) {
	if w == nil || chain == nil {
		return nil, errors.New("filesystem: world and chain are both required")
	}
	if !mount.Valid() {
		return nil, fmt.Errorf(
			"filesystem: invalid mount point (owner=%q project=%q): both names must be non-empty valid path segments (letters, digits, - and _; not . or ..)",
			mount.Owner, mount.Project)
	}
	if err := chain.Verify(); err != nil {
		return nil, fmt.Errorf("filesystem: chain verification failed, refusing to record: %w", err)
	}
	manager := &Manager{world: w, chain: chain, mount: mount}
	manager.cond = sync.NewCond(&manager.mu)
	return manager, nil
}
