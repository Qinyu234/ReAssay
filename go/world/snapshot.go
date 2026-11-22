package world

// 世界的快照：路径 → 前像 digest。外部程序（cargo/go/npm…）不能逐条拦截，
// 只能在它跑完之后对着前后两张快照做 diff，把每个变动的文件补成一条带逆元
// 的指令。
//
// 前像必须在程序跑之前就存进对象库：跑完之后旧字节已经没了。

import (
	"context"
	"fmt"
	"runtime"
	"sort"
	"strings"
	"sync"
)

// Snapshot 是一次世界快照。
type Snapshot struct {
	Files map[string]string `json:"files"` // 世界相对路径 → 内容 digest
}

// maxCaptureWorkers 是快照的并发上限。16 已经够把 IO 和压缩的流水线喂满；
// 再多的 goroutine 只会让「同时读进来的大文件」把内存顶上去。
const maxCaptureWorkers = 16

// Capture 拍一张快照，并把每个文件的字节存进对象库（已存在则复用）。
//
// 并行只改吞吐，不改语义：读不到任何一个文件仍然整张作废、不返回半张快照
// （半张会被 diff 记成新增，逆元是 unlink，前像永久丢）。每个 worker 一次
// 只持有一个文件的字节，不在内存里攒整个世界的副本。
func (w *World) Capture() (*Snapshot, error) {
	paths, err := w.List()
	if err != nil {
		return nil, err
	}
	snapshot := &Snapshot{Files: make(map[string]string, len(paths))}
	if len(paths) == 0 {
		return snapshot, nil
	}

	workers := runtime.GOMAXPROCS(0)
	if workers > maxCaptureWorkers {
		workers = maxCaptureWorkers
	}
	if workers > len(paths) {
		workers = len(paths)
	}

	// 第一个错误取消其余工作；ctx 同时管住「发任务」和「收结果」两头。
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	type result struct {
		path   string
		digest string
		err    error
	}
	jobs := make(chan string)
	results := make(chan result, workers)

	var group sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		group.Add(1)
		go func() {
			defer group.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case path, ok := <-jobs:
					if !ok {
						return
					}
					content, err := w.ReadBytes(path)
					if err != nil {
						// 读不到就停下，别把它当「不在快照里」：那样 diff 会
						// 把它记成新增、逆元是 unlink，前像永久丢——账实分家
						// 且没有任何告警。
						select {
						case results <- result{err: fmt.Errorf("快照读不到 %s，拒绝记账：%w", path, err)}:
						case <-ctx.Done():
						}
						return
					}
					digest, err := w.objects.put(content)
					if err != nil {
						select {
						case results <- result{err: err}:
						case <-ctx.Done():
						}
						return
					}
					select {
					case results <- result{path: path, digest: digest}:
					case <-ctx.Done():
						return
					}
				}
			}
		}()
	}

	go func() {
		defer close(jobs)
		for _, path := range paths {
			select {
			case jobs <- path:
			case <-ctx.Done():
				return
			}
		}
	}()
	go func() {
		group.Wait()
		close(results)
	}()

	var firstErr error
	for item := range results {
		if item.err != nil {
			if firstErr == nil {
				firstErr = item.err
				cancel()
			}
			continue
		}
		snapshot.Files[item.path] = item.digest
	}
	if firstErr != nil {
		return nil, firstErr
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
// 世界此刻已经是「跑完之后」的样子，所以这里只补记录、不重放。记录顺序
// 固定：改名 → 修改 → 新增 → 删除；同类内部按路径排序（删除深的先走），
// 同样的输入永远得到同样的序列。
func (w *World) MergeExternal(before *Snapshot, after *Snapshot) ([]Pair, error) {
	diff := Compare(before, after)
	pairs := make([]Pair, 0, len(diff.Added)+len(diff.Changed)+len(diff.Removed))

	// 1. 改名：前快照里被删的、后快照里新增的，摘要相同就是同一份字节换了名字。
	renamed := make(map[string]bool, len(diff.Removed))
	usedAdded := make(map[string]bool, len(diff.Added))
	for _, removed := range diff.Removed {
		for _, added := range diff.Added {
			if usedAdded[added] || before.Files[removed] != after.Files[added] {
				continue
			}
			usedAdded[added] = true
			renamed[removed] = true
			pairs = append(pairs, Pair{
				Forward: Op{Kind: KindMv, Src: removed, Dst: added},
				Inverse: Op{Kind: KindMv, Src: added, Dst: removed},
			})
			break
		}
	}

	// 2. 修改：裁出最小差异窗口。逆元必须按前像算：世界此刻是后像。
	for _, path := range diff.Changed {
		prior, ok, err := w.PriorBytes(before, path)
		if err != nil {
			return pairs, err
		}
		if !ok {
			return pairs, fmt.Errorf("外部程序改过 %s，但跑之前的快照里没有它的字节，拒绝记账", path)
		}
		content, err := w.ReadBytes(path)
		if err != nil {
			return pairs, fmt.Errorf("外部程序改过 %s，但读不到它，拒绝记账：%w", path, err)
		}
		off, drop, insert, ok := minimalSplice(prior, content)
		if !ok {
			// 文件被删空：纯删除连一个邻居字节都借不到，只剩整文件重写。
			pairs = append(pairs, Pair{
				Forward: Op{Kind: KindRedirect, Path: path, Content: content},
				Inverse: Op{Kind: KindRedirect, Path: path, Content: prior},
			})
			continue
		}
		forward := Op{Kind: KindSplice, Path: path, Off: off, Drop: drop, Content: insert}
		inverse, err := forward.inverseSplice(prior)
		if err != nil {
			return pairs, fmt.Errorf("外部程序改过 %s，但算不出可定位的逆元，拒绝记账：%w", path, err)
		}
		pairs = append(pairs, Pair{Forward: forward, Inverse: inverse})
	}

	// 3. 新增：整文件写，逆元是 unlink（前像本来不存在）。
	for _, path := range diff.Added {
		if usedAdded[path] {
			continue
		}
		content, err := w.ReadBytes(path)
		if err != nil {
			return pairs, fmt.Errorf("外部程序新建了 %s，但读不到它，拒绝记账：%w", path, err)
		}
		pairs = append(pairs, Pair{
			Forward: Op{Kind: KindRedirect, Path: path, Content: content},
			Inverse: Op{Kind: KindUnlink, Path: path},
		})
	}

	// 4. 删除：先把前像写回去，再走正常的 rm（字节搬进隐藏集）。
	removed := make([]string, 0, len(diff.Removed))
	for _, path := range diff.Removed {
		if !renamed[path] {
			removed = append(removed, path)
		}
	}
	// 删除按路径深度倒序（深的先删），同深度按路径排序：顺序固定、可复现。
	sort.Slice(removed, func(i, j int) bool {
		di, dj := strings.Count(removed[i], "/"), strings.Count(removed[j], "/")
		if di != dj {
			return di > dj
		}
		return removed[i] < removed[j]
	})
	for _, path := range removed {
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

// minimalSplice 用公共前缀/后缀裁出 prior→content 的最小差异窗口，并保证
// 插入段非空。
//
// 空插入没有可定位的逆元，所以纯删除要借一个邻居字节：优先往左扩
// （off--, drop++，插入前像的那一字节）；off 已经在 0 就往右扩
// （drop++，插入后像的第一字节）。文件被删空时两边都借不到，ok=false，
// 调用方退回整文件写。
func minimalSplice(prior, content []byte) (off, drop uint64, insert []byte, ok bool) {
	prefix := 0
	for prefix < len(prior) && prefix < len(content) && prior[prefix] == content[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < len(prior)-prefix && suffix < len(content)-prefix &&
		prior[len(prior)-1-suffix] == content[len(content)-1-suffix] {
		suffix++
	}
	drop = uint64(len(prior) - prefix - suffix)
	insert = content[prefix : len(content)-suffix]
	if len(insert) > 0 {
		return uint64(prefix), drop, insert, true
	}
	if prefix > 0 {
		return uint64(prefix - 1), drop + 1, prior[prefix-1 : prefix], true
	}
	if len(prior) > int(drop) {
		return 0, drop + 1, content[:1], true
	}
	return 0, 0, nil, false
}

// SpliceOp 返回把 prior 改成 content 的最小指令；ok=false 表示借不到邻居字节
// （比如文件被改空），调用方应退回整文件写。
//
// 它只算不改：调用方（go/kernel，或尚未迁入的 go/filesystem）负责算逆元与应用；
// 所以这个函数可以在没有世界的地方被测试。
func SpliceOp(path string, prior, content []byte) (Op, bool) {
	off, drop, insert, ok := minimalSplice(prior, content)
	if !ok {
		return Op{}, false
	}
	return Op{Kind: KindSplice, Path: path, Off: off, Drop: drop, Content: insert}, true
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
