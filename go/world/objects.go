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
	"strings"
)

// objectStore 是内容寻址的前像库：blobs/<aa>/<digest>。
//
// 与 v1 的差别：v1 的 links/ 与 rc/ 是虚拟世界的路径绑定表；这里世界是
// 真实目录，路径由真实文件系统回答，绑定表没有存在意义，故不移植。
type objectStore struct {
	root string // <state>/objects
}

// openObjects 打开（必要时创建）对象库。
func openObjects(stateRoot string) *objectStore {
	return &objectStore{root: filepath.Join(stateRoot, "objects")}
}

// put 写入字节；已存在则复用。返回 64 位 hex digest。
func (s *objectStore) put(bytes []byte) (string, error) {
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

// get 读回字节，并**重算摘要**：内容寻址只有在读的时候校验过才算数。
//
// 对象库是普通文件，能写这个世界的人也能改它。若不比对，置换 blob 之后撤销
// 会把伪造的字节静默写回世界——错误内容，不是错误报告。
func (s *objectStore) get(digest string) ([]byte, bool, error) {
	if !isDigest(digest) {
		return nil, false, nil
	}
	bytes, err := os.ReadFile(s.blobPath(digest))
	if os.IsNotExist(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	sum := sha256.Sum256(bytes)
	if !strings.EqualFold(hex.EncodeToString(sum[:]), digest) {
		return nil, false, ErrBlobCorrupt{Digest: digest}
	}
	return bytes, true, nil
}

// isDigest 判断是否为 64 位 hex。
func isDigest(text string) bool {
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

func (s *objectStore) blobPath(digest string) string {
	return filepath.Join(s.root, "blobs", digest[:2], digest[2:])
}

// ErrNoBlob 是"前像丢了"的错误：链上有 inverse，但对象库里没有它要的字节。
type ErrNoBlob struct {
	Digest string
}

func (e ErrNoBlob) Error() string {
	return fmt.Sprintf("前像丢失：对象库里没有 %s", e.Digest)
}

// ErrBlobCorrupt 是"前像被改过"的错误：读回来的字节与摘要不符。
//
// 与 ErrNoBlob 分开：一个是没有，一个是有但不是它。后者意味着有人动过对象
// 库，或者磁盘坏了——两种情况都不能继续用这份字节。
type ErrBlobCorrupt struct {
	Digest string
}

func (e ErrBlobCorrupt) Error() string {
	return fmt.Sprintf("前像被篡改：%s 的内容与摘要不符", e.Digest)
}
