package filesystem

import (
	"errors"
	"fmt"
	"path"
	"sort"
	"strings"

	"github.com/Qinyu234/ReAssay/internal/kernel/file"
)

var ErrInvalidPath = errors.New("invalid path")
var ErrNotFound = errors.New("not found")
var ErrAlreadyExists = errors.New("already exists")
var ErrPreconditionFailed = errors.New("precondition failed")
var ErrNotEmpty = errors.New("directory not empty")
var ErrNoSnapshot = errors.New("no snapshot")
var ErrNoBranch = errors.New("no branch")
var ErrConflict = errors.New("conflict")

type Snapshot struct {
	ID          string
	ParentID    string
	Entries     map[string]string
	Dirs        map[string]bool
	HiddenTrash map[string]string
	Seq         uint64
}

func (s Snapshot) Clone() Snapshot {
	out := Snapshot{
		ID:          s.ID,
		ParentID:    s.ParentID,
		Entries:     map[string]string{},
		Dirs:        map[string]bool{},
		HiddenTrash: map[string]string{},
		Seq:         s.Seq,
	}
	for k, v := range s.Entries {
		out.Entries[k] = v
	}
	for k, v := range s.Dirs {
		out.Dirs[k] = v
	}
	for k, v := range s.HiddenTrash {
		out.HiddenTrash[k] = v
	}
	return out
}

type Branch struct {
	ID           string
	ForkSnapID   string
	HeadSnapID   string
	ParentBranch string
	VersionSeq   uint64
}

type TxKind string

const (
	TxBind        TxKind = "bind"
	TxRm          TxKind = "rm"
	TxRmRestore   TxKind = "rm_restore"
	TxMv          TxKind = "mv"
	TxMkdir       TxKind = "mkdir"
	TxRmdir       TxKind = "rmdir"
	TxCheckout    TxKind = "checkout_copy"
	TxAdoptWinner TxKind = "adopt_winner_snap"
)

type Tx struct {
	Seq      uint64
	Kind     TxKind
	Branch   string
	Base     string
	New      string
	Path     string
	Src      string
	Dst      string
	PreSHA   string
	PostSHA  string
	WriteSet []string
	ReadSet  []string
}

type FS struct {
	Blobs    map[string]file.File
	Snaps    map[string]Snapshot
	Branches map[string]Branch
	TxLog    []Tx
	NextSeq  uint64
}

func NewFS() *FS {
	f := &FS{
		Blobs:    map[string]file.File{file.EmptyBlobSHA256: file.EmptyBlob},
		Snaps:    map[string]Snapshot{},
		Branches: map[string]Branch{},
	}
	root := Snapshot{ID: "snap-0", Entries: map[string]string{}, Dirs: map[string]bool{"": true}, HiddenTrash: map[string]string{}, Seq: 0}
	f.Snaps[root.ID] = root
	f.Branches["main"] = Branch{ID: "main", ForkSnapID: root.ID, HeadSnapID: root.ID}
	return f
}

func CleanPath(p string) (string, error) {
	if p == "" {
		return "", ErrInvalidPath
	}
	if strings.Contains(p, "\\") || strings.ContainsRune(p, ':') || strings.ContainsRune(p, 0) {
		return "", ErrInvalidPath
	}
	if strings.HasPrefix(p, "/") || strings.HasPrefix(p, "~") {
		return "", ErrInvalidPath
	}
	cleaned := path.Clean(p)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", ErrInvalidPath
	}
	if cleaned != p {
		return "", ErrInvalidPath
	}
	parts := strings.Split(cleaned, "/")
	for _, part := range parts {
		if part == "" || part == "." || part == ".." {
			return "", ErrInvalidPath
		}
		if strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") {
			return "", ErrInvalidPath
		}
		if strings.HasPrefix(part, ".") {
			switch part {
			case ".git", ".env", ".reassay":
				return "", ErrInvalidPath
			}
			if strings.HasPrefix(part, ".env") {
				return "", ErrInvalidPath
			}
		}
		upper := strings.ToUpper(part)
		if strings.Contains(upper, ".") {
			upper = strings.Split(upper, ".")[0]
		}
		switch upper {
		case "CON", "PRN", "AUX", "NUL", "COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9", "LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9":
			return "", ErrInvalidPath
		}
	}
	return cleaned, nil
}

