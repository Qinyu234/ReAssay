package world

import (
	"sync"

	"github.com/klauspost/compress/zstd"
)

var zstdMagic = [4]byte{0x28, 0xb5, 0x2f, 0xfd}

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
