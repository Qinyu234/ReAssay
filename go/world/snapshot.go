package world

// 世界的快照：路径 → 前像 digest。外部程序（cargo/go/npm…）不能逐条拦截，
// 只能在它跑完之后对着前后两张快照做 diff，把每个变动的文件补成一条带逆元
// 的指令。
//
// 前像必须在程序跑之前就存进对象库：跑完之后旧字节已经没了。

import (
	"fmt"
	"sort"
)

// Snapshot 是一次世界快照。
type Snapshot struct {
	Files map[string]string // 世界相对路径 → 内容 digest
}

// Capture 拍一张快照，并把每个文件的字节存进对象库（已存在则复用）。
func (w *World) Capture() (*Snapshot, error) {
	paths, err := w.List()
	if err != nil {
		return nil, err
	}
	snapshot := &Snapshot{Files: make(map[string]string, len(paths))}
	for _, path := range paths {
		bytes, err := w.ReadBytes(path)
		if err != nil {
			// 读不到就停下，别把它当「不在快照里」：那样 diff 会把它记成
			// 新增、逆元是 unlink，前像永久丢——账实分家且没有任何告警。
			return nil, fmt.Errorf("快照读不到 %s，拒绝记账：%w", path, err)
		}
		digest, err := w.objects.put(bytes)
		if err != nil {
			return nil, err
		}
		snapshot.Files[path] = digest
	}
	return snapshot, nil
}

// Diff 是两张快照的差别。
type Diff struct {
	Added   []string
	Changed []string
	Removed []string
}

// Compare 比较两张快照。
func Compare(before, after *Snapshot) Diff {
	var diff Diff
	for path, digest := range after.Files {
		old, ok := before.Files[path]
		switch {
		case !ok:
			diff.Added = append(diff.Added, path)
		case old != digest:
			diff.Changed = append(diff.Changed, path)
		}
	}
	for path := range before.Files {
		if _, ok := after.Files[path]; !ok {
			diff.Removed = append(diff.Removed, path)
		}
	}
	sort.Strings(diff.Added)
	sort.Strings(diff.Changed)
	sort.Strings(diff.Removed)
	return diff
}

// PriorBytes 取快照里某个文件的前像字节。
func (w *World) PriorBytes(snapshot *Snapshot, path string) ([]byte, bool, error) {
	digest, ok := snapshot.Files[path]
	if !ok {
		return nil, false, nil
	}
	bytes, found, err := w.objects.get(digest)
	if err != nil {
		return nil, false, err
	}
	if !found {
		return nil, false, ErrNoBlob{Digest: digest}
	}
	return bytes, true, nil
}

// MergeExternal 把一次外部程序造成的改动补成指令对。
//
// 世界此刻已经是「跑完之后」的样子，所以这里只补记录、不重放：
//   - 新增/修改：前向是一条写指令，逆元是前像（新增则逆元是 unlink）
//   - 删除：先把前像写回去，再走正常的 rm（字节搬进隐藏集），逆元自然成立
func (w *World) MergeExternal(before *Snapshot, after *Snapshot) ([]Pair, error) {
	diff := Compare(before, after)
	pairs := make([]Pair, 0, len(diff.Added)+len(diff.Changed)+len(diff.Removed))

	for _, path := range append(append([]string{}, diff.Added...), diff.Changed...) {
		content, err := w.ReadBytes(path)
		if err != nil {
			return pairs, fmt.Errorf("外部程序改过 %s，但读不到它，拒绝记账：%w", path, err)
		}
		inverse := Op{Kind: KindUnlink, Path: path}
		if prior, ok, err := w.PriorBytes(before, path); err != nil {
			return pairs, err
		} else if ok {
			inverse = Op{Kind: KindRedirect, Path: path, Content: prior}
		}
		pairs = append(pairs, Pair{
			Forward: Op{Kind: KindRedirect, Path: path, Content: content},
			Inverse: inverse,
		})
	}

	for _, path := range diff.Removed {
		prior, ok, err := w.PriorBytes(before, path)
		if err != nil {
			return pairs, err
		}
		if !ok {
			return pairs, fmt.Errorf("删除项 %s 在跑之前的快照里没有字节，拒绝记账", path)
		}
		// 字节已经不在磁盘上了：先写回去，再走正常的 rm（搬进隐藏集）。
		if err := w.WriteBytes(path, prior); err != nil {
			return pairs, err
		}
		pair, err := applyOpPair(w, Op{Kind: KindRm, Path: path})
		if err != nil {
			return pairs, err
		}
		pairs = append(pairs, pair)
	}
	return pairs, nil
}

// applyOpPair 先算逆元再应用。
func applyOpPair(w *World, op Op) (Pair, error) {
	inverse, err := op.Inverse(w)
	if err != nil {
		return Pair{}, err
	}
	if err := op.Apply(w); err != nil {
		return Pair{}, err
	}
	return Pair{Forward: op, Inverse: inverse}, nil
}
