package executor

import (
	"errors"
	"fmt"
	"time"

	"reassay/filesystem"
	"reassay/hlc"
	"reassay/kernel"
	"reassay/perm"
)

func Open(cfg Config) (*Executor, error) {
	if cfg.Root == "" {
		return nil, errors.New("executor: world root is required")
	}
	k, err := kernel.Open(cfg.Root)
	if err != nil {
		return nil, fmt.Errorf("executor: open kernel: %w", err)
	}
	mount, err := resolveMount(cfg.Owner, cfg.Project, cfg.Root)
	if err != nil {
		return nil, fmt.Errorf("executor: %w", err)
	}
	manager, err := filesystem.New(k.World(), k.Chain(), mount)
	if err != nil {
		return nil, fmt.Errorf("executor: cannot start FS manager: %w", err)
	}
	clock, err := hlc.Open(k.World().State())
	if err != nil {
		return nil, fmt.Errorf("executor: cannot open logical clock: %w", err)
	}
	manager.Clock = clock
	now := cfg.Now
	if now == nil {
		now = time.Now
	}
	e := &Executor{
		world: k.World(), chain: k.Chain(), fs: manager, clock: clock,
		now: now, allowIrreversible: cfg.AllowIrreversible,
	}
	if cfg.Capability != nil {
		capability := *cfg.Capability
		e.capability = &capability
	}
	return e, nil
}
