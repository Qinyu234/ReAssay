// Package world 是可逆 bash 的世界：真实目录 + 前像对象库 + 指令链。
//
// 世界就是工程目录本身（不做虚拟世界）：agent 要看得见 go.mod。
// 可逆性不靠"不真改"，而靠每条写指令在**执行前**把前像存进对象库，
// 并把 (forward, inverse) 成对写进指令链。
package world

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ObjectStore 是内容寻址的前像库：blobs/<aa>/<digest>。
//
// 与 v1 的差别：v1 的 links/ 与 rc/ 是虚拟世界的路径绑定表；这里世界是
// 真实目录，路径由真实文件系统回答，绑定表没有存在意义，故不移植。
type ObjectStore struct {
	root string // <state>/objects
}

// OpenObjects 打开（必要时创建）对象库。
func OpenObjects(stateRoot string) *ObjectStore {
	return &ObjectStore{root: filepath.Join(stateRoot, "objects")}
}

// Put 写入字节；已存在则复用。返回 64 位 hex digest。
func (s *ObjectStore) Put(bytes []byte) (string, error) {
	sum := sha256.Sum256(bytes)
	digest := hex.EncodeToString(sum[:])
	path := s.blobPath(digest)
	if _, err := os.Stat(path); err == nil {
		return digest, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, bytes, 0o644); err != nil {
		return "", err
	}
	return digest, os.Rename(tmp, path)
}

// Get 读回字节。digest 不存在时返回 (nil, false, nil)。
func (s *ObjectStore) Get(digest string) ([]byte, bool, error) {
	if !IsDigest(digest) {
		return nil, false, nil
	}
	bytes, err := os.ReadFile(s.blobPath(digest))
	if os.IsNotExist(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return bytes, true, nil
}

// Has 判断 digest 是否存在。
func (s *ObjectStore) Has(digest string) bool {
	ok, err := s.has(digest)
	return err == nil && ok
}

func (s *ObjectStore) has(digest string) (bool, error) {
	if !IsDigest(digest) {
		return false, nil
	}
	_, err := os.Stat(s.blobPath(digest))
	if os.IsNotExist(err) {
		return false, nil
	}
	return err == nil, err
}

// Digests 列出全部 digest（用于对象库检索与占用统计）。
func (s *ObjectStore) Digests() ([]string, error) {
	blobs := filepath.Join(s.root, "blobs")
	entries, err := os.ReadDir(blobs)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for _, fan := range entries {
		if !fan.IsDir() {
			continue
		}
		inner, err := os.ReadDir(filepath.Join(blobs, fan.Name()))
		if err != nil {
			return nil, err
		}
		for _, entry := range inner {
			if entry.IsDir() {
				continue
			}
			digest := fan.Name() + entry.Name()
			if IsDigest(digest) {
				out = append(out, digest)
			}
		}
	}
	sort.Strings(out)
	return out, nil
}

// IsDigest 判断是否为 64 位 hex。
func IsDigest(text string) bool {
	if len(text) != 64 {
		return false
	}
	for _, ch := range text {
		if !strings.ContainsRune("0123456789abcdefABCDEF", ch) {
			return false
		}
	}
	return true
}

func (s *ObjectStore) blobPath(digest string) string {
	return filepath.Join(s.root, "blobs", digest[:2], digest[2:])
}

// Digest 返回字节的 digest，不落盘（用于比对，不用于存）。
func Digest(bytes []byte) string {
	sum := sha256.Sum256(bytes)
	return hex.EncodeToString(sum[:])
}

// ErrNoBlob 是"前像丢了"的错误：链上有 inverse，但对象库里没有它要的字节。
type ErrNoBlob struct {
	Digest string
}

func (e ErrNoBlob) Error() string {
	return fmt.Sprintf("前像丢失：对象库里没有 %s", e.Digest)
}
