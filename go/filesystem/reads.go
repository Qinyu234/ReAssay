package filesystem

// 读记录：读方的凭据，只进会话，不进链。
//
// 读不改世界，所以没有逆元、不能撤销、也不该占一个链号。但「模型看过哪个
// 路径的哪一版」是上下文服务必须能回答的，所以每次读都留一张凭据：路径、
// 当时的整文件摘要；read 工具还带实际返回的行数与窗口。它是观察，不是
// 前置条件——摘要取不到就丢掉这一条，命令照常返回。

import (
	"strings"

	"reassay/bash"
	"reassay/world"
)

// Read 是一次读的凭据：读了哪个路径、读的那一刻它是哪一版、读了多少。
type Read struct {
	Path   string `json:"path"`
	Digest string `json:"digest"` // 读的那一刻的内容摘要；目录为空
	Bytes  int    `json:"bytes,omitempty"`
	Lines  int    `json:"lines,omitempty"` // 实际返回给模型的行数
	Offset int    `json:"offset,omitempty"`
	Limit  int    `json:"limit,omitempty"`
	Via    string `json:"via"`            // "read" 工具，或 "bash:cat"
	Call   string `json:"call,omitempty"` // 触发它的工具调用 id
	Dir    bool   `json:"dir,omitempty"`  // 读的是目录
}

// readRecords 把一条执行完的读原子变成读记录。
//
// 任何失败都只丢这一条：路径推断、判目录、读字节、算摘要中的任何一个出错，
// 都不该把一次成功的命令变成失败。
func (m *Manager) readRecords(atom bash.Atom, cwd, call string) []Read {
	paths := bash.ReadPaths(m.world, atom, cwd)
	reads := make([]Read, 0, len(paths))
	for _, path := range paths {
		if isDir, err := m.world.IsDir(path); err == nil && isDir {
			reads = append(reads, Read{Path: path, Via: readVia(atom), Call: call, Dir: true})
			continue
		}
		content, err := m.world.ReadBytes(path)
		if err != nil {
			continue
		}
		reads = append(reads, Read{
			Path:   path,
			Digest: world.DigestOf(content),
			Bytes:  len(content),
			Via:    readVia(atom),
			Call:   call,
		})
	}
	return reads
}

// readVia 是读记录的来源。取原子原文的第一个词，`!` 取反时跳过它；管道记
// 左端——那才是真正读盘的那一段。
func readVia(atom bash.Atom) string {
	fields := strings.Fields(atom.Text)
	if len(fields) > 0 && fields[0] == "!" {
		fields = fields[1:]
	}
	if len(fields) == 0 {
		return "bash"
	}
	return "bash:" + fields[0]
}
