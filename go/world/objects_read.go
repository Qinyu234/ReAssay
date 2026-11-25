package world

import "os"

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
