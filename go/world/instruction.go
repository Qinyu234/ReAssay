package world

// 指令：一条可逆的世界改动。forward 与 inverse 成对入链。
//
// 照 v1 的 StoredEvent（.scratch/kernel-v1/src/instruction.rs:21）。
// 逆元在**执行前**算出：算不出来的指令在入口就拒，不会先改了再想办法。

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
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
	// KindSplice 是字节级的定点替换：把 [Off, Off+Drop) 换成 Content。
	// sed 那一族依赖 UTF-8 与行结构，二进制文件、无末尾换行都表达不了。
	KindSplice        Kind = "fs.splice"
	KindSpliceRestore Kind = "fs.splice_restore"
	KindRm            Kind = "fs.rm"
	KindRmUndo        Kind = "fs.rm_undo"
	// KindUnlink 是真删除：不搬进隐藏集，字节就此消失。
	//
	// 它只当「创建型写的逆元」用（`echo > p` 而 p 原本不存在时）。用
	// `fs.rm` 顶替它是类型混淆：`fs.rm` 是「搬进 hidden」，会覆盖同名的
	// 前像。踩过的坑：`rm p; echo NEW > p; undo 2`，撤 echo 时把 hidden/p
	// 覆盖成 NEW，再撤 rm 就还原成 NEW —— 静默的错误内容。
	KindUnlink Kind = "fs.unlink"
	KindCp     Kind = "fs.cp"
	KindMv     Kind = "fs.mv"
	KindMkdir  Kind = "fs.mkdir"
	KindRmdir  Kind = "fs.rmdir"
	// KindExtEffect 是一次「世界之外的效果」。它不改世界字节：效果已经发生了，
	// 这条记录只负责把「发生过什么、能不能补、怎么补」写进链。
	KindExtEffect Kind = "ext.effect"
	// KindExtEffectUndo 是 ext.effect 的逆元：它**不执行**，只在大声拒绝时
	// 把补偿动作的原话交出来。
	KindExtEffectUndo Kind = "ext.effect_undo"
)

// Kinds 是全部指令种类。词表封闭：新增一种必须同时改 core/FILESYSTEM.md
// 和它的逆元，否则 TestVocabularyIsDocumented 会红。
func Kinds() []Kind {
	return []Kind{
		KindRedirect, KindRedirectAppend,
		KindSedSubst, KindSedInsert, KindSedDelete, KindSedRestore,
		KindSplice, KindSpliceRestore,
		KindRm, KindRmUndo, KindUnlink, KindCp, KindMv, KindMkdir, KindRmdir,
		KindExtEffect, KindExtEffectUndo,
	}
}

// ErrNoHidden 表示撤销 rm 时那份被删的字节已经不在了。
var ErrNoHidden = errors.New("no hidden pre-image to restore")

// ErrHiddenDigestMismatch 表示隐藏集里的字节与链上记的摘要不符。
var ErrHiddenDigestMismatch = errors.New("hidden pre-image does not match the recorded digest")

// ErrUnverifiedRmUndo 表示 rm_undo 没有携带摘要。
//
// 迁移方案选了 (A)：链里所有记录都必须带 hash，因此不存在合法的
// 「无 Pre 的 rm_undo」。空 Pre 只可能来自哈希格式之前的记录；接受它
// 就等于给攻击者留一条去掉摘要就能绕过校验的路，所以拒绝。
var ErrUnverifiedRmUndo = errors.New("rm_undo has no recorded pre-image digest")