func (f *FS) snap(id string) (Snapshot, error) {
	s, ok := f.Snaps[id]
	if !ok {
		return Snapshot{}, ErrNoSnapshot
	}
	return s, nil
}

func (f *FS) commit(s Snapshot, tx Tx) Snapshot {
	f.NextSeq++
	tx.Seq = f.NextSeq
	tx.New = fmt.Sprintf("snap-%d", f.NextSeq)
	s.ID = tx.New
	s.ParentID = tx.Base
	s.Seq = f.NextSeq
	f.Snaps[s.ID] = s
	f.TxLog = append(f.TxLog, tx)
	return s
}

func (f *FS) Resolve(snapID string, p string) (string, bool, error) {
	clean, err := CleanPath(p)
	if err != nil {
		return "", false, err
	}
	s, err := f.snap(snapID)
	if err != nil {
		return "", false, err
	}
	sha, ok := s.Entries[clean]
	return sha, ok, nil
}

func (f *FS) Read(snapID string, p string) (file.File, error) {
	sha, ok, err := f.Resolve(snapID, p)
	if err != nil {
		return file.File{}, err
	}
	if !ok {
		return file.File{}, ErrNotFound
	}
	blob, ok := f.Blobs[sha]
	if !ok {
		return file.File{}, ErrNotFound
	}
	return blob.Clone(), nil
}

func (f *FS) Ls(snapID string, dir string) ([]string, error) {
	s, err := f.snap(snapID)
	if err != nil {
		return nil, err
	}
	var prefix string
	if dir != "" && dir != "." {
		clean, err := CleanPath(dir)
		if err != nil {
			return nil, err
		}
		if !s.Dirs[clean] {
			return nil, ErrNotFound
		}
		prefix = clean + "/"
	}
	seen := map[string]bool{}
	for p := range s.Entries {
		if strings.HasPrefix(p, prefix) {
			rest := strings.TrimPrefix(p, prefix)
			if rest != "" {
				seen[strings.Split(rest, "/")[0]] = true
			}
		}
	}
	for d := range s.Dirs {
		if d == "" {
			continue
		}
		if strings.HasPrefix(d, prefix) {
			rest := strings.TrimPrefix(d, prefix)
			if rest != "" {
				seen[strings.Split(rest, "/")[0]] = true
			}
		}
	}
	var out []string
	for name := range seen {
		out = append(out, name)
	}
	sort.Strings(out)
	return out, nil
}

func (f *FS) Bind(snapID string, p string, expectedPreSHA256 string, post file.File) (Snapshot, error) {
	clean, err := CleanPath(p)
	if err != nil {
		return Snapshot{}, err
	}
	s, err := f.snap(snapID)
	if err != nil {
		return Snapshot{}, err
	}
	actual := file.EmptyBlobSHA256
	if sha, ok := s.Entries[clean]; ok {
		actual = sha
	}
	if actual != expectedPreSHA256 {
		return Snapshot{}, ErrPreconditionFailed
	}
	next := s.Clone()
	next.Entries[clean] = post.BlobSHA256
	f.Blobs[post.BlobSHA256] = post.Clone()
	addParents(next.Dirs, clean)
	tx := Tx{Kind: TxBind, Base: snapID, Path: clean, PreSHA: actual, PostSHA: post.BlobSHA256, ReadSet: []string{clean}, WriteSet: []string{clean}}
	return f.commit(next, tx), nil
}

func addParents(dirs map[string]bool, p string) {
	dirs[""] = true
	for {
		i := strings.LastIndex(p, "/")
		if i < 0 {
			return
		}
		p = p[:i]
		dirs[p] = true
	}
}

