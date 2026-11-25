package scheduler

import (
	"context"
	"sync/atomic"
)

type reassayLitc07b319aCapture struct {
	v0 *_ra286bad8aCtx
	v1 string
	v2 context.Context
}

func (c *reassayLitc07b319aCapture) reassayLitc07b319a(ctx context.Context) (any, error) {
	if atomic.AddInt32(&c.v0.v1, 1) == 2 {
		close(c.v0.v2)
	}
	select {
	case <-c.v0.v2:
		return c.v1, nil
	case <-c.v2.Done():
		return nil, c.v2.Err()
	}
}
