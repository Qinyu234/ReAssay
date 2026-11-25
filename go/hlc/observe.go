package hlc

import "fmt"

func (c *Clock) Observe(remote Stamp) (Stamp, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	pt := c.now().UnixMilli()
	if c.maxRemoteAhead >= 0 && remote.Wall > pt {
		if ahead := remote.Wall - pt; ahead > c.maxRemoteAhead {
			return Stamp{}, fmt.Errorf("%w: remote wall %d is %dms ahead of local physical time %d, limit %dms",
				ErrRemoteAhead, remote.Wall, ahead, pt, c.maxRemoteAhead)
		}
	}

	newWall := c.wall
	if remote.Wall > newWall {
		newWall = remote.Wall
	}
	if pt > newWall {
		newWall = pt
	}

	var next uint64
	switch {
	case newWall == c.wall && newWall == remote.Wall:
		next = uint64(max(c.counter, remote.Counter)) + 1
	case newWall == c.wall:
		next = uint64(c.counter) + 1
	case newWall == remote.Wall:
		next = uint64(remote.Counter) + 1
	default:
		next = 0
	}
	return c.advanceLocked(newWall, next), nil
}