func (f *FS) Rm(snapID string, p string) (Snapshot, error) {
	clean, err := CleanPath(p)
	if err != nil {
		return Snapshot{}, err
	}
	s, err := f.snap(snapID)
	if err != nil {
		return Snapshot{}, err
	}
	sha, ok := s.Entries[clean]
	if !ok {
		return Snapshot{}, ErrNotFound
	}
	next := s.Clone()
	delete(next.Entries, clean)
	next.HiddenTrash[clean] = sha
	tx := Tx{Kind: TxRm, Base: snapID, Path: clean, PreSHA: sha, PostSHA: sha, ReadSet: []string{clean}, WriteSet: []string{clean}}
	return f.commit(next, tx), nil
}

func (f *FS) RmRestore(snapID string, p string, preSHA256 string) (Snapshot, error) {
	clean, err := CleanPath(p)
	if err != nil {
		return Snapshot{}, err
	}
	s, err := f.snap(snapID)
	if err != nil {
		return Snapshot{}, err
	}
	if _, exists := s.Entries[clean]; exists {
		return Snapshot{}, ErrAlreadyExists
	}
	if preSHA256 == "" || preSHA256 == file.EmptyBlobSHA256 {
		return Snapshot{}, ErrPreconditionFailed
	}
	if _, ok := f.Blobs[preSHA256]; !ok {
		return Snapshot{}, ErrNotFound
	}
	next := s.Clone()
	next.Entries[clean] = preSHA256
	delete(next.HiddenTrash, clean)
	addParents(next.Dirs, clean)
	tx := Tx{Kind: TxRmRestore, Base: snapID, Path: clean, PreSHA: preSHA256, PostSHA: preSHA256, ReadSet: []string{clean}, WriteSet: []string{clean}}
	return f.commit(next, tx), nil
}

func (f *FS) Mv(snapID string, src string, dst string) (Snapshot, error) {
	cleanSrc, err := CleanPath(src)
	if err != nil {
		return Snapshot{}, err
	}
	cleanDst, err := CleanPath(dst)
	if err != nil {
		return Snapshot{}, err
	}
	s, err := f.snap(snapID)
	if err != nil {
		return Snapshot{}, err
	}
	sha, ok := s.Entries[cleanSrc]
	if !ok {
		return Snapshot{}, ErrNotFound
	}
	if _, exists := s.Entries[cleanDst]; exists {
		return Snapshot{}, ErrAlreadyExists
	}
	if _, exists := s.Dirs[cleanDst]; exists && cleanDst != "" {
		return Snapshot{}, ErrAlreadyExists
	}
	next := s.Clone()
	delete(next.Entries, cleanSrc)
	next.Entries[cleanDst] = sha
	addParents(next.Dirs, cleanDst)
	tx := Tx{Kind: TxMv, Base: snapID, Src: cleanSrc, Dst: cleanDst, PreSHA: sha, PostSHA: sha, ReadSet: []string{cleanSrc, cleanDst}, WriteSet: []string{cleanSrc, cleanDst}}
	return f.commit(next, tx), nil
}

func (f *FS) Mkdir(snapID string, p string) (Snapshot, error) {
	clean, err := CleanPath(p)
	if err != nil {
		return Snapshot{}, err
	}
	s, err := f.snap(snapID)
	if err != nil {
		return Snapshot{}, err
	}
	if s.Dirs[clean] {
		return Snapshot{}, ErrAlreadyExists
	}
	if _, exists := s.Entries[clean]; exists {
		return Snapshot{}, ErrAlreadyExists
	}
	next := s.Clone()
	next.Dirs[clean] = true
	addParents(next.Dirs, clean)
	tx := Tx{Kind: TxMkdir, Base: snapID, Path: clean, ReadSet: []string{clean}, WriteSet: []string{clean}}
	return f.commit(next, tx), nil
}

