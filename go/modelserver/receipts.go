package modelserver

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type beginOutcome struct {
	replay  *Receipt
	leader  bool
	pending *flight
}

func (s *Server) begin(sessionID, id, digest string) (beginOutcome, error) {
	key := receiptKey(sessionID, id)
	if outcome, ok := pendingOutcome(s.flights, key); ok {
		return outcome, nil
	}
	return s.beginFromReceipt(key, sessionID, id, digest)
}

func pendingOutcome(registry *flightRegistry, key string) (beginOutcome, bool) {
	pending, ok := registry.pending(key)
	if !ok {
		return beginOutcome{}, false
	}
	return beginOutcome{pending: pending}, true
}

func (s *Server) beginFromReceipt(key, sessionID, id, digest string) (beginOutcome, error) {
	replay, err := s.matchingReceipt(sessionID, id, digest)
	if err != nil || replay != nil {
		return beginOutcome{replay: replay}, err
	}
	pending, leader := s.flights.start(key)
	return beginOutcome{leader: leader, pending: pending}, nil
}

func (s *Server) matchingReceipt(sessionID, id, digest string) (*Receipt, error) {
	receipt, found, err := s.loadReceipt(sessionID, id)
	if err != nil || !found {
		return nil, err
	}
	if receipt.Digest != digest {
		return nil, fail(errConflict, "request id %s is already used for different content", id)
	}
	return receipt, nil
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

func (s *Server) saveEncodedReceipt(receipt *Receipt, raw []byte) error {
	path := s.receiptPath(receipt.SessionID, receipt.ID)
	name, err := writeReceiptTemp(path, raw)
	if err != nil {
		return err
	}
	return installReceipt(name, path)
}

func writeReceiptTemp(path string, raw []byte) (string, error) {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".receipt-*.tmp")
	if err != nil {
		return "", wrapFail(errInternal, err, "failed to create request receipt")
	}
	if err := prepareReceiptFile(tmp, raw); err != nil {
		_ = os.Remove(tmp.Name())
		return "", err
	}
	return tmp.Name(), nil
}

func prepareReceiptFile(tmp *os.File, raw []byte) error {
	if err := writeAndSync(tmp, raw); err != nil {
		return err
	}
	return closeAndChmod(tmp)
}

func writeAndSync(tmp *os.File, raw []byte) error {
	if _, err := tmp.Write(raw); err != nil {
		return wrapFail(errInternal, err, "failed to write request receipt")
	}
	if err := tmp.Sync(); err != nil {
		return wrapFail(errInternal, err, "failed to sync request receipt")
	}
	return nil
}

func closeAndChmod(tmp *os.File) error {
	if err := tmp.Close(); err != nil {
		return wrapFail(errInternal, err, "failed to close request receipt")
	}
	if err := os.Chmod(tmp.Name(), 0o600); err != nil {
		return wrapFail(errInternal, err, "failed to secure request receipt")
	}
	return nil
}

func installReceipt(name, path string) error {
	if err := os.Rename(name, path); err != nil {
		_ = os.Remove(name)
		return wrapFail(errInternal, err, "failed to install request receipt: "+err.Error())
	}
	return nil
}
