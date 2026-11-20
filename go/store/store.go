// Package store 是模型调用的事件日志：一行一个事件，只追加。
//
// 没有会话表。会话是**读的时候算出来的**：日志末尾同一个 provider*model
// 连续出现的那一段，就是当前这一段；中间插进别的组合或换了模型，就断开了。
//
// 所以没有 -s、没有 fork、没有回退命令：
//
//	接着聊   最后一条还是同一个 provider*model，就接上
//	回看     读文件
//	分叉     复制出来改 session 字段
//
// 按 provider*model 分组不是随手分的：缓存前缀只在这一个组合内才有意义，
// 跨组合连比较都不成立。
package store

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Event 是日志的一行。
type Event struct {
	// Type 是事件种类，照 PI 的做法给每种事件一个显式的 kind。
	// 空表示 message（旧日志里没有这个字段）。
	Type string `json:"type,omitempty"`
	// ID / Parent 是链：每行的 Parent 指向上一行。分叉就是复制出来改 Parent。
	ID     string `json:"id,omitempty"`
	Parent string `json:"parent,omitempty"`

	Session string `json:"session"`
	// Workspace 是这条事件发生在哪个工程目录（绝对路径）。会话的连续性
	// 也要看它：换工程就是新的一段。
	Workspace string    `json:"workspace,omitempty"`
	Provider  string    `json:"provider"`
	Model     string    `json:"model"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	At        time.Time `json:"at"`

	// 下面这些只有 assistant 事件才有。
	// 都是实测值，没有估算：0 表示「没测到」，不表示「是零」。
	Ms     int `json:"ms,omitempty"`
	TTFTMs int `json:"ttft_ms,omitempty"`
	Input  int `json:"input,omitempty"`
	Cached int `json:"cached,omitempty"`
	// CacheWrite 是写入缓存的 token。Anthropic / Qwen 显式缓存按它收费，
	// Kimi 单独计价，DeepSeek 恒为 0。
	CacheWrite int `json:"cache_write,omitempty"`
	Output     int `json:"output,omitempty"`

	// 工具调用事件只放**指针**：真正改了什么是 FS 记的（.reassay/chain.jsonl）。
	// 会话日志只记「这次调用落在链的哪几条上、动了哪些路径」，不复制字节。
	FsSeq     int64    `json:"fs_seq,omitempty"`
	FsChanged []string `json:"fs_changed,omitempty"`

	// ToolCalls 只有 assistant 事件才有：这一轮它要求调什么。
	// ToolCallID 只有 tool 事件才有：这条结果对应哪次调用。
	// 成对存下来，下一轮才能还原成模型认识的消息序列。
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
}

// ToolCall 是存下来的一次工具调用。
type ToolCall struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// NewID 生成一个 8 位 hex 的事件 id（照 PI 的 8 位短 id）。
func NewID() string {
	var bytes [4]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 16)[:8]
	}
	return hex.EncodeToString(bytes[:])
}

// LastID 返回最后一条事件的 id（旧日志没有 id 就返回空）。
func LastID(events []Event) string {
	for index := len(events) - 1; index >= 0; index-- {
		if events[index].ID != "" {
			return events[index].ID
		}
	}
	return ""
}

// Path 返回日志文件位置：项目根目录下的 logs/events.jsonl。
func Path(root string) string {
	return filepath.Join(root, "logs", "events.jsonl")
}

// Root 从 dir 往上找第一个带 .env 的目录，当作项目根。
// 找不到就返回 dir 本身。
func Root(dir string) string {
	if dir == "" {
		wd, err := os.Getwd()
		if err != nil {
			return ""
		}
		dir = wd
	}
	start := dir
	for {
		if _, err := os.Stat(filepath.Join(dir, ".env")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return start
		}
		dir = parent
	}
}

// Load 读出全部事件。文件不存在就是空的，不算错误。
func Load(path string) ([]Event, error) {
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

// Append 一次写完一整轮，不留半条。
//
// 两行一起写是刻意的：日志里永远不该出现「有提问没有回答」的状态。
// 调用失败时什么都不写——失败的痕迹留在终端上，不要留在历史里。
func Append(path string, evs ...Event) error {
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

// Current 算出这一轮接在哪一段后面。
//
// history 是那一段已有的消息（空表示这是新的一段）。
// 判断只依赖一件事：日志的最后一条是不是同一个 provider*model。
func Current(events []Event, provider, model, workspace string) (id string, history []Event) {
	if len(events) == 0 {
		return "s1", nil
	}
	last := events[len(events)-1]
	// 换模型会断，换工程也会断：缓存前缀只在一个 provider*model 内成立，
	// 而不同工程的对话本来就不该接到一起。
	if last.Provider != provider || last.Model != model || last.Workspace != workspace {
		return NextSessionID(events), nil
	}
	for _, ev := range events {
		if ev.Session == last.Session {
			history = append(history, ev)
		}
	}
	return last.Session, history
}

// NextSessionID 给新的一段编号。只增不减，方便人对照。
func NextSessionID(events []Event) string {
	max := 0
	for _, ev := range events {
		if n, err := strconv.Atoi(strings.TrimPrefix(ev.Session, "s")); err == nil && n > max {
			max = n
		}
	}
	return "s" + strconv.Itoa(max+1)
}

// Summary 是一段会话的汇总。全部来自记录，没有估算。
type Summary struct {
	Session  string
	Provider string
	Model    string
	// Workspace 是这段会话在哪个工程目录里跑的。
	Workspace string
	// Turns 是这一段的轮数（一问一答算一轮）。
	Turns  int
	Input  int
	Cached int
	Output int
	// TTFTMs 是各轮首 token 耗时之和；Ms 是各轮总耗时之和。
	// 没测到的轮次不计入，所以要看 Turns 才知道覆盖率。
	TTFTMs int
	Ms     int
	First  time.Time
	Last   time.Time
}

// AvgTTFT / AvgMs 只在测到的轮次上平均。
func (s Summary) AvgTTFT() time.Duration {
	if s.Turns == 0 {
		return 0
	}
	return time.Duration(s.TTFTMs/s.Turns) * time.Millisecond
}

func (s Summary) AvgMs() time.Duration {
	if s.Turns == 0 {
		return 0
	}
	return time.Duration(s.Ms/s.Turns) * time.Millisecond
}

// Summaries 按出现顺序汇总各段。
func Summaries(events []Event) []Summary {
	var out []Summary
	index := map[string]int{}
	for _, ev := range events {
		i, ok := index[ev.Session]
		if !ok {
			index[ev.Session] = len(out)
			out = append(out, Summary{
				Session:   ev.Session,
				Provider:  ev.Provider,
				Model:     ev.Model,
				Workspace: ev.Workspace,
				First:     ev.At,
			})
			i = index[ev.Session]
		}
		s := &out[i]
		s.Last = ev.At
		if ev.Role != "assistant" {
			continue
		}
		s.Turns++
		s.Input += ev.Input
		s.Cached += ev.Cached
		s.Output += ev.Output
		s.TTFTMs += ev.TTFTMs
		s.Ms += ev.Ms
	}
	return out
}

// Find 取一段会话的全部事件。
func Find(events []Event, session string) ([]Event, error) {
	var out []Event
	for _, ev := range events {
		if ev.Session == session {
			out = append(out, ev)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("没有名为 %s 的会话", session)
	}
	return out, nil
}
