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
	"sync"

	"github.com/klauspost/compress/zstd"
)

// maxBlobRawBytes 是单个前像解压后的硬上限。
//
// 对象库是普通文件，能写这个世界的人也能改它。没有上限时，一个几 KB 的
// 恶意 zstd 帧可以解出几十 GB，把撤销进程的内存吃光——拒绝服务也是篡改的
// 一种结果。
const maxBlobRawBytes = 1 << 30 // 1 GiB

// zstdMagic 是 zstd 帧的起始四字节。
var zstdMagic = [4]byte{0x28, 0xb5, 0x2f, 0xfd}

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

// zstdOnce 只建一次编解码器：它们内部有可复用的缓冲区，按文件新建会把
// 每次 Capture 都变成分配风暴。
var (
	zstdOnce sync.Once
	encoder  *zstd.Encoder
	decoder  *zstd.Decoder
	zstdErr  error
)

// blobEncoder 返回进程内共用的编码器。EncodeAll 可以并发调用。
func blobEncoder() (*zstd.Encoder, error) {
	zstdOnce.Do(func() {
		// SpeedFastest 而不是 SpeedDefault：这条路径在每条外部命令前后各跑
		// 一遍整个世界，延迟比最后几个百分点的压缩率重要。
		encoder, zstdErr = zstd.NewWriter(nil, zstd.WithEncoderLevel(zstd.SpeedFastest))
		if zstdErr != nil {
			return
		}
		decoder, zstdErr = zstd.NewReader(nil,
			zstd.WithDecoderMaxMemory(maxBlobRawBytes),
			// 窗口上限跟解压上限对齐：否则一个合法的近 1 GiB 前像会因为默认
			// 窗口上限更小而读不回来。
			zstd.WithDecoderMaxWindow(maxBlobRawBytes))
	})
	return encoder, zstdErr
}

// blobDecoder 返回进程内共用的解码器。DecodeAll 可以并发调用。
func blobDecoder() (*zstd.Decoder, error) {
	if _, err := blobEncoder(); err != nil {
		return nil, err
	}
	return decoder, nil
}

// put 写入字节；已存在则复用。返回 64 位 hex digest。
//
// 编码规则只有一条主线：digest 永远算**原始字节**，blob 路径也永远由原始
// 字节的 digest 决定；磁盘上存的是 zstd 帧还是原始字节只是存储细节，读的时候
// 靠 magic 区分。压缩后不比原文小就存原文（tiny 文件、已经压过的载荷），
// 例外是原文恰好以 zstd magic 开头：那种字节必须包成帧，否则读回时会被
// 当成帧，原始字节就再也取不出来了。
func (s *objectStore) put(raw []byte) (string, error) {
	digest := digestOf(raw)
	path := s.blobPath(digest)
	if _, err := os.Stat(path); err == nil {
		return digest, nil
	}

	stored := raw
	enc, err := blobEncoder()
	if err != nil {
		return "", err
	}
	compressed := enc.EncodeAll(raw, nil)
	if len(compressed) < len(raw) || hasZstdMagic(raw) {
		stored = compressed
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	// 唯一临时文件 + 原子改名：同一个 digest 被多个 Capture worker 并发写入
	// 时，先到者落地，后到者发现目标已在就丢掉临时文件，不会读到写了一半的帧。
	// CreateTemp 建出来就是 0600；对象库只需要本进程可读，不再多一次 Chmod。
	tmp, err := os.CreateTemp(dir, "blob-*")
	if err != nil {
		return "", err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(stored); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(tmpName, path); err != nil {
		// Windows 的 Rename 不覆盖已存在目标。并发写同一个 digest 时，先到
		// 者已经落地；内容寻址下目标存在就等于同内容，这不是错误。
		if _, statErr := os.Stat(path); statErr == nil {
			return digest, nil
		}
		return "", err
	}
	return digest, nil
}

// get 读回字节，并**重算摘要**：内容寻址只有在读的时候校验过才算数。
//
// 对象库是普通文件，能写这个世界的人也能改它。若不比对，置换 blob 之后撤销
// 会把伪造的字节静默写回世界——错误内容，不是错误报告。
//
// 两条编码都在这里收口：带 zstd magic 的先解压（有 1 GiB 上限），否则按原始
// 字节。旧版本写的 blob 是原始字节，没有 magic，照旧能读。原始字节恰好以
// magic 开头时（比如世界里的一个 .zst 文件被旧版本存成前像），解压结果对不上
// 摘要就再按原始字节验一次：验得过就是旧格式，验不过才是篡改。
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
		// 不是我们写的帧，或者解出来的东西不是它：可能只是旧版本的原始
		// 字节碰巧以 magic 开头。直接验原始字节，验不过才判篡改。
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

// decodeBlob 解一个 zstd 帧，并保证解压结果不超过 maxBlobRawBytes。
func decodeBlob(data []byte) ([]byte, error) {
	var header zstd.Header
	if err := header.Decode(data); err != nil {
		return nil, err
	}
	// 我们自己的 EncodeAll 总会写 FrameContentSize。没有它就无从在分配前
	// 判断大小，只能拒绝——对象库里本不该出现这种帧。
	if !header.HasFCS || header.FrameContentSize > maxBlobRawBytes {
		return nil, fmt.Errorf("zstd 帧大小不受限或超过 %d 字节", maxBlobRawBytes)
	}
	dec, err := blobDecoder()
	if err != nil {
		return nil, err
	}
	raw, err := dec.DecodeAll(data, nil)
	if err != nil {
		return nil, err
	}
	if uint64(len(raw)) > maxBlobRawBytes {
		return nil, fmt.Errorf("zstd 帧解压后超过 %d 字节", maxBlobRawBytes)
	}
	return raw, nil
}

func digestOf(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func digestEqual(raw []byte, digest string) bool {
	return strings.EqualFold(digestOf(raw), digest)
}

func hasZstdMagic(data []byte) bool {
	return len(data) >= len(zstdMagic) && data[0] == zstdMagic[0] &&
		data[1] == zstdMagic[1] && data[2] == zstdMagic[2] && data[3] == zstdMagic[3]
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
