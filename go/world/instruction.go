package world

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Kind string

const (
	KindRedirect       Kind = "fs.redirect"
	KindRedirectAppend Kind = "fs.redirect_append"
	KindSedSubst       Kind = "fs.sed_subst"
	KindSedInsert      Kind = "fs.sed_insert"
	KindSedDelete      Kind = "fs.sed_delete"
	KindSedRestore     Kind = "fs.sed_restore"
	KindSplice         Kind = "fs.splice"
	KindSpliceRestore  Kind = "fs.splice_restore"
	KindRm             Kind = "fs.rm"
	KindRmUndo         Kind = "fs.rm_undo"
	KindUnlink         Kind = "fs.unlink"
	KindCp             Kind = "fs.cp"
	KindMv             Kind = "fs.mv"
	KindMkdir          Kind = "fs.mkdir"
	KindRmdir          Kind = "fs.rmdir"
	KindExtEffect      Kind = "ext.effect"
	KindExtEffectUndo  Kind = "ext.effect_undo"
)

func Kinds() []Kind {
	return []Kind{
		KindRedirect, KindRedirectAppend,
		KindSedSubst, KindSedInsert, KindSedDelete, KindSedRestore,
		KindSplice, KindSpliceRestore,
		KindRm, KindRmUndo, KindUnlink, KindCp, KindMv, KindMkdir, KindRmdir,
		KindExtEffect, KindExtEffectUndo,
	}
}

var ErrNoHidden = errors.New("no hidden pre-image to restore")

var ErrHiddenDigestMismatch = errors.New("hidden pre-image does not match the recorded digest")

var ErrUnverifiedRmUndo = errors.New("rm_undo has no recorded pre-image digest")

type Op struct {
	Kind    Kind   `json:"kind"`
	Path    string `json:"path,omitempty"`
	Src     string `json:"src,omitempty"`
	Dst     string `json:"dst,omitempty"`
	From    uint64 `json:"from,omitempty"`
	To      uint64 `json:"to,omitempty"`
	After   uint64 `json:"after,omitempty"`
	Hint    uint64 `json:"hint,omitempty"`
	Off     uint64 `json:"off,omitempty"`
	Drop    uint64 `json:"drop,omitempty"`
	Content []byte `json:"content,omitempty"`
	Pre     []byte `json:"pre,omitempty"`
	Post    []byte `json:"post,omitempty"`
	Anchor  []byte `json:"anchor,omitempty"`
	Note    string `json:"note,omitempty"`
}

