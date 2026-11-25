package hlc

import (
	"errors"
	"sync"
	"time"
)

const (
	wallDigits    = 13
	counterDigits = 10
	maxCounter    = 4_294_967_295

	DefaultMaxRemoteAhead = 5 * time.Minute
)

type Options struct {
	MaxRemoteAhead time.Duration
}

var ErrRemoteAhead = errors.New("hlc: remote wall is too far ahead of local physical time")

type Clock struct {
	mu      sync.Mutex
	node    string
	path    string
	wall    int64
	counter uint32
	started bool
	now     func() time.Time

	maxRemoteAhead int64
}

type diskState struct {
	Wall    int64  `json:"wall"`
	Counter uint32 `json:"counter"`
	Node    string `json:"node"`
}
