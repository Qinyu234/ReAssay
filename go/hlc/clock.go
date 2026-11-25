package hlc

import (
	"errors"
	"fmt"
)

func (c *Clock) Now() Stamp {
	c.mu.Lock()
	defer c.mu.Unlock()

	pt := c.now().UnixMilli()
	var next uint64
	if pt > c.wall {
		c.wall = pt
		next = 0
	} else {
		next = uint64(c.counter) + 1
	}
	return c.advanceLocked(c.wall, next)
}

func (c *Clock) Last() Stamp {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.started {
		return Stamp{}
	}
	return Stamp{Wall: c.wall, Counter: c.counter, Node: c.node}
}

func (c *Clock) advanceLocked(wall int64, counter uint64) Stamp {
	if counter > maxCounter {
		wall++
		counter = 0
	}
	c.wall = wall
	c.counter = uint32(counter)
	c.started = true
	return Stamp{Wall: c.wall, Counter: c.counter, Node: c.node}
}
