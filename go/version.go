package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

// What this binary is, answered by two things that cannot be faked by editing a
// constant: when it was linked (an HLC stamp off its own mtime) and what it is (a
// hash of its own bytes). A version string on its own is a claim; the hash is
// checkable against the file the operator is actually running.
//
// The HLC stamp is the same encoding message ids use, so a version line and a
// journal line are comparable as text. Regression, restarts and a copied binary
// all show up as a different or identical stamp, which is exactly the question
// "is this the build I think it is".

const (
	Product        = "reassay"
	ProductVersion = "0.8.0-pre"
)

// buildStamp is the HLC stamp of the binary's link time. A Go build leaves no
// timestamp behind unless one is passed in, and -buildvcs is off on this machine,
// so the file's own mtime is the honest source: it is when the linker wrote it.
func buildStamp() string {
	exe, err := os.Executable()
	if err != nil {
		return FormatHLC(time.Now().UnixNano(), 0)
	}
	info, err := os.Stat(exe)
	if err != nil {
		return FormatHLC(time.Now().UnixNano(), 0)
	}
	return FormatHLC(info.ModTime().UnixNano(), 0)
}

// binaryHash is the sha256 of the running executable, computed once and only on
// demand: reading the whole binary is cheap but not free, and a health check should
// not pay for it.
var binaryHash = sync.OnceValue(func() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	file, err := os.Open(exe)
	if err != nil {
		return ""
	}
	defer file.Close()
	sum := sha256.New()
	if _, err := io.Copy(sum, file); err != nil {
		return ""
	}
	return hex.EncodeToString(sum.Sum(nil))
})

// ShortHash keeps a digest readable in a sentence without hiding which one it is.
func ShortHash(digest string) string {
	if len(digest) <= 12 {
		return digest
	}
	return digest[:12]
}

// VersionLine is the one-line answer to "what am I running".
func VersionLine() string {
	digest := ShortHash(binaryHash())
	if digest == "" {
		digest = "unknown"
	}
	return fmt.Sprintf("%s %s · format %d · built %s · sha256 %s",
		Product, ProductVersion, FormatVersion, buildStamp(), digest)
}
