package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"
)

// What this binary is, answered by three things that cannot be faked by editing a
// constant: when it was linked (an HLC stamp off its own mtime), what it is (a hash
// of its own bytes), and what it can be asked to do (a hash of its own vocabulary).
// A version string on its own is a claim; the other three are checkable against
// what the operator is actually running.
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
	return fmt.Sprintf("%s %s · format %d · contract %s · built %s · sha256 %s",
		Product, ProductVersion, FormatVersion, Contract(), buildStamp(), digest)
}

// Contract is the fingerprint of the vocabulary this build speaks: the grammar, the
// reserved words, every word with its permission, its flags and the manifests it can
// resolve to, and the response envelope a caller parses.
//
// It exists because a wire path version (`/v1`) cannot answer the question a peer
// actually has, which is "will you understand what I am about to say". A fingerprint
// can be compared before the first message and refused by name; a `v1` can only be
// trusted. It is computed from the pre-registry alone, so a local registry.json
// cannot make two copies of the same build disagree about themselves.
//
// What is deliberately excluded: summaries and display names. Those are prose, and a
// contract that moved when someone fixed a typo would teach callers to ignore it.
//
// There is no "compatible enough" halfway house: an added envelope field moves the
// fingerprint too, because the point is to be checkable before the first message,
// not to be generous after it.
var Contract = sync.OnceValue(func() string {
	doc, err := (&Server{Registry: seedPreRegistry()}).commandDoc("")
	if err != nil {
		return ""
	}
	return contractDigest(doc)
})

// contractDigest hashes the part of a doc a caller depends on. One line per fact,
// tab separated, so the digest is stable for a given vocabulary and a diff of the
// input is readable when it moves.
func contractDigest(doc CommandDoc) string {
	var b strings.Builder
	b.WriteString("grammar\t" + doc.Grammar + "\n")
	b.WriteString("reserved\t" + strings.Join(doc.Reserved, ",") + "\n")
	b.WriteString("wire\t" + strings.Join(wireFields, ",") + "\n")
	for _, tool := range doc.Tools {
		fmt.Fprintf(&b, "tool\t%s\t%s\t%t\t%s\t%s\n",
			tool.Prefix, tool.Permission, tool.Mutates,
			strings.Join(tool.Meta, ","), strings.Join(tool.Manifests, ","))
	}
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:])[:12]
}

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
