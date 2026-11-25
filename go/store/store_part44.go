package store

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"
)

func _ra43e7e2daRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra43e7e2daReturn {
		panic(value)
	}
}
func _ra43e7e2daRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra43e7e2daRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra43e7e2daRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra43e7e2daLoop)
	if !_ra43e7e2daLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra43e7e2daLoopMatches(signal _ra43e7e2daLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra43e7e2daAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra43e7e2daAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (s Summary) AvgTTFT() time.Duration {
	if s.Turns == 0 {
		return 0
	}
	return time.Duration(s.TTFTMs/s.Turns) * time.Millisecond
}
func (s Summary) AvgMs() time.Duration {
	if s.Turns == 0 {
		return 0
	}
	return time.Duration(s.Ms/s.Turns) * time.Millisecond
}
func NewID() string {
	var bytes [4]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 16)[:8]
	}
	return hex.EncodeToString(bytes[:])
}
func LastID(events []Event) string {
	for index := len(events) - 1; index >= 0; index-- {
		if events[index].ID != "" {
			return events[index].ID
		}
	}
	return ""
}
func Home() string {
	if dir := os.Getenv("REASSAY_HOME"); dir != "" {
		return dir
	}
	homeOnce.Do(func() {
		if home, err := os.UserHomeDir(); err == nil {
			dir := filepath.Join(home, ".reassay")
			if err := os.MkdirAll(dir, 0o755); err == nil {
				homeDir = dir
				return
			}
		}
		wd, err := os.Getwd()
		if err != nil {
			wd = "."
		}
		homeDir = filepath.Join(wd, ".reassay")
	})
	return homeDir
}

var (
	homeOnce sync.Once
	homeDir  string
)
