package world

// 对账基准：上次对账时「路径 → digest」的存档。
//
// 外部程序跑的时候，链能靠前后两张快照看见改动；人直接在 IDE 里改、中间没有
// 任何程序跑过的时候，链什么也看不见。baseline 就是补这一段：把它和当前世界
// 再比一次，差出来的就是「人改了，但链没记」的部分。
//
// 它落在 .reassay/（点开头，在世界之外），否则 baseline 自己会变成世界里的
// 一个文件，每次对账都把自己算进差异。

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// baselineName 是基准文件名；baselineTmp 是同目录下的临时文件，写它再
// rename 过去，读者不会看到半截 JSON。
const (
	baselineName = "baseline.json"
	baselineTmp  = "baseline.json.tmp"
)

// baselineDisk 是 baseline.json 在磁盘上的形状。单独一份而不是给 Snapshot
// 加 time 字段：Snapshot 是「世界在某一刻的样子」，时间只属于对账基准这个
// 用途，不该混进快照的语义。
type baselineDisk struct {
	Time  int64             `json:"time"`
	Files map[string]string `json:"files"`
}

// LoadBaseline 读上次对账的基准。第三个返回值表示文件是否存在。
//
// 文件不存在不是错误：还没对过账而已。JSON 坏了则必须是错误——假装没有
// 基准会让下一次对账把「上次之后的所有改动」当成新增重新记一遍，链上多出
// 一堆本可以不记的指令。错误文案只带文件名：调用方可能是 HTTP 层，宿主
// 绝对路径不该出现在响应里。
func (w *World) LoadBaseline() (*Snapshot, int64, bool, error) {
	bytes, err := os.ReadFile(filepath.Join(w.State(), baselineName))
	if os.IsNotExist(err) {
		return nil, 0, false, nil
	}
	if err != nil {
		return nil, 0, false, err
	}
	var disk baselineDisk
	if err := json.Unmarshal(bytes, &disk); err != nil {
		return nil, 0, false, fmt.Errorf("baseline.json 解析失败：%w", err)
	}
	return &Snapshot{Files: disk.Files}, disk.Time, true, nil
}

// SaveBaseline 原子地写下基准（临时文件 + rename），返回写下的时刻（Unix 毫秒）。
//
// 先写 tmp 再 rename：同一目录内的 rename 是原子的，中途断电也不会留下一个
// 写了一半的 baseline.json，把下一次对账带进错误的历史。
func (w *World) SaveBaseline(snap *Snapshot) (int64, error) {
	if err := os.MkdirAll(w.State(), 0o755); err != nil {
		return 0, err
	}
	at := time.Now().UnixMilli()
	bytes, err := json.Marshal(baselineDisk{Time: at, Files: snap.Files})
	if err != nil {
		return 0, err
	}
	tmp := filepath.Join(w.State(), baselineTmp)
	if err := os.WriteFile(tmp, bytes, 0o644); err != nil {
		return 0, err
	}
	if err := os.Rename(tmp, filepath.Join(w.State(), baselineName)); err != nil {
		return 0, err
	}
	return at, nil
}
