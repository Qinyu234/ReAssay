package clock

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"
)

var ErrSaturated = errors.New("HLC saturated")

type Timestamp struct {
	WallMS  int64  `json:"wall_ms"`
	Counter uint64 `json:"counter"`
	Node    string `json:"node"`
}

func (t *Timestamp) UnmarshalJSON(data []byte) error {
	var raw struct {
		WallMS  *int64  `json:"wall_ms"`
		Counter *uint64 `json:"counter"`
		Node    *string `json:"node"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("clock: invalid timestamp: %w", err)
	}
	if raw.WallMS == nil || raw.Counter == nil || raw.Node == nil {
		return errors.New("clock: wall_ms, counter, and node are required")
	}
	value := Timestamp{WallMS: *raw.WallMS, Counter: *raw.Counter, Node: *raw.Node}
	if err := value.Validate(); err != nil {
		return err
	}
	*t = value
	return nil
}

func (t Timestamp) Validate() error {
	if t.WallMS < 0 {
		return errors.New("clock: wall_ms must not be negative")
	}
	if t.WallMS == math.MaxInt64 && t.Counter == math.MaxUint64 {
		return ErrSaturated
	}
	if len(t.Node) == 0 || len(t.Node) > 64 || strings.TrimSpace(t.Node) != t.Node {
		return errors.New("clock: invalid node identity")
	}
	return nil
}

func (t Timestamp) After(other Timestamp) bool {
	if t.WallMS != other.WallMS {
		return t.WallMS > other.WallMS
	}
	if t.Counter != other.Counter {
		return t.Counter > other.Counter
	}
	return t.Node > other.Node
}

func (t Timestamp) Before(other Timestamp) bool {
	return other.After(t)
}

func (t Timestamp) String() string {
	return fmt.Sprintf("%d:%d:%s", t.WallMS, t.Counter, t.Node)
}

type Clock struct {
	mu      sync.Mutex
	wallMS  int64
	counter uint64
	nodeID  string
	err     error
}

func New(nodeID string) (*Clock, error) {
	if len(nodeID) == 0 || len(nodeID) > 64 || strings.TrimSpace(nodeID) != nodeID {
		return nil, errors.New("clock: invalid node identity")
	}
	return &Clock{nodeID: nodeID}, nil
}

func (c *Clock) Now() Timestamp {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.err != nil {
		return Timestamp{}
	}
	physical := time.Now().UnixMilli()
	if physical > c.wallMS {
		c.wallMS = physical
		c.counter = 0
	} else if c.counter == math.MaxUint64 {
		if c.wallMS == math.MaxInt64 {
			c.err = ErrSaturated
			return Timestamp{}
		}
		c.wallMS++
		c.counter = 0
	} else {
		c.counter++
	}
	return Timestamp{WallMS: c.wallMS, Counter: c.counter, Node: c.nodeID}
}

func (c *Clock) Observe(t Timestamp) error {
	if err := t.Validate(); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.err != nil {
		return c.err
	}
	if t.After(Timestamp{WallMS: c.wallMS, Counter: c.counter, Node: c.nodeID}) {
		c.wallMS = t.WallMS
		c.counter = t.Counter
	}
	return nil
}

func (c *Clock) Err() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.err
}