// Op 是一条指令。字段按 Kind 取用；Content/Pre/Post/Anchor 在 JSON 里是 base64。
type Op struct {
	Kind  Kind   `json:"kind"`
	Path  string `json:"path,omitempty"`
	Src   string `json:"src,omitempty"`
	Dst   string `json:"dst,omitempty"`
	From  uint64 `json:"from,omitempty"`
	To    uint64 `json:"to,omitempty"`
	After uint64 `json:"after,omitempty"`
	Hint  uint64 `json:"hint,omitempty"`
	// Off / Drop 是 splice 的字节窗口：0 起偏移、要删掉的字节数。
	Off     uint64 `json:"off,omitempty"`
	Drop    uint64 `json:"drop,omitempty"`
	Content []byte `json:"content,omitempty"`
	Pre     []byte `json:"pre,omitempty"`
	Post    []byte `json:"post,omitempty"`
	Anchor  []byte `json:"anchor,omitempty"`
	// Note 只有 ext.* 用：一段人可读的 JSON，说明这是哪一类效果、补偿动作是什么。
	// omitempty 保证旧记录的字节与 Hash 不变。
	Note string `json:"note,omitempty"`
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
		// 真删除：字节不进隐藏集，所以不会踩到同名的旧前像。
		return w.Remove(o.Path)
	case KindRmUndo:
		if len(o.Pre) == 0 {
			return ErrUnverifiedRmUndo
		}
		// 标记还在：字节就在 hidden/<path>，验完摘要直接搬回去。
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
		// 标记被后来的写踩掉了（同一路径又长出东西来）：字节还在对象库里。
		// 按摘要取回再写——「重建过同名文件」不等于「前像没了」。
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
		// 唯一一个 Apply 什么都不做的 op。效果在门外面已经发生了：
		// git 的提交、docker 的镜像、远端的写。这里再「应用」一次就是
		// 把同一件事做两遍，所以正元只能是空操作，记录本身才是它的内容。
		return nil
	case KindExtEffectUndo:
		// 逆元也不执行：没有字节可还原，补偿是一个动作（可能丢数据），
		// 要人或有执行器的撤销流程自己决定。这里能做的是大声拒绝，
		// 而不是悄悄跳过这一步——悄悄跳过会让 undo 看起来成功了。
		effect, err := ParseEffect(o)
		if err != nil {
			return fmt.Errorf("ext.effect_undo 没有可读的 Note，拒绝猜补偿动作：%w", err)
		}
		return irreversibleError(effect)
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
		// 逆元要拿回的就是这份字节：把它的摘要记进 Pre，撤销时先比对。
		// 摘要必须在这份字节被搬进隐藏集之前算，且就是这里的同一份。
		sum := sha256.Sum256(content)
		return Op{Kind: KindRmUndo, Path: o.Path, Pre: sum[:]}, nil
	case KindRmUndo:
		return Op{Kind: KindRm, Path: o.Path}, nil
	case KindUnlink:
		// 真删除的逆元就是「把删之前的字节写回去」；本来就不存在时
		// priorOrDelete 会再给一条 unlink，等于空操作。
		return priorOrDelete(w, o.Path)
	case KindMv:
		return Op{Kind: KindMv, Src: o.Dst, Dst: o.Src}, nil
	case KindMkdir:
		return Op{Kind: KindRmdir, Path: o.Path}, nil
	case KindRmdir:
		return Op{Kind: KindMkdir, Path: o.Path}, nil
	case KindExtEffect:
		// 逆元与正元带同一份 Note：撤销时才有原话可念。Path 留空——它不碰
		// 世界的任何路径（footprint 为空），记一个假路径会污染 Paths()。
		return Op{Kind: KindExtEffectUndo, Path: o.Path, Note: o.Note}, nil
	case KindExtEffectUndo:
		return Op{Kind: KindExtEffect, Path: o.Path, Note: o.Note}, nil
	default:
		return Op{}, fmt.Errorf("unregistered command kind: %s", o.Kind)
	}
}

// priorOrDelete 是「写之前那个文件长什么样」；本来不存在就是一条真删除。
//
// 注意是 unlink 不是 rm：rm 会把字节搬进隐藏集，覆盖同名的旧前像。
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

// spliceBytes 把 prior 的 [off, off+drop) 换成 content。
//
// off/drop 来自链，可能是外部输入：越界一律拒绝，不截断到文件末尾。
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

// locateSplice 定位 Post 这段字节现在在哪（0 起）。
//
// 和 locateBlock 同一条原则：只认唯一的一处；多处相同只有 hint 能挑，
// 挑不了就拒。Off 是记下来的位置，Post 恰好在 Off 时直接用它。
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

// restoreSplice 把还在原处的 post 换回 pre。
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

// inverseSplice 以 prior 为前像算 splice 的逆元。
//
// MergeExternal 里世界已经是后像，不能直接走 Inverse（它读的是世界现状，
// 会在同一位置取到后像的字节）；两条路共用这一份算法，免得语义分家。
func (o Op) inverseSplice(prior []byte) (Op, error) {
	size := uint64(len(prior))
	if o.Off > size || o.Drop > size-o.Off {
		return Op{}, fmt.Errorf("切片 [%d,%d) 越界：前像只有 %d 字节", o.Off, o.Off+o.Drop, size)
	}
	removed := append([]byte(nil), prior[o.Off:o.Off+o.Drop]...)
	if len(o.Content) == 0 {
		// 空插入没有内容可锚定，撤销时不知道该把 removed 放回哪。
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

// inverseSpliceRestore 撤销一次字节还原：把 pre 与 post 对调，位置按内容重算。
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

// verifyPreImage 核对取到的字节是不是链上记的那一份。
func verifyPreImage(content []byte, o Op) error {
	sum := sha256.Sum256(content)
	if !bytes.Equal(sum[:], o.Pre) {
		return fmt.Errorf("%w: %s", ErrHiddenDigestMismatch, o.Path)
	}
	return nil
}

// readHiddenBytes 读隐藏集里的那份字节。
//
// 链里的路径是外部输入，这里按世界路径规则重新验一遍再拼到 hidden 下，
// 防止 `..`、绝对路径之类逃出状态目录。不能复用 w.ReadBytes：隐藏集在
// 世界之外，正是 ReadBytes 拒绝读的地方。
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