func (f *FS) Rmdir(snapID string, p string) (Snapshot, error) {
	clean, err := CleanPath(p)
	if err != nil {
		return Snapshot{}, err
	}
	s, err := f.snap(snapID)
	if err != nil {
		return Snapshot{}, err
	}
	if !s.Dirs[clean] || clean == "" {
		return Snapshot{}, ErrNotFound
	}
	prefix := clean + "/"
	for p := range s.Entries {
		if strings.HasPrefix(p, prefix) {
			return Snapshot{}, ErrNotEmpty
		}
	}
	for d := range s.Dirs {
		if d != clean && strings.HasPrefix(d, prefix) {
			return Snapshot{}, ErrNotEmpty
		}
	}
	next := s.Clone()
	delete(next.Dirs, clean)
	tx := Tx{Kind: TxRmdir, Base: snapID, Path: clean, ReadSet: []string{clean}, WriteSet: []string{clean}}
	return f.commit(next, tx), nil
}

func (f *FS) CheckoutCopy(snapID string, newBranch string) (Branch, error) {
	s, err := f.snap(snapID)
	if err != nil {
		return Branch{}, err
	}
	if newBranch == "" {
		return Branch{}, ErrNoBranch
	}
	if _, exists := f.Branches[newBranch]; exists {
		return Branch{}, ErrAlreadyExists
	}
	b := Branch{ID: newBranch, ForkSnapID: s.ID, HeadSnapID: s.ID, VersionSeq: 0}
	f.Branches[newBranch] = b
	f.NextSeq++
	f.TxLog = append(f.TxLog, Tx{Seq: f.NextSeq, Kind: TxCheckout, Branch: newBranch, Base: snapID, New: snapID})
	return b, nil
}

func (f *FS) AdoptWinnerSnap(parentBranch string, expectedBaseSnapID string, winningCandidateSnapID string) (Branch, error) {
	p, ok := f.Branches[parentBranch]
	if !ok {
		return Branch{}, ErrNoBranch
	}
	if p.HeadSnapID != expectedBaseSnapID {
		return Branch{}, ErrConflict
	}
	if _, err := f.snap(winningCandidateSnapID); err != nil {
		return Branch{}, err
	}
	p.HeadSnapID = winningCandidateSnapID
	p.VersionSeq++
	f.Branches[parentBranch] = p
	f.NextSeq++
	f.TxLog = append(f.TxLog, Tx{Seq: f.NextSeq, Kind: TxAdoptWinner, Branch: parentBranch, Base: expectedBaseSnapID, New: winningCandidateSnapID})
	return p, nil
}

func (f *FS) TreeDiff(snapA string, snapB string, p string) ([]DiffPair, error) {
	a, err := f.snap(snapA)
	if err != nil {
		return nil, err
	}
	b, err := f.snap(snapB)
	if err != nil {
		return nil, err
	}
	var prefix string
	if p != "" && p != "." {
		clean, err := CleanPath(p)
		if err != nil {
			return nil, err
		}
		prefix = clean
	}
	paths := map[string]bool{}
	for p := range a.Entries {
		if prefix == "" || p == prefix || strings.HasPrefix(p, prefix+"/") {
			paths[p] = true
		}
	}
	for p := range b.Entries {
		if prefix == "" || p == prefix || strings.HasPrefix(p, prefix+"/") {
			paths[p] = true
		}
	}
	var out []DiffPair
	for p := range paths {
		av, aok := a.Entries[p]
		bv, bok := b.Entries[p]
		if av != bv || aok != bok {
			out = append(out, DiffPair{Path: p, ASHA256: av, BSHA256: bv})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

type DiffPair struct {
	Path    string
	ASHA256 string
	BSHA256 string
}

func (f *FS) Blob(sha256 string) (file.File, error) {
	b, ok := f.Blobs[sha256]
	if !ok {
		return file.File{}, ErrNotFound
	}
	return b.Clone(), nil
}
