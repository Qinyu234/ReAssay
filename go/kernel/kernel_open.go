package kernel

import (
	"fmt"

	"reassay/hlc"
	"reassay/world"
)

func Open(root string) (*K, error) {
	w, err := world.Open(root)
	if err != nil {
		return nil, fmt.Errorf("kernel: cannot open world: %w", err)
	}
	state := w.State()
	chain, err := world.OpenChain(state)
	if err != nil {
		return nil, fmt.Errorf("kernel: cannot open chain: %w", err)
	}
	if err := chain.Verify(); err != nil {
		return nil, fmt.Errorf("kernel: chain verification failed, refusing to record: %w", err)
	}
	clock, err := hlc.Open(state)
	if err != nil {
		return nil, fmt.Errorf("kernel: clock: %w", err)
	}

	return &K{
		world: w,
		chain: chain,
		clock: clock,
	}, nil
}
