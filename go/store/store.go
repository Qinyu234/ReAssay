// Package store 是会话日志：**一段会话一个文件**，只追加。
//
// 布局照 DSH（~/.dsh/sessions/<projectKey>/<session>/session.v4.jsonl）和
// PI（~/.pi/agent/sessions/<cwd>/<id>.jsonl）：
//
//	~/.reassay/sessions/--C-Users-Public-WorkPlace-ReAssay--/s3.jsonl
//	第一行是头（type=session），后面一行一个事件
//
// 没有会话表，也没有 fork 命令。会话是**算出来的**：日志目录里最后写过的
// 那个文件，如果 provider*model 和这次一样，就接着往下写；不一样就开新文件。
//
//	接着聊   同一个 provider*model → 同一个文件
//	换模型   开新文件
//	换工程   别的 projectKey 目录
//	分叉     把文件复制出来改 id
//
// 按 provider*model 分不是随手分的：缓存前缀只在这一个组合内才有意义，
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
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// version 是日志格式版本。形状变了就加一。
const version = 1

// Event 是一行事件。头两行是 {seq,type,time}，其余字段按 type 取用。
type Event struct {
	Seq  int64  `json:"seq"`
	Type string `json:"type"`
	Time int64  `json:"time"` // epoch 毫秒，照 DSH

	// Dir 是方向：out 是我组装好发出去的，in 是我从厂商那里听来的。
	// 会话是流水账，不是状态——它不参与撤销，撤销的是 FS 的链。
	Dir string `json:"dir,omitempty"`

	// ID / Parent 是条目链（照 PI）：Parent 指向上一条。分叉就是复制出来改 Parent。
	ID     string `json:"id,omitempty"`
	Parent string `json:"parent,omitempty"`

	Role    string `json:"role,omitempty"`
	Content string `json:"content,omitempty"`

	// 下面这些只有 assistant 事件才有。都是实测值，0 表示「没测到」。
	Ms         int `json:"ms,omitempty"`
	TTFTMs     int `json:"ttft_ms,omitempty"`
	Input      int `json:"input,omitempty"`
	Cached     int `json:"cached,omitempty"`
	CacheWrite int `json:"cache_write,omitempty"`
	Output     int `json:"output,omitempty"`

	// 工具调用事件只放**指针**：真正改了什么是 FS 记的（.reassay/chain.jsonl）。
	FsSeq     int64    `json:"fs_seq,omitempty"`
	FsChanged []string `json:"fs_changed,omitempty"`
	// FsGroup / FsAtoms 是复合命令的**动态对应**：一次调用拆成几段、
	// 每段落在链的哪一条。链里每条记录也带着同一个 group 和段号。
	FsGroup string    `json:"fs_group,omitempty"`
	FsAtoms []AtomRef `json:"fs_atoms,omitempty"`

	// ToolCalls 只有 assistant 事件才有；ToolCallID 只有 tool 事件才有。
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`

	// Items 只有 todo 事件才有：模型自己的清单，整张表全量替换。
	// 它属于会话，不属于文件系统。
	Items []TodoItem `json:"items,omitempty"`
}

// TodoItem 是清单的一项。
type TodoItem struct {
	Content string `json:"content"`
	Status  string `json:"status"` // pending / in_progress / done
}

// RenderTodo 把清单渲染成给模型看的文本。每行两个空格缩进。
func RenderTodo(items []TodoItem) string {
	var b strings.Builder
	for _, item := range items {
		mark := "☐"
		switch item.Status {
		case "in_progress":
			mark = "▸"
		case "done":
			mark = "☑"
		}
		fmt.Fprintf(&b, "  %s %s\n", mark, item.Content)
	}
	return b.String()
}

// Header 是每个会话文件的第一行。
type Header struct {
	Type      string `json:"type"` // 恒为 session
	Version   int    `json:"version"`
	ID        string `json:"id"`
	Project   string `json:"project"` // projectKey(cwd)
	Cwd       string `json:"cwd"`
	Provider  string `json:"provider"`
	Model     string `json:"model"`
	CreatedAt int64  `json:"created_at"`
}

// ToolCall 是存下来的一次工具调用。
type ToolCall struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// AtomRef 是复合命令里的一段：第几段、链号、退出码。
type AtomRef struct {
	Stage   int   `json:"stage"`
	Seq     int64 `json:"seq,omitempty"`
	Exit    int   `json:"exit"`
	Skipped bool  `json:"skipped,omitempty"`
}

// Session 是一段会话：一个文件，一个头，一串事件。
type Session struct {
	Header Header
	Events []Event
	path   string
}

// ID 是会话名。
func (s *Session) ID() string { return s.Header.ID }

// Home 是会话日志的根。
//
//	$REASSAY_HOME           显式指定
//	~/.reassay              默认（照 DSH 的 ~/.dsh、PI 的 ~/.pi）
//	<cwd>/.reassay          家目录不可写时退到这里
//
// 退让是实打实需要的：本机对家目录的写权限可能被沙箱拒掉，工程目录却永远可写。
func Home() string {
	if dir := os.Getenv("REASSAY_HOME"); dir != "" {
		return dir
	}
	homeOnce.Do(func() {
		if home, err := os.UserHomeDir(); err == nil {
			dir := filepath.Join(home, ".reassay")
			if err := os.MkdirAll(dir, 0o755); err == nil {
				homeDir = dir
				return
			}
		}
		wd, err := os.Getwd()
		if err != nil {
			wd = "."
		}
		homeDir = filepath.Join(wd, ".reassay")
	})
	return homeDir
}

var (
	homeOnce sync.Once
	homeDir  string
)

// ProjectKey 把工程目录编成一个目录名（照 DSH 的 projectKey）：
// 分隔符变成 -，两侧包 --，其余不安全字符变成 ~XXXX。
func ProjectKey(cwd string) string {
	// 首尾的分隔符不参与编码：/home/me/proj 与 home/me/proj 是同一个工程。
	cwd = strings.Trim(cwd, `/\`)
	var b strings.Builder
	b.WriteString("--")
	previousSep := false
	for _, r := range cwd {
		switch r {
		case '/', '\\', ':':
			if !previousSep {
				b.WriteByte('-')
			}
			previousSep = true
			continue
		}
		previousSep = false
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '_' || r == '-' {
			b.WriteRune(r)
			continue
		}
		fmt.Fprintf(&b, "~%04X", r)
	}
	b.WriteString("--")
	return b.String()
}

// Open 找出这一轮该接在哪段会话后面。没有就新建一段。
func Open(cwd, provider, model string) (*Session, error) {
	project := ProjectKey(cwd)
	dir := filepath.Join(Home(), "sessions", project)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}

	if last, err := latestSession(dir); err != nil {
		return nil, err
	} else if last != nil && last.Header.Provider == provider && last.Header.Model == model {
		return last, nil
	}

	id, err := nextID()
	if err != nil {
		return nil, err
	}
	session := &Session{
		Header: Header{
			Type: "session", Version: version, ID: id, Project: project,
			Cwd: cwd, Provider: provider, Model: model, CreatedAt: time.Now().UnixMilli(),
		},
		path: filepath.Join(dir, id+".jsonl"),
	}
	if err := session.writeHeader(); err != nil {
		return nil, err
	}
	return session, nil
}

// Load 按 id 找一段会话（在所有工程里找）。
func Load(id string) (*Session, error) {
	paths, err := filepath.Glob(filepath.Join(Home(), "sessions", "*", id+".jsonl"))
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("没有名为 %s 的会话", id)
	}
	sort.Strings(paths)
	return readSession(paths[len(paths)-1])
}

// List 列出全部会话，按开始时间排序。
func List() ([]*Session, error) {
	paths, err := filepath.Glob(filepath.Join(Home(), "sessions", "*", "*.jsonl"))
	if err != nil {
		return nil, err
	}
	var out []*Session
	for _, path := range paths {
		session, err := readSession(path)
		if err != nil {
			return nil, err
		}
		out = append(out, session)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Header.CreatedAt < out[j].Header.CreatedAt })
	return out, nil
}

// Append 追加一批事件：先补齐 seq/time，再一次性写进去、fsync。
//
// 一轮写完才返回，所以文件里不会出现「有提问没有回答」。
func (s *Session) Append(events ...Event) error {
	if len(events) == 0 {
		return nil
	}
	f, err := os.OpenFile(s.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	next := int64(len(s.Events))
	now := time.Now().UnixMilli()
	var buf strings.Builder
	for _, ev := range events {
		if ev.Type == "" {
			ev.Type = "message"
		}
		ev.Seq = next
		if ev.Time == 0 {
			ev.Time = now
		}
		next++
		line, err := json.Marshal(ev)
		if err != nil {
			return err
		}
		buf.Write(line)
		buf.WriteByte('\n')
		s.Events = append(s.Events, ev)
	}
	if _, err := f.WriteString(buf.String()); err != nil {
		return err
	}
	return f.Sync()
}

// History 是这段会话已有的全部事件。
func (s *Session) History() []Event { return s.Events }

// Messages 是能重建成 prompt 的事件：只有 message（或没写 type 的旧事件）。
// todo / notice 是会话的旁注，不参与重建。
func (s *Session) Messages() []Event {
	out := make([]Event, 0, len(s.Events))
	for _, ev := range s.Events {
		if ev.Type == "" || ev.Type == "message" {
			out = append(out, ev)
		}
	}
	return out
}

// LastFsSeq 是事件里最大的 fs_seq；没记过就是 0。
func (s *Session) LastFsSeq() int64 {
	var max int64
	for _, ev := range s.Events {
		if ev.FsSeq > max {
			max = ev.FsSeq
		}
	}
	return max
}

// LastTodo 是最后一条 todo 事件里的清单。还没有就返回 false。
func (s *Session) LastTodo() ([]TodoItem, bool) {
	for index := len(s.Events) - 1; index >= 0; index-- {
		if s.Events[index].Type == "todo" {
			return s.Events[index].Items, true
		}
	}
	return nil, false
}

// Summary 是一段会话的汇总。全部来自记录，没有估算。
type Summary struct {
	Session  string
	Provider string
	Model    string
	Cwd      string
	// Turns 是轮数（一问一答算一轮）。
	Turns  int
	Input  int
	Cached int
	Output int
	// TTFTMs 是各轮首 token 耗时之和；Ms 是各轮总耗时之和。
	TTFTMs int
	Ms     int
	Last   time.Time
}

// Summarize 汇总一段会话。
func Summarize(session *Session) Summary {
	summary := Summary{
		Session:  session.Header.ID,
		Provider: session.Header.Provider,
		Model:    session.Header.Model,
		Cwd:      session.Header.Cwd,
	}
	for _, ev := range session.Events {
		summary.Last = time.UnixMilli(ev.Time)
		// 一轮 = 一次给出回答：要调工具的那几条 assistant 是同一次往返里的
		// 中间步，单独算会让「轮数」比实际多好几倍。
		if ev.Role != "assistant" || len(ev.ToolCalls) > 0 {
			continue
		}
		summary.Turns++
		summary.Input += ev.Input
		summary.Cached += ev.Cached
		summary.Output += ev.Output
		summary.TTFTMs += ev.TTFTMs
		summary.Ms += ev.Ms
	}
	return summary
}

// AvgTTFT / AvgMs 只在测到的轮次上平均。
func (s Summary) AvgTTFT() time.Duration {
	if s.Turns == 0 {
		return 0
	}
	return time.Duration(s.TTFTMs/s.Turns) * time.Millisecond
}

// AvgMs 是每轮平均总耗时。
func (s Summary) AvgMs() time.Duration {
	if s.Turns == 0 {
		return 0
	}
	return time.Duration(s.Ms/s.Turns) * time.Millisecond
}

// NewID 生成一个 8 位 hex 的事件 id（照 PI 的 8 位短 id）。
func NewID() string {
	var bytes [4]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 16)[:8]
	}
	return hex.EncodeToString(bytes[:])
}

// LastID 返回最后一条事件的 id（空表示还没有）。
func LastID(events []Event) string {
	for index := len(events) - 1; index >= 0; index-- {
		if events[index].ID != "" {
			return events[index].ID
		}
	}
	return ""
}

func (s *Session) writeHeader() error {
	line, err := json.Marshal(s.Header)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(s.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	if _, err := f.Write(append(line, '\n')); err != nil {
		return err
	}
	return f.Sync()
}

// latestSession 找目录里最后写过的那个会话。
func latestSession(dir string) (*Session, error) {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var newest string
	var newestAt time.Time
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".jsonl") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return nil, err
		}
		if newest == "" || info.ModTime().After(newestAt) {
			newest, newestAt = filepath.Join(dir, entry.Name()), info.ModTime()
		}
	}
	if newest == "" {
		return nil, nil
	}
	return readSession(newest)
}

func readSession(path string) (*Session, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	session := &Session{path: path}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		if lineNo == 1 {
			if err := json.Unmarshal([]byte(line), &session.Header); err != nil {
				return nil, fmt.Errorf("%s 第 1 行不是会话头：%w", path, err)
			}
			if session.Header.Type != "session" {
				return nil, fmt.Errorf("%s 第 1 行不是会话头", path)
			}
			continue
		}
		var ev Event
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			return nil, fmt.Errorf("%s 第 %d 行不是合法 JSON：%w", path, lineNo, err)
		}
		session.Events = append(session.Events, ev)
	}
	return session, sc.Err()
}

// nextID 给新会话编号：全部工程里最大的 s<N> 再加一。
func nextID() (string, error) {
	paths, err := filepath.Glob(filepath.Join(Home(), "sessions", "*", "*.jsonl"))
	if err != nil {
		return "", err
	}
	max := 0
	for _, path := range paths {
		name := strings.TrimSuffix(filepath.Base(path), ".jsonl")
		if n, err := strconv.Atoi(strings.TrimPrefix(name, "s")); err == nil && n > max {
			max = n
		}
	}
	return "s" + strconv.Itoa(max+1), nil
}

// Root 从 dir 往上找第一个带 .env 的目录，当作工程根；找不到就返回 dir 本身。
// 只用来找 .env，会话日志的位置与它无关。
func Root(dir string) string {
	if dir == "" {
		if wd, err := os.Getwd(); err == nil {
			dir = wd
		}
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