func (o Op) Apply(w *World) error {
	switch o.Kind {
	case KindRedirect:
		return w.WriteBytes(o.Path, o.Content)
	case KindRedirectAppend:
		prior, err := w.ReadBytes(o.Path)
		if err != nil {
			return err
		}
		return w.WriteBytes(o.Path, append(prior, o.Content...))
	case KindSedSubst:
		prior, err := w.ReadBytes(o.Path)
		if err != nil {
			return err
		}
		next, err := SpliceLines(prior, o.From, o.To, o.Content)
		if err != nil {
			return err
		}
		return w.WriteBytes(o.Path, next)
	case KindSedInsert:
		prior, err := w.ReadBytes(o.Path)
		if err != nil {
			return err
		}
		next, err := InsertLines(prior, o.After, o.Content)
		if err != nil {
			return err
		}
		return w.WriteBytes(o.Path, next)
	case KindSedDelete:
		prior, err := w.ReadBytes(o.Path)
		if err != nil {
			return err
		}
		doc, err := ParseDoc(prior)
		if err != nil {
			return err
		}
		next, err := doc.Splice(o.From, o.To, nil)
		if err != nil {
			return err
		}
		return w.WriteBytes(o.Path, next.Render())
	case KindSedRestore:
		prior, err := w.ReadBytes(o.Path)
		if err != nil {
			return err
		}
		next, err := RestoreBytes(prior, o.Pre, o.Post, o.Anchor, o.Hint)
		if err != nil {
			return err
		}
		return w.WriteBytes(o.Path, next)
	case KindSplice:
		prior, err := w.ReadBytes(o.Path)
		if err != nil {
			return err
		}
		next, err := spliceBytes(prior, o.Off, o.Drop, o.Content)
		if err != nil {
			return fmt.Errorf("splice %s：%w", o.Path, err)
		}
		return w.WriteBytes(o.Path, next)
	case KindSpliceRestore:
		prior, err := w.ReadBytes(o.Path)
		if err != nil {
			return err
		}
		next, err := restoreSplice(prior, o.Pre, o.Post, o.Off, o.Hint)
		if err != nil {
			return fmt.Errorf("splice_restore %s：%w", o.Path, err)
		}
		return w.WriteBytes(o.Path, next)
	case KindRm:
		return w.Hide(o.Path)
	case KindUnlink:
		return w.Remove(o.Path)
	case KindRmUndo:
		if len(o.Pre) == 0 {
			return ErrUnverifiedRmUndo
		}
		if w.IsHidden(o.Path) {
			hidden, err := readHiddenBytes(w, o.Path)
			if err != nil {
				return err
			}
			if err := verifyPreImage(hidden, o); err != nil {
				return err
			}
			return w.Unhide(o.Path)
		}
		bytes, ok, err := w.Blob(o.Pre)
		if err != nil {
			return err
		}
		if !ok {
			return ErrNoHidden
		}
		if err := verifyPreImage(bytes, o); err != nil {
			return err
		}
		return w.WriteBytes(o.Path, bytes)
	case KindCp:
		bytes, err := w.ReadBytes(o.Src)
		if err != nil {
			return err
		}
		return w.WriteBytes(o.Dst, bytes)
	case KindMv:
		return w.Rename(o.Src, o.Dst)
	case KindMkdir:
		return w.CreateDir(o.Path)
	case KindRmdir:
		return w.RemoveDir(o.Path)
	case KindExtEffect:
		return nil
	case KindExtEffectUndo:
		effect, err := ParseEffect(o)
		if err != nil {
			return fmt.Errorf("ext.effect_undo 没有可读的 Note，拒绝猜补偿动作：%w", err)
		}
		return irreversibleError(effect)
	default:
		return fmt.Errorf("unregistered command kind: %s", o.Kind)
	}
}

func (o Op) Inverse(w *World) (Op, error) {
	switch o.Kind {
	case KindRedirect, KindCp:
		path := o.Path
		if o.Kind == KindCp {
			path = o.Dst
		}
		return priorOrDelete(w, path)
	case KindRedirectAppend:
		prior, err := w.ReadBytes(o.Path)
		if err != nil {
			return Op{}, err
		}
		return Op{Kind: KindRedirect, Path: o.Path, Content: prior}, nil
	case KindSedSubst:
		return restoreAfterEdit(w, o.Path, o.From, o.To, o.Content)
	case KindSedInsert:
		return restoreAfterInsert(w, o.Path, o.After, o.Content)
	case KindSedDelete:
		return restoreAfterDelete(w, o.Path, o.From, o.To)
	case KindSedRestore:
		return restoreOfRestore(w, o)
	case KindSplice:
		prior, err := w.ReadBytes(o.Path)
		if err != nil {
			return Op{}, err
		}
		return o.inverseSplice(prior)
	case KindSpliceRestore:
		prior, err := w.ReadBytes(o.Path)
		if err != nil {
			return Op{}, err
		}
		return o.inverseSpliceRestore(prior)
	case KindRm:
		content, err := w.ReadBytes(o.Path)
		if err != nil {
			return Op{}, err
		}
		sum := sha256.Sum256(content)
		return Op{Kind: KindRmUndo, Path: o.Path, Pre: sum[:]}, nil
	case KindRmUndo:
		return Op{Kind: KindRm, Path: o.Path}, nil
	case KindUnlink:
		return priorOrDelete(w, o.Path)
	case KindMv:
		return Op{Kind: KindMv, Src: o.Dst, Dst: o.Src}, nil
	case KindMkdir:
		return Op{Kind: KindRmdir, Path: o.Path}, nil
	case KindRmdir:
		return Op{Kind: KindMkdir, Path: o.Path}, nil
	case KindExtEffect:
		return Op{Kind: KindExtEffectUndo, Path: o.Path, Note: o.Note}, nil
	case KindExtEffectUndo:
		return Op{Kind: KindExtEffect, Path: o.Path, Note: o.Note}, nil
	default:
		return Op{}, fmt.Errorf("unregistered command kind: %s", o.Kind)
	}
}

