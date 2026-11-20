package main

// 会话：一个只追加的 JSONL 文件，一行一条消息。
//
// 没有状态机，没有 head，没有事件流。事实就是：
//   - 接着聊  = 往文件末尾追加两条（user、assistant）
//   - 回退    = 删掉最后几行
//   - 分叉    = 复制文件
//   - 看历史  = 直接 cat
//
// 第一行如果是 system，它就是这一段的系统提示；之后不再变
// （想改就改文件，或者换一个会话）。

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"reassay/llm"
)

// turn 是会话文件的一行。
type turn struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// sessionPath 返回会话文件路径。会话放在项目根（.env 所在目录）下的 sessions/。
func sessionPath(name string) (string, error) {
	if name == "" || strings.ContainsAny(name, `/\:`) || name == "." || name == ".." {
		return "", fmt.Errorf("会话名不能为空，也不能带路径分隔符：%q", name)
	}
	root := projectRoot
	if root == "" {
		wd, err := os.Getwd()
		if err != nil {
			return "", err
		}
		root = wd
	}
	return filepath.Join(root, "sessions", name+".jsonl"), nil
}

// loadSession 读出历史。文件不存在就是空会话，不算错误。
func loadSession(path string) (system string, msgs []llm.Message, err error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return "", nil, nil
	}
	if err != nil {
		return "", nil, err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var t turn
		if err := json.Unmarshal([]byte(line), &t); err != nil {
			return "", nil, fmt.Errorf("%s 第 %d 行不是合法 JSON：%w", path, lineNo, err)
		}
		switch t.Role {
		case "system":
			system = t.Content
		case "user", "assistant":
			msgs = append(msgs, llm.Message{Role: t.Role, Text: t.Content})
		default:
			return "", nil, fmt.Errorf("%s 第 %d 行的 role 不认识：%q", path, lineNo, t.Role)
		}
	}
	return system, msgs, sc.Err()
}

// appendTurns 往会话文件末尾追加几条。一次写完，不留半条。
func appendTurns(path string, turns ...turn) error {
	if len(turns) == 0 {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	var buf strings.Builder
	for _, t := range turns {
		b, err := json.Marshal(t)
		if err != nil {
			return err
		}
		buf.Write(b)
		buf.WriteByte('\n')
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.WriteString(buf.String()); err != nil {
		return err
	}
	return f.Sync()
}
