package world

import (
	"context"
	"fmt"
	"runtime"
	"sort"
	"strings"
	"sync"
)

type Snapshot struct {
	Files map[string]string `json:"files"`
}

const maxCaptureWorkers = 16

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

type Diff struct {
	Added   []string
	Changed []string
	Removed []string
}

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

func (w *World) MergeExternal(before *Snapshot, after *Snapshot) ([]Pair, error) {
	diff := Compare(before, after)
	pairs := make([]Pair, 0, len(diff.Added)+len(diff.Changed)+len(diff.Removed))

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

	removed := make([]string, 0, len(diff.Removed))
	for _, path := range diff.Removed {
		if !renamed[path] {
			removed = append(removed, path)
		}
	}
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

func SpliceOp(path string, prior, content []byte) (Op, bool) {
	off, drop, insert, ok := minimalSplice(prior, content)
	if !ok {
		return Op{}, false
	}
	return Op{Kind: KindSplice, Path: path, Off: off, Drop: drop, Content: insert}, true
}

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