func priorOrDelete(w *World, path string) (Op, error) {
	exists, err := w.ExistsFile(path)
	if err != nil {
		return Op{}, err
	}
	if !exists {
		return Op{Kind: KindUnlink, Path: path}, nil
	}
	prior, err := w.ReadBytes(path)
	if err != nil {
		return Op{}, err
	}
	return Op{Kind: KindRedirect, Path: path, Content: prior}, nil
}

func restoreAfterEdit(w *World, path string, from, to uint64, content []byte) (Op, error) {
	prior, err := w.ReadBytes(path)
	if err != nil {
		return Op{}, err
	}
	doc, err := ParseDoc(prior)
	if err != nil {
		return Op{}, err
	}
	old, err := doc.Range(from, to)
	if err != nil {
		return Op{}, err
	}
	oldLines, err := TextLines(old)
	if err != nil {
		return Op{}, err
	}
	newLines, err := TextLines(content)
	if err != nil {
		return Op{}, err
	}
	return Op{
		Kind: KindSedRestore,
		Path: path,
		Pre:  EncodeBlock(oldLines),
		Post: EncodeBlock(newLines),
		Hint: from,
	}, nil
}

func restoreAfterDelete(w *World, path string, from, to uint64) (Op, error) {
	prior, err := w.ReadBytes(path)
	if err != nil {
		return Op{}, err
	}
	doc, err := ParseDoc(prior)
	if err != nil {
		return Op{}, err
	}
	removed, err := doc.Range(from, to)
	if err != nil {
		return Op{}, err
	}
	lines, err := TextLines(removed)
	if err != nil {
		return Op{}, err
	}
	if from <= 1 {
		return Op{Kind: KindSedRestore, Path: path, Pre: EncodeBlock(lines), Hint: from}, nil
	}
	return Op{
		Kind:   KindSedRestore,
		Path:   path,
		Pre:    EncodeBlock(lines),
		Anchor: EncodeAnchor(doc.Lines[from-2], true),
		Hint:   from,
	}, nil
}

func restoreAfterInsert(w *World, path string, after uint64, content []byte) (Op, error) {
	prior, err := w.ReadBytes(path)
	if err != nil {
		return Op{}, err
	}
	if _, err := ParseDoc(prior); err != nil {
		return Op{}, err
	}
	lines, err := TextLines(content)
	if err != nil {
		return Op{}, err
	}
	return Op{
		Kind: KindSedRestore,
		Path: path,
		Post: EncodeBlock(lines),
		Hint: after + 1,
	}, nil
}

func restoreOfRestore(w *World, o Op) (Op, error) {
	prior, err := w.ReadBytes(o.Path)
	if err != nil {
		return Op{}, err
	}
	doc, err := ParseDoc(prior)
	if err != nil {
		return Op{}, err
	}
	at, err := locateBlock(doc, o.Post, o.Anchor, o.Hint)
	if err != nil {
		return Op{}, err
	}
	hint := uint64(at) + 1
	switch {
	case len(o.Post) == 0:
		return Op{Kind: KindSedRestore, Path: o.Path, Post: o.Pre, Hint: hint}, nil
	case len(o.Pre) == 0:
		op := Op{Kind: KindSedRestore, Path: o.Path, Pre: o.Post, Hint: hint}
		if at > 0 {
			op.Anchor = EncodeAnchor(doc.Lines[at-1], true)
		}
		return op, nil
	default:
		return Op{Kind: KindSedRestore, Path: o.Path, Pre: o.Post, Post: o.Pre, Hint: hint}, nil
	}
}

