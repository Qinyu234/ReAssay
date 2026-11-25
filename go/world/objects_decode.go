package world

import (
	"fmt"

	"github.com/klauspost/compress/zstd"
)

func decodeBlob(data []byte) ([]byte, error) {
	var header zstd.Header
	if err := header.Decode(data); err != nil {
		return nil, err
	}
	if !header.HasFCS || header.FrameContentSize > maxBlobRawBytes {
		return nil, fmt.Errorf("zstd frame size is unbounded or exceeds %d bytes", maxBlobRawBytes)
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
		return nil, fmt.Errorf("zstd frame decompresses to more than %d bytes", maxBlobRawBytes)
	}
	return raw, nil
}
