package modelserver

import (
	"os"
	"path/filepath"
)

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
