package modelserver

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

var _ra3002e2a2Return = &struct{}{}

type _ra3002e2a2Loop struct {
	id        int
	breakLoop bool
}

func _ra3002e2a2RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra3002e2a2RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra3002e2a2Return {
		panic(value)
	}
}
func _ra3002e2a2RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra3002e2a2RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra3002e2a2RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra3002e2a2Loop)
	if !_ra3002e2a2LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra3002e2a2LoopMatches(signal _ra3002e2a2Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra3002e2a2All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra3002e2a2Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func receiptKey(sessionID, id string) string {
	sum := sha256.Sum256([]byte(sessionID + "\x00" + id))
	return hex.EncodeToString(sum[:])
}
func (s *Server) receiptPath(sessionID, id string) string {
	return filepath.Join(s.root, "requests", receiptKey(sessionID, id)+".json")
}
func (s *Server) loadReceipt(sessionID, id string) (*Receipt, bool, error) {
	raw, found, err := readReceiptFile(s.receiptPath(sessionID, id))
	if err != nil || !found {
		return nil, found, err
	}
	receipt, err := decodeReceipt(raw, id)
	return receipt, true, err
}
func readReceiptFile(path string) ([]byte, bool, error) {
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, wrapFail(errInternal, err, "failed to read request receipt")
	}
	return raw, true, nil
}
func decodeReceipt(raw []byte, id string) (*Receipt, error) {
	var receipt Receipt
	if err := json.Unmarshal(raw, &receipt); err != nil {
		return nil, wrapFail(errInternal, err, fmt.Sprintf("corrupt receipt for request %s", id))
	}
	return &receipt, nil
}
func (s *Server) saveReceipt(receipt *Receipt) error {
	raw, err := json.Marshal(receipt)
	if err != nil {
		return wrapFail(errInternal, err, "failed to serialize request receipt")
	}
	return s.saveEncodedReceipt(receipt, raw)
}
