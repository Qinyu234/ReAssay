package world

import "fmt"

type ErrNoBlob struct {
	Digest string
}

func (e ErrNoBlob) Error() string {
	return fmt.Sprintf("pre-image missing: the object store has no %s", e.Digest)
}

type ErrBlobCorrupt struct {
	Digest string
}

func (e ErrBlobCorrupt) Error() string {
	return fmt.Sprintf("pre-image tampered: the content of %s does not match its digest", e.Digest)
}
