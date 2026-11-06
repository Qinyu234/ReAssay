package main

import (
	"errors"
	"fmt"
)

type Stub struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
	Why    string `json:"why"`
}

var Stubs = []Stub{
	{
		ID:     "H5",
		Name:   "secrets are unreadable",
		Status: "stub",
		Why:    "no secret band is configured and the read path has no denial range; tool return values are not checked before being recorded",
	},
	{
		ID:     "H6",
		Name:   "the kernel cannot be rewritten",
		Status: "stub",
		Why:    "default-deny, CAS and the append-only journal are implemented, but nothing proves there is no bypass path",
	},
}

func H5Redact(body []byte) ([]byte, error) {
	_ = body
	return nil, fmt.Errorf("%w: H5 secret band is a declared stub", ErrUnsupported)
}

var ErrStub = errors.New("declared_stub")
