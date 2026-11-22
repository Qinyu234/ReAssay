package filesystem

import (
	"strings"

	"reassay/bash"
	"reassay/world"
)

type Read struct {
	Path   string `json:"path"`
	Digest string `json:"digest"`
	Bytes  int    `json:"bytes,omitempty"`
	Lines  int    `json:"lines,omitempty"`
	Offset int    `json:"offset,omitempty"`
	Limit  int    `json:"limit,omitempty"`
	Via    string `json:"via"`
	Call   string `json:"call,omitempty"`
	Dir    bool   `json:"dir,omitempty"`
}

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
