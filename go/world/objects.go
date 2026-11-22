package world

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/klauspost/compress/zstd"
)

const maxBlobRawBytes = 1 << 30

var zstdMagic = [4]byte{0x28, 0xb5, 0x2f, 0xfd}

type objectStore struct {
	root string
}

func openObjects(stateRoot string) *objectStore {
	return &objectStore{root: filepath.Join(stateRoot, "objects")}
}

var (
	zstdOnce sync.Once
	encoder  *zstd.Encoder
	decoder  *zstd.Decoder
	zstdErr  error
)

func blobEncoder() (*zstd.Encoder, error) {
	zstdOnce.Do(func() {
		encoder, zstdErr = zstd.NewWriter(nil, zstd.WithEncoderLevel(zstd.SpeedFastest))
		if zstdErr != nil {
			return
		}
		decoder, zstdErr = zstd.NewReader(nil,
			zstd.WithDecoderMaxMemory(maxBlobRawBytes),
			zstd.WithDecoderMaxWindow(maxBlobRawBytes))
	})
	return encoder, zstdErr
}

func blobDecoder() (*zstd.Decoder, error) {
	if _, err := blobEncoder(); err != nil {
		return nil, err
	}
	return decoder, nil
}

func (s *objectStore) put(raw []byte) (string, error) {
	digest := digestOf(raw)
	path := s.blobPath(digest)
	if _, err := os.Stat(path); err == nil {
		return digest, nil
	}

	stored := raw
	enc, err := blobEncoder()
	if err != nil {
		return "", err
	}
	compressed := enc.EncodeAll(raw, nil)
	if len(compressed) < len(raw) || hasZstdMagic(raw) {
		stored = compressed
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(dir, "blob-*")
	if err != nil {
		return "", err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(stored); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(tmpName, path); err != nil {
		if _, statErr := os.Stat(path); statErr == nil {
			return digest, nil
		}
		return "", err
	}
	return digest, nil
}

func (s *objectStore) get(digest string) ([]byte, bool, error) {
	if !isDigest(digest) {
		return nil, false, nil
	}
	data, err := os.ReadFile(s.blobPath(digest))
	if os.IsNotExist(err) {
		return nil, false, ErrNoBlob{Digest: digest}
	}
	if err != nil {
		return nil, false, err
	}

	if hasZstdMagic(data) {
		if raw, err := decodeBlob(data); err == nil && digestEqual(raw, digest) {
			return raw, true, nil
		}
		if digestEqual(data, digest) {
			return data, true, nil
		}
		return nil, false, ErrBlobCorrupt{Digest: digest}
	}
	if !digestEqual(data, digest) {
		return nil, false, ErrBlobCorrupt{Digest: digest}
	}
	return data, true, nil
}

func decodeBlob(data []byte) ([]byte, error) {
	var header zstd.Header
	if err := header.Decode(data); err != nil {
		return nil, err
	}
	if !header.HasFCS || header.FrameContentSize > maxBlobRawBytes {
		return nil, fmt.Errorf("zstd 帧大小不受限或超过 %d 字节", maxBlobRawBytes)
	}
	dec, err := blobDecoder()
	if err != nil {
		return nil, err
	}
	raw, err := dec.DecodeAll(data, nil)
	if err != nil {
		return nil, err
	}
	if uint64(len(raw)) > maxBlobRawBytes {
		return nil, fmt.Errorf("zstd 帧解压后超过 %d 字节", maxBlobRawBytes)
	}
	return raw, nil
}

func digestOf(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func digestEqual(raw []byte, digest string) bool {
	return strings.EqualFold(digestOf(raw), digest)
}

func hasZstdMagic(data []byte) bool {
	return len(data) >= len(zstdMagic) && data[0] == zstdMagic[0] &&
		data[1] == zstdMagic[1] && data[2] == zstdMagic[2] && data[3] == zstdMagic[3]
}

func isDigest(text string) bool {
	if len(text) != 64 {
		return false
	}
	for _, ch := range text {
		if !strings.ContainsRune("0123456789abcdefABCDEF", ch) {
			return false
		}
	}
	return true
}

func (s *objectStore) blobPath(digest string) string {
	return filepath.Join(s.root, "blobs", digest[:2], digest[2:])
}

type ErrNoBlob struct {
	Digest string
}

func (e ErrNoBlob) Error() string {
	return fmt.Sprintf("前像丢失：对象库里没有 %s", e.Digest)
}

type ErrBlobCorrupt struct {
	Digest string
}

func (e ErrBlobCorrupt) Error() string {
	return fmt.Sprintf("前像被篡改：%s 的内容与摘要不符", e.Digest)
}
