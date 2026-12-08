package file

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"regexp"
	"strings"
)

const EmptyBlobSHA256 = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
const MaxGrepPatternBytes = 256

var ErrInvalidSplice = errors.New("invalid splice")
var ErrInvalidReadRange = errors.New("invalid read range")
var ErrInvalidGrepPattern = errors.New("invalid grep pattern")
var ErrGrepPatternTooLarge = errors.New("grep pattern too large")

var EmptyBlob = New([]byte{})

type File struct {
	BlobSHA256 string
	RawSize    int
	Data       []byte
}

func New(data []byte) File {
	copied := append([]byte(nil), data...)
	sum := sha256.Sum256(copied)
	return File{
		BlobSHA256: hex.EncodeToString(sum[:]),
		RawSize:    len(copied),
		Data:       copied,
	}
}

func (f File) Bytes() []byte {
	return append([]byte(nil), f.Data...)
}

func (f File) Clone() File {
	return New(f.Data)
}

func (f File) Text() string {
	return string(f.Bytes())
}

type EOL string

const (
	EOLUnknown EOL = "unknown"
	EOLLF      EOL = "lf"
	EOLCRLF    EOL = "crlf"
	EOLMixed   EOL = "mixed"
	EOLNone    EOL = "none"
)

func (f File) EOL() EOL {
	raw := f.Bytes()
	if len(raw) == 0 {
		return EOLNone
	}
	crlf := 0
	lf := 0
	for i := 0; i < len(raw); i++ {
		if raw[i] == '\n' {
			if i > 0 && raw[i-1] == '\r' {
				crlf++
			} else {
				lf++
			}
		}
	}
	if crlf == 0 && lf == 0 {
		return EOLNone
	}
	if crlf > 0 && lf == 0 {
		return EOLCRLF
	}
	if lf > 0 && crlf == 0 {
		return EOLLF
	}
	return EOLMixed
}

func (f File) LogicalLines() []string {
	raw := f.Text()
	raw = strings.TrimSuffix(raw, "\n")
	if strings.HasSuffix(raw, "\r") {
		raw = strings.TrimSuffix(raw, "\r")
	}
	if raw == "" {
		if strings.HasSuffix(f.Text(), "\n") || strings.HasSuffix(f.Text(), "\r\n") {
			return []string{""}
		}
		if f.RawSize == 0 {
			return nil
		}
		return []string{""}
	}
	parts := strings.Split(raw, "\n")
	for i := range parts {
		parts[i] = strings.TrimSuffix(parts[i], "\r")
	}
	return parts
}

func (f File) Read(startLine int, endLine int) (string, error) {
	lines := f.LogicalLines()
	if len(lines) == 0 {
		if startLine != 0 && startLine != 1 {
			return "", ErrInvalidReadRange
		}
		if endLine != 0 {
			return "", ErrInvalidReadRange
		}
		return "", nil
	}
	if startLine <= 0 {
		startLine = 1
	}
	if endLine <= 0 || endLine > len(lines) {
		endLine = len(lines)
	}
	if startLine < 1 || startLine > len(lines) || endLine < startLine {
		return "", ErrInvalidReadRange
	}
	return strings.Join(lines[startLine-1:endLine], "\n"), nil
}

type Match struct {
	Line       int
	Text       string
	ByteOffset int
	Start      int
	End        int
}

func (f File) Grep(pattern string, limit int) ([]Match, error) {
	if len(pattern) > MaxGrepPatternBytes {
		return nil, ErrGrepPatternTooLarge
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, ErrInvalidGrepPattern
	}
	if limit <= 0 {
		limit = 200
	}
	raw := f.Bytes()
	lines := f.LogicalLines()
	var out []Match
	byteBase := 0
	for i, line := range lines {
		locs := re.FindAllStringIndex(line, -1)
		for _, loc := range locs {
			out = append(out, Match{
				Line:       i + 1,
				Text:       line,
				ByteOffset: byteBase,
				Start:      loc[0],
				End:        loc[1],
			})
			if len(out) >= limit {
				return out, nil
			}
		}
		lineLen := len(line)
		consumed := lineLen + 1
		if i+1 < len(lines) && strings.Contains(string(raw), "\r\n") {
			consumed = lineLen + 2
		}
		byteBase += consumed
	}
	return out, nil
}

type DiffOp string

const (
	DiffEqual DiffOp = "equal"
	DiffAdd   DiffOp = "add"
	DiffDel   DiffOp = "del"
)

type DiffLine struct {
	Op    DiffOp
	Line  string
	ALine int
	BLine int
}

type Patch struct {
	FromSHA256 string
	ToSHA256   string
	Lines      []DiffLine
}

func Diff(a File, b File) Patch {
	al := a.LogicalLines()
	bl := b.LogicalLines()
	lcs := make([][]int, len(al)+1)
	for i := range lcs {
		lcs[i] = make([]int, len(bl)+1)
	}
	for i := len(al) - 1; i >= 0; i-- {
		for j := len(bl) - 1; j >= 0; j-- {
			if al[i] == bl[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else if lcs[i+1][j] >= lcs[i][j+1] {
				lcs[i][j] = lcs[i+1][j]
			} else {
				lcs[i][j] = lcs[i][j+1]
			}
		}
	}
	var out []DiffLine
	i, j := 0, 0
	for i < len(al) && j < len(bl) {
		if al[i] == bl[j] {
			out = append(out, DiffLine{Op: DiffEqual, Line: al[i], ALine: i + 1, BLine: j + 1})
			i++
			j++
		} else if lcs[i+1][j] >= lcs[i][j+1] {
			out = append(out, DiffLine{Op: DiffDel, Line: al[i], ALine: i + 1})
			i++
		} else {
			out = append(out, DiffLine{Op: DiffAdd, Line: bl[j], BLine: j + 1})
			j++
		}
	}
	for i < len(al) {
		out = append(out, DiffLine{Op: DiffDel, Line: al[i], ALine: i + 1})
		i++
	}
	for j < len(bl) {
		out = append(out, DiffLine{Op: DiffAdd, Line: bl[j], BLine: j + 1})
		j++
	}
	return Patch{FromSHA256: a.BlobSHA256, ToSHA256: b.BlobSHA256, Lines: out}
}

type SpliceResult struct {
	Pre      File
	Post     File
	ByteOff  int
	DropLen  int
	InsBytes []byte
	Deleted  []byte
}

func Splice(pre File, byteOff int, dropLen int, insBytes []byte) (SpliceResult, error) {
	if byteOff < 0 || dropLen < 0 {
		return SpliceResult{}, ErrInvalidSplice
	}
	if byteOff > len(pre.Data) || dropLen > len(pre.Data)-byteOff {
		return SpliceResult{}, ErrInvalidSplice
	}
	insCopy := append([]byte(nil), insBytes...)
	deleted := append([]byte(nil), pre.Data[byteOff:byteOff+dropLen]...)
	out := make([]byte, 0, len(pre.Data)-dropLen+len(insCopy))
	out = append(out, pre.Data[:byteOff]...)
	out = append(out, insCopy...)
	out = append(out, pre.Data[byteOff+dropLen:]...)
	return SpliceResult{
		Pre:      pre.Clone(),
		Post:     New(out),
		ByteOff:  byteOff,
		DropLen:  dropLen,
		InsBytes: insCopy,
		Deleted:  deleted,
	}, nil
}

func (r SpliceResult) ApplyInverse() (File, error) {
	restored, err := Splice(r.Post, r.ByteOff, len(r.InsBytes), r.Deleted)
	if err != nil {
		return File{}, err
	}
	return restored.Post, nil
}
