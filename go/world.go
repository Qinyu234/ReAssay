// 世界：这次回测要读的那一小块外部状态。
//
// 两种来源，形状一样：
//
//	-on disk   真实目录。explore 会重新读盘，replay 会拿盘上的字节跟记录比。
//	默认       一小组内置样本。没有外部世界时闭环仍能演示，但不能假装它在读真实文件。
//
// "取观察"是唯一会碰外部的地方，所以它单独存在这个文件里：工具本身是纯函数，
// 世界是有副作用的边界，两者分清，才不会把"环境变了"错记成"工具变好了"。
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	// maxWorldFile 超过就跳过：这个 AB 面是文字优先的，二进制与巨文件不是它的事。
	maxWorldFile = 256 * 1024
	// maxWorldKeys 一次最多看这么多条。上限是刻意的——比较一千条输入不是"更可信"，是更慢。
	maxWorldKeys = 8
)

// World 是当前世界的一层只读投影。
type World struct {
	Store *Store
	Dir   string            // 空表示用内置样本
	Files map[string]string // 内置样本：key -> blob
}

// OpenWorld 决定这次从哪读。
func OpenWorld(store *Store, dir string) (*World, error) {
	if dir == "" {
		return &World{Store: store, Files: map[string]string{}}, nil
	}
	info, err := os.Stat(dir)
	if err != nil {
		return nil, fmt.Errorf("world dir: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("world dir %q is not a directory", dir)
	}
	return &World{Store: store, Dir: dir}, nil
}

// Keys 按字典序返回逻辑键。顺序固定，报告才可比。
func (w *World) Keys() ([]string, error) {
	if w.Dir == "" {
		return sortedKeys(w.Files), nil
	}

	entries, err := os.ReadDir(w.Dir)
	if err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		keys = append(keys, normalizePath(entry.Name()))
	}
	sort.Strings(keys)
	if len(keys) > maxWorldKeys {
		keys = keys[:maxWorldKeys]
	}
	return keys, nil
}

// Current 返回"现在这一刻"每个键对应的 blob id。
//
// replay 用它判世界是否还逐字节冻结：记录里的输入 id 与现在的 id 不相等，
// 就说明世界已经漂移，那一次历史重现不了。
func (w *World) Current() (map[string]string, error) {
	keys, err := w.Keys()
	if err != nil {
		return nil, err
	}

	current := make(map[string]string, len(keys))
	for _, key := range keys {
		if w.Dir == "" {
			if blob, ok := w.Files[key]; ok {
				current[key] = blob
			}
			continue
		}
		body, ok, err := readTextFile(filepath.Join(w.Dir, filepath.FromSlash(key)))
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		blob, err := w.Store.Put(body)
		if err != nil {
			return nil, err
		}
		current[key] = blob
	}
	return current, nil
}

// Acquire 现取一份输入集（explore 模式用）。**只取输入，不算产出**：
// 产出由两条臂各自算，否则"同输入"这个前提就破了。
func (w *World) Acquire() (InputSet, error) {
	current, err := w.Current()
	if err != nil {
		return InputSet{}, err
	}
	keys := make([]string, 0, len(current))
	for key := range current {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	observations := make([]Observation, 0, len(keys))
	for _, key := range keys {
		observations = append(observations, Observation{Key: key, In: current[key]})
	}
	if len(observations) == 0 {
		return InputSet{}, fmt.Errorf("world has no readable text file; explore mode has nothing to acquire")
	}
	return InputSet{Origin: OriginAcquire, Obs: observations}, nil
}

// readTextFile 读一个文件；二进制与超限的当作不存在，而不是报错——
// 一个目录里混着图片不该让整个 AB 跑不起来。
func readTextFile(path string) ([]byte, bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, false, err
	}
	if info.Size() > maxWorldFile {
		return nil, false, nil
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, false, err
	}
	if strings.IndexByte(string(body), 0) >= 0 {
		return nil, false, nil
	}
	return body, true, nil
}

// ---------- 内置样本 ----------

// demoFiles 是没有外部世界时的那一小块世界。**写清楚它是样本**：
// 它不是"某个真实运行的历史"，只是让闭环能跑起来的最小形状。
var demoFiles = map[string]string{
	"a.md": "alpha line one\nalpha line two\n",
	"b.md": "beta\n",
	"c.md": "gamma\n",
}

// SeedDemo 在没有历史时铺一份最小世界，并记下事实臂的那一次运行。
//
// 事实臂的记录就是 replay 的全部依据：它的 `In` 是"当时看到的字节"，
// 它的 `Out` 是"当时产出的字节"。没有这一条，replay 无从谈起。
func SeedDemo(store *Store, journal *Journal, now int64) (SnapshotRecord, error) {
	files := make(map[string]string, len(demoFiles))
	for key, text := range demoFiles {
		blob, err := store.Put([]byte(text))
		if err != nil {
			return SnapshotRecord{}, err
		}
		files[key] = blob
	}

	snapshot := SnapshotRecord{
		V:      FormatVersion,
		Kind:   KindSnapshot,
		ID:     SnapshotID("", files),
		Parent: "",
		At:     now,
		Origin: "seed",
		Files:  files,
	}
	if err := journal.Append(snapshot); err != nil {
		return SnapshotRecord{}, err
	}

	baseline, err := LookupVariant(BaselineVariant)
	if err != nil {
		return SnapshotRecord{}, err
	}
	tool := baseline.Build()

	observations := make([]Observation, 0, len(files))
	for _, key := range sortedKeys(files) {
		in, err := store.Get(files[key])
		if err != nil {
			return SnapshotRecord{}, err
		}
		out, err := tool.Run(in)
		if err != nil {
			return SnapshotRecord{}, err
		}
		outBlob, err := store.Put(out)
		if err != nil {
			return SnapshotRecord{}, err
		}
		observations = append(observations, Observation{Key: key, In: files[key], Out: outBlob})
	}

	run := RunRecord{
		V:           FormatVersion,
		Kind:        KindRun,
		RunID:       "seed-baseline",
		Checkpoint:  snapshot.ID,
		Arm:         ArmBaseline,
		Tool:        tool.Name(),
		Capability:  tool.Capability(),
		Mode:        ModeReplay,
		InputOrigin: OriginPin,
		Samples:     observations,
		At:          now,
	}
	if err := journal.Append(run); err != nil {
		return SnapshotRecord{}, err
	}
	return snapshot, nil
}

// SeedDemoGrants 发一条覆盖变体的授权。**签发时间早于 checkpoint**，否则
// 时间因果判定会正确地拒绝它——先批后做，不能反过来。
func SeedDemoGrants(journal *Journal, checkpointAt, now int64) error {
	for _, name := range VariantNames() {
		variant, err := LookupVariant(name)
		if err != nil {
			return err
		}
		grant := Grant{
			V:          FormatVersion,
			Kind:       KindGrant,
			GrantID:    "g-" + name,
			Capability: variant.Capability,
			Version:    variant.Name,
			Paths:      []string{"**"},
			IssuedBy:   "human:local",
			IssuedAt:   checkpointAt - 1,
			ExpiresAt:  0, // 不过期：本地单用户，过期时间在这里不提供额外保证
		}
		if err := journal.Append(grant); err != nil {
			return err
		}
	}
	return nil
}
