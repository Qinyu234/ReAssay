package world

// 摘要的唯一编码：对象库寻址与读记录的「哪一版」必须是同一个字节串。
// 读方（filesystem）拿它盖章，不必再复制一遍哈希代码。

import (
	"crypto/sha256"
	"encoding/hex"
)

// DigestOf 返回 b 的 sha256 十六进制摘要（小写、64 位）。
func DigestOf(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
