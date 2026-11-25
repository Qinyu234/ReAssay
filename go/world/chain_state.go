package world

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strconv"
	"sync"
	"time"
)

const (
	KindUndo         = "undo"
	writeLockTimeout = 5 * time.Second
)

var chainLocks sync.Map

var ErrLegacyChain = errors.New("chain contains a legacy record without a hash")

func NewGroup() string {
	var bytes [4]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return "g" + strconv.FormatInt(time.Now().UnixNano(), 36)
	}
	return "g" + hex.EncodeToString(bytes[:])
}
