package store

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/reassay/reassay/internal/cas"
)

// ErrBlobLoad reports a blob read failure.
var ErrBlobLoad = errors.New("store: load blob")

// ErrCASUnavailable reports a missing on-disk blob store directory.
var ErrCASUnavailable = errors.New("store: cas unavailable")

// OpenCASBlobStore opens <dataDir>/blobs for eh reconstruction reads.
func OpenCASBlobStore(dataDir string) (*cas.BlobStore, error) {
	if dataDir == "" {
		return nil, fmt.Errorf("%w: empty data directory", ErrCASUnavailable)
	}
	bs, err := cas.OpenBlobStore(filepath.Join(dataDir, "blobs"))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrCASUnavailable, err)
	}
	return bs, nil
}
