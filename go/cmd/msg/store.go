package main

// 存储：一条只追加的事件日志，一行一个事件。
//
// 没有会话表，也没有会话状态。会话是**读的时候算出来的**：
// 同一个 provider*model 连续出现的那一段，就是一个 session。
// 中间插进了别的 provider/model，就断开了——下一次再回到原来的组合，
// 那是一个**新的** session_id。
//
// 于是没有 -s、没有 fork、没有回退命令：
//   - 接着聊     = 最后一段就是当前这段
//   - 回头看看   = 在文件里 grep 一下，或者复制出来
//   - 分叉       = 复制一份文件，改个 session 字段
//
// 会话边界只由「连续性」决定，不由名字决定。名字是给人看的，不是主键。

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"reassay/llm"
)

// Event 是日志的一行。
type Event struct {
	Session  string    `json:"session"`
	Provider string    `json:"provider"`
	Model    string    `json:"model"`
	Role     string    `json:"role"`
	Content  string    `json:"content"`
	At       time.Time `json:"at"`
}

// eventsPath 是日志文件的位置：项目根目录下的 logs/events.jsonl。
func eventsPath() (string, error) {
	root := projectRoot
	if root == "" {
		wd, err := os.Getwd()
		if err != nil {
			return "", err
		}
		root = wd
	}
	return filepath.Join(root, "logs", "events.jsonl"), nil
}

// loadEvents 读出全部事件。文件不存在就是空的，不算错误。
func loadEvents(path string) ([]Event, error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var out []Event
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var ev Event
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			return nil, fmt.Errorf("%s 第 %d 行不是合法 JSON：%w", path, lineNo, err)
		}
		out = append(out, ev)
	}
	return out, sc.Err()
}

// currentSession 算出这一轮接在哪一段后面。
//
// 返回的 history 是那一段的消息（空表示这是新的一段）。
// 判断只依赖一件事：日志的最后一条是不是同一个 provider*model。
func currentSession(events []Event, provider, model string) (id string, history []llm.Message) {
	if len(events) == 0 {
		return "s1", nil
	}
	last := events[len(events)-1]
	if last.Provider != provider || last.Model != model {
		return nextSessionID(events), nil
	}
	for _, ev := range events {
		if ev.Session != last.Session {
			continue
		}
		history = append(history, llm.Message{Role: ev.Role, Text: ev.Content})
	}
	return last.Session, history
}

// nextSessionID 给新的一段编号。只增不减，方便人对照。
func nextSessionID(events []Event) string {
	max := 0
	for _, ev := range events {
		if n, err := strconv.Atoi(strings.TrimPrefix(ev.Session, "s")); err == nil && n > max {
			max = n
		}
	}
	return "s" + strconv.Itoa(max+1)
}

// appendEvents 一次写完一整轮，不留半条。
//
// 两行一起写是刻意的：日志里永远不该出现「有提问没有回答」的状态。
// 调用失败时什么都不写——失败的痕迹留在终端上，不要留在历史里。
func appendEvents(path string, evs ...Event) error {
	if len(evs) == 0 {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	var buf strings.Builder
	for _, ev := range evs {
		b, err := json.Marshal(ev)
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