func spliceBytes(prior []byte, off, drop uint64, content []byte) ([]byte, error) {
	size := uint64(len(prior))
	if off > size || drop > size-off {
		return nil, fmt.Errorf("切片 [%d,%d) 越界：前像只有 %d 字节", off, off+drop, size)
	}
	next := make([]byte, 0, len(prior)-int(drop)+len(content))
	next = append(next, prior[:off]...)
	next = append(next, content...)
	next = append(next, prior[off+drop:]...)
	return next, nil
}

func locateSplice(prior, post []byte, off, hint uint64) (int, error) {
	if len(post) == 0 {
		return 0, errors.New("这个还原没有可定位的字节")
	}
	if off <= uint64(len(prior)) && len(post) <= len(prior)-int(off) &&
		bytes.Equal(prior[int(off):int(off)+len(post)], post) {
		return int(off), nil
	}
	var starts []int
	for start := 0; start+len(post) <= len(prior); start++ {
		if bytes.Equal(prior[start:start+len(post)], post) {
			starts = append(starts, start)
		}
	}
	switch len(starts) {
	case 0:
		return 0, errors.New("这段字节已经不在文件里了")
	case 1:
		return starts[0], nil
	default:
		for _, at := range starts {
			if uint64(at) == hint {
				return at, nil
			}
		}
		for _, at := range starts {
			if uint64(at) == off {
				return at, nil
			}
		}
		return 0, fmt.Errorf("这段字节在文件里有 %d 处，hint=%d 也对不上，拒绝猜", len(starts), hint)
	}
}

func restoreSplice(prior, pre, post []byte, off, hint uint64) ([]byte, error) {
	at, err := locateSplice(prior, post, off, hint)
	if err != nil {
		return nil, err
	}
	next := make([]byte, 0, len(prior)-len(post)+len(pre))
	next = append(next, prior[:at]...)
	next = append(next, pre...)
	next = append(next, prior[at+len(post):]...)
	return next, nil
}

func (o Op) inverseSplice(prior []byte) (Op, error) {
	size := uint64(len(prior))
	if o.Off > size || o.Drop > size-o.Off {
		return Op{}, fmt.Errorf("切片 [%d,%d) 越界：前像只有 %d 字节", o.Off, o.Off+o.Drop, size)
	}
	removed := append([]byte(nil), prior[o.Off:o.Off+o.Drop]...)
	if len(o.Content) == 0 {
		return Op{}, errors.New("插入段为空，无法用内容定位逆元；调用方必须把左右邻居字节一起算进切片")
	}
	return Op{
		Kind: KindSpliceRestore,
		Path: o.Path,
		Pre:  removed,
		Post: append([]byte(nil), o.Content...),
		Off:  o.Off,
		Hint: o.Off,
	}, nil
}

func (o Op) inverseSpliceRestore(prior []byte) (Op, error) {
	at, err := locateSplice(prior, o.Post, o.Off, o.Hint)
	if err != nil {
		return Op{}, err
	}
	return Op{
		Kind:    KindSplice,
		Path:    o.Path,
		Off:     uint64(at),
		Drop:    uint64(len(o.Post)),
		Content: append([]byte(nil), o.Pre...),
	}, nil
}

func verifyPreImage(content []byte, o Op) error {
	sum := sha256.Sum256(content)
	if !bytes.Equal(sum[:], o.Pre) {
		return fmt.Errorf("%w: %s", ErrHiddenDigestMismatch, o.Path)
	}
	return nil
}

func readHiddenBytes(w *World, relative string) ([]byte, error) {
	parts := strings.FieldsFunc(relative, func(r rune) bool { return r == '/' })
	if len(parts) == 0 {
		return nil, ErrInvalidPath
	}
	for _, part := range parts {
		if !validSegment(part) {
			return nil, ErrInvalidPath
		}
	}
	path := filepath.Join(w.State(), "hidden")
	for _, part := range parts {
		path = filepath.Join(path, part)
	}
	if err := checkRegular(path); err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}
