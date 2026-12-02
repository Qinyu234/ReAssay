package store

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/reassay/reassay/internal/cas"
)

var ErrBlobLoad = errors.New("store: load blob")

var ErrCASUnavailable = errors.New("store: cas unavailable")

func OpenCASBlobStore(dataDir string) (*cas.BlobStore, error) {
	if dataDir == "" {
		return nil, fmt.Errorf("%w: empty data directory", ErrCASUnavailable)
	}
	bs, err := cas.OpenBlobStore(filepath.Join(dataDir, "blobs"))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrCASUnavailable, err)
	}
	return bs, nil
}
