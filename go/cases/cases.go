package cases

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

type Plan struct {
	ID    string `json:"id"`
	Lang  string `json:"lang"`
	Title string `json:"title"`
	Task  string `json:"task"`
	Steps []Step `json:"steps"`
	Gate  Gate   `json:"gate"`
}

type Step struct {
	Tool     string     `json:"tool"`
	Command  string     `json:"command,omitempty"`
	Path     string     `json:"path,omitempty"`
	Content  string     `json:"content,omitempty"`
	Old      string     `json:"old,omitempty"`
	New      string     `json:"new,omitempty"`
	Items    []TodoItem `json:"items,omitempty"`
	WantExit *int       `json:"want_exit,omitempty"`
}

type TodoItem struct {
	Content string `json:"content"`
	Status  string `json:"status"`
}

type Gate struct {
	Command string `json:"command"`
	Before  int    `json:"before"`
	After   int    `json:"after"`
}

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

func (s Step) wantExit() int {
	if s.WantExit == nil {
		return 0
	}
	return *s.WantExit
}
