// Package cases 跑「项目完成」用例：用剧本代替模型，把一次真实的编辑会话
// 从头到尾走一遍，然后检查 ReAssay 的内部机制有没有把账记对、能不能撤回。
//
// 它和别的测试不一样的地方：被测的不是某个函数，而是**一条链路**——
// 假厂商 → llm 编解码 → agent 循环 → 工具 → filesystem → 世界/链 → store 会话。
// 断言只有四条（见 README.md）：链可验、调用对得上、撤回精确、会话只追加。
package cases

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// Plan 是一个用例的剧本。它只描述「做什么」和「验收命令」，不写断言。
type Plan struct {
	ID    string `json:"id"`
	Lang  string `json:"lang"`
	Title string `json:"title"`
	// Task 是给模型看的那句话；它进会话的第一条 user 事件，必须说清要做完什么。
	Task  string `json:"task"`
	Steps []Step `json:"steps"`
	Gate  Gate   `json:"gate"`
}

// Step 是一次工具调用。工具名与 agent 注册的五个一致。
type Step struct {
	Tool    string     `json:"tool"`
	Command string     `json:"command,omitempty"`
	Path    string     `json:"path,omitempty"`
	Content string     `json:"content,omitempty"`
	Old     string     `json:"old,omitempty"`
	New     string     `json:"new,omitempty"`
	Items   []TodoItem `json:"items,omitempty"`
	// WantExit 只对 bash 有意义：这一步的退出码必须等于它。缺省 0。
	WantExit *int `json:"want_exit,omitempty"`
}

// TodoItem 是 todo 工具的一项。
type TodoItem struct {
	Content string `json:"content"`
	Status  string `json:"status"`
}

// Gate 是验收命令：在用例工作区里直接跑，不经过 filesystem。
//
// 不经过 filesystem 是有意的：验收器不能自己改世界、也不能自己往链里加记录，
// 否则「撤销之后和种子逐字节相同」这一条就永远成立不了。
type Gate struct {
	Command string `json:"command"`
	// Before 是步骤开始前的退出码：1 表示项目此刻是红的（修复型），
	// 0 表示是绿的（重构型）。
	Before int `json:"before"`
	// After 是步骤跑完的退出码，必须是 0。
	After int `json:"after"`
}

// Load 读一个用例目录里的 plan.json。
func Load(dir string) (Plan, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "plan.json"))
	if err != nil {
		return Plan{}, err
	}
	var plan Plan
	if err := json.Unmarshal(raw, &plan); err != nil {
		return Plan{}, fmt.Errorf("%s: plan.json 读不出来：%w", dir, err)
	}
	if plan.ID == "" || plan.Task == "" {
		return Plan{}, fmt.Errorf("%s: plan.json 缺 id 或 task", dir)
	}
	if len(plan.Steps) == 0 {
		return Plan{}, fmt.Errorf("%s: 没有步骤", plan.ID)
	}
	if plan.Gate.Command == "" {
		return Plan{}, fmt.Errorf("%s: 没有验收命令", plan.ID)
	}
	for i, step := range plan.Steps {
		switch step.Tool {
		case "bash":
			if step.Command == "" {
				return Plan{}, fmt.Errorf("%s: 第 %d 步是 bash 但没命令", plan.ID, i+1)
			}
		case "write", "edit", "read":
			if step.Path == "" {
				return Plan{}, fmt.Errorf("%s: 第 %d 步是 %s 但没路径", plan.ID, i+1, step.Tool)
			}
		case "todo":
			if len(step.Items) == 0 {
				return Plan{}, fmt.Errorf("%s: 第 %d 步是 todo 但没清单", plan.ID, i+1)
			}
		default:
			return Plan{}, fmt.Errorf("%s: 第 %d 步的工具 %q 不认识", plan.ID, i+1, step.Tool)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "fixture")); err != nil {
		return Plan{}, fmt.Errorf("%s: 没有 fixture 目录：%w", plan.ID, err)
	}
	return plan, nil
}

// Discover 找 root 下所有含 plan.json 的目录，按 id 排序。
func Discover(root string) ([]string, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var dirs []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join(root, e.Name())
		if _, err := os.Stat(filepath.Join(dir, "plan.json")); err == nil {
			dirs = append(dirs, dir)
		}
	}
	sort.Strings(dirs)
	if len(dirs) == 0 {
		return nil, fmt.Errorf("在 %s 下一个用例都没找到", root)
	}
	return dirs, nil
}

// wantExit 返回这一步要求的退出码。
func (s Step) wantExit() int {
	if s.WantExit == nil {
		return 0
	}
	return *s.WantExit
}
