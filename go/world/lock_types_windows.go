package world

import (
	"path/filepath"
	"strings"
	"syscall"
)

const (
	genericRead      = 0x80000000
	genericWrite     = 0x40000000
	fileShareRead    = 0x00000001
	openAlways       = 4
	fileAttrNormal   = 0x80
	sharingViolation = syscall.Errno(32)
)

type fileLock struct {
	path string
	h    syscall.Handle
	held bool
}

func newFileLock(path string) *fileLock { return &fileLock{path: path} }

func lockKey(path string) string {
	return strings.ToLower(filepath.Clean(path))
}
