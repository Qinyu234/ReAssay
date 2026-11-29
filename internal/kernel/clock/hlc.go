package clock

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sync"
	"time"
)

const maxNodeIDBytes = 64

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
	*t = Timestamp{WallMS: *raw.WallMS, Counter: *raw.Counter, Node: *raw.Node}
	return t.Validate()
}

func (t Timestamp) Validate() error {
	if t.WallMS < 0 {
		return errors.New("clock: wall_ms must not be negative")
	}
	if t.WallMS == math.MaxInt64 && t.Counter == math.MaxUint64 {
		return fmt.Errorf("clock: unadvanceable timestamp: %w", ErrSaturated)
	}
	return validateNodeID(t.Node)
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
	if err := validateNodeID(nodeID); err != nil {
		return nil, err
	}
	return &Clock{nodeID: nodeID}, nil
}

func (c *Clock) Now() Timestamp {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.err != nil {
		return Timestamp{}
	}

	if c.wallMS == math.MaxInt64 {
		c.err = ErrSaturated
		return Timestamp{}
	}

	physical := time.Now().UnixMilli()
	switch {
	case physical > c.wallMS:
		c.wallMS = physical
		c.counter = 0
	case c.counter == math.MaxUint64:
		c.wallMS++
		c.counter = 0
	default:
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
	if t.WallMS > c.wallMS || (t.WallMS == c.wallMS && t.Counter > c.counter) {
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

func validateNodeID(nodeID string) error {
	if nodeID == "" {
		return errors.New("clock: node ID must not be empty")
	}
	if len(nodeID) > maxNodeIDBytes {
		return fmt.Errorf("clock: node ID exceeds %d bytes", maxNodeIDBytes)
	}
	for i := 0; i < len(nodeID); i++ {
		c := nodeID[i]
		if !isASCIILetterOrDigit(c) && c != '-' && c != '_' && c != '.' && c != ':' {
			return fmt.Errorf("clock: node ID contains invalid character %q", c)
		}
	}
	if !isASCIILetterOrDigit(nodeID[0]) {
		return errors.New("clock: node ID must start with an ASCII letter or digit")
	}
	return nil
}

func isASCIILetterOrDigit(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}
