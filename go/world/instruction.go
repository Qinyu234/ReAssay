package world

// 指令：一条可逆的世界改动。forward 与 inverse 成对入链。
//
// 照 v1 的 StoredEvent（.scratch/kernel-v1/src/instruction.rs:21）。
// 逆元在**执行前**算出：算不出来的指令在入口就拒，不会先改了再想办法。

import (
	"errors"
	"fmt"
)

// Kind 是指令种类。
type Kind string

const (
	KindRedirect       Kind = "fs.redirect"
	KindRedirectAppend Kind = "fs.redirect_append"
	KindSedSubst       Kind = "fs.sed_subst"
	KindSedInsert      Kind = "fs.sed_insert"
	KindSedDelete      Kind = "fs.sed_delete"
	KindSedRestore     Kind = "fs.sed_restore"
	KindRm             Kind = "fs.rm"
	KindRmUndo         Kind = "fs.rm_undo"
	KindCp             Kind = "fs.cp"
	KindMv             Kind = "fs.mv"
	KindMkdir          Kind = "fs.mkdir"
	KindRmdir          Kind = "fs.rmdir"
)

// Kinds 是全部指令种类。词表封闭：新增一种必须同时改 core/SEMANTICS.md
// 和它的逆元，否则 TestVocabularyIsDocumented 会红。
func Kinds() []Kind {
	return []Kind{
		KindRedirect, KindRedirectAppend,
		KindSedSubst, KindSedInsert, KindSedDelete, KindSedRestore,
		KindRm, KindRmUndo, KindCp, KindMv, KindMkdir, KindRmdir,
	}
}

// ErrNoHidden 表示撤销 rm 时那份被删的字节已经不在了。
var ErrNoHidden = errors.New("no hidden pre-image to restore")

// Op 是一条指令。字段按 Kind 取用；Content/Pre/Post/Anchor 在 JSON 里是 base64。
type Op struct {
	Kind    Kind   `json:"kind"`
	Path    string `json:"path,omitempty"`
	Src     string `json:"src,omitempty"`
	Dst     string `json:"dst,omitempty"`
	From    uint64 `json:"from,omitempty"`
	To      uint64 `json:"to,omitempty"`
	After   uint64 `json:"after,omitempty"`
	Hint    uint64 `json:"hint,omitempty"`
	Content []byte `json:"content,omitempty"`
	Pre     []byte `json:"pre,omitempty"`
	Post    []byte `json:"post,omitempty"`
	Anchor  []byte `json:"anchor,omitempty"`
}

// Apply 在世界里执行这条指令。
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
	case KindRm:
		return w.Hide(o.Path)
	case KindRmUndo:
		if !w.IsHidden(o.Path) {
			return ErrNoHidden
		}
		return w.Unhide(o.Path)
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
	default:
		return fmt.Errorf("unregistered command kind: %s", o.Kind)
	}
}

// Inverse 算出逆元。必须在 Apply 之前调用：它要靠前像。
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
	case KindRm:
		if _, err := w.ReadBytes(o.Path); err != nil {
			return Op{}, err
		}
		return Op{Kind: KindRmUndo, Path: o.Path}, nil
	case KindRmUndo:
		return Op{Kind: KindRm, Path: o.Path}, nil
	case KindMv:
		return Op{Kind: KindMv, Src: o.Dst, Dst: o.Src}, nil
	case KindMkdir:
		return Op{Kind: KindRmdir, Path: o.Path}, nil
	case KindRmdir:
		return Op{Kind: KindMkdir, Path: o.Path}, nil
	default:
		return Op{}, fmt.Errorf("unregistered command kind: %s", o.Kind)
	}
}

// priorOrDelete 是「写之前那个文件长什么样」；本来不存在就是一条 rm。
func priorOrDelete(w *World, path string) (Op, error) {
	exists, err := w.ExistsFile(path)
	if err != nil {
		return Op{}, err
	}
	if !exists {
		return Op{Kind: KindRm, Path: path}, nil
	}
	prior, err := w.ReadBytes(path)
	if err != nil {
		return Op{}, err
	}
	return Op{Kind: KindRedirect, Path: path, Content: prior}, nil
}

// restoreAfterEdit 是行级替换的逆元：被替换的那几行 + 「替换后长什么样」的锚。
//
// 旧写法把逆元写成按行号的 sed_subst——中间插入或删除过行之后，这个行号指向
// 的就是别人的行，撤销会静默改错地方。现在逆元按内容寻址，行号只是多个相同
// 块之间的提示。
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

// restoreAfterDelete 是 sed Nd 的逆元：删掉的那几行 + 它的前一行当插入锚。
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

// restoreAfterInsert 是 sed Na/Ni 的逆元：把插进去的那几行删掉——post 就是它们。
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

// restoreOfRestore 撤销一条内容锚定还原：把 pre 与 post 对调，锚点按现在的位置重算。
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
		// 这条 Restore 是插入：撤销它就是删掉插进去的块。
		return Op{Kind: KindSedRestore, Path: o.Path, Post: o.Pre, Hint: hint}, nil
	case len(o.Pre) == 0:
		// 这条 Restore 是删除：撤销它要把块插回去，锚＝现在的前一行。
		op := Op{Kind: KindSedRestore, Path: o.Path, Pre: o.Post, Hint: hint}
		if at > 0 {
			op.Anchor = EncodeAnchor(doc.Lines[at-1], true)
		}
		return op, nil
	default:
		// 这条 Restore 是替换：撤销它就是把两块再对调。
		return Op{Kind: KindSedRestore, Path: o.Path, Pre: o.Post, Post: o.Pre, Hint: hint}, nil
	}
}
