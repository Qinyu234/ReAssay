// Package store 是会话日志，存在 SQL 里（当前只编 SQLite）。
//
// 会话是**流水账，不是状态**：它只记两个方向的事件。没有会话表以外的
// 抽象，也没有 fork 命令。会话靠 (provider, model, project) 三元组找回来。
//
//	接着聊   同一个 provider*model → 同一段会话
//	换模型   新会话
//	换工程   别的 projectKey
//	带走      msglog -export 导出 JSONL（JSONL 不再是存储）
//
// 按 provider*model 分不是随手分的：缓存前缀只在这一个组合内才有意义，
// 跨组合连比较都不成立。
package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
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

	// Read 只有读事件才有：读的世界路径、读的那一刻的摘要。
	// 它属于会话，不属于链——读不改世界，不能撤销，也不该占一个链号。
	Read *ReadRef `json:"read,omitempty"`
}

// ReadRef 是一次读的凭据。字段与 filesystem.Read 刻意同形；映射只在
// cmd/msg 里做一处，会话日志不 import FS manager。
type ReadRef struct {
	Path   string `json:"path"`
	Digest string `json:"digest"`
	Bytes  int    `json:"bytes,omitempty"`
	Lines  int    `json:"lines,omitempty"`
	Offset int    `json:"offset,omitempty"`
	Limit  int    `json:"limit,omitempty"`
	Via    string `json:"via"`
	Call   string `json:"call,omitempty"`
	Dir    bool   `json:"dir,omitempty"`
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

// Header 是会话头。导出 JSONL 时它是第一行。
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

// Session 是一段会话：一个头，一串事件，加一个能接着写的库。
type Session struct {
	Header Header
	Events []Event
	store  *Store
}

// ID 是会话名。
func (s *Session) ID() string { return s.Header.ID }

// Store 是一个会话库。
type Store struct {
	db *sql.DB
	// rebind 是唯一的方言差异：SQLite 原样用 ?，PostgreSQL 要 $1..$n。
	rebind func(string) string
	// lock 是写之前要先跑的加锁语句；空串表示这个库不需要。
	lock string
}

// q 把一条 SQL 换成这个库认的占位符。
func (s *Store) q(query string) string { return s.rebind(query) }

// 表结构。列类型只用 BIGINT / TEXT，两种库都认。
//
// 时间一律是 64 位整数毫秒：SQLite 的 INTEGER 本来就是 64 位，PostgreSQL 的
// INTEGER 只有 32 位——毫秒时间戳一进去就溢出，所以这里必须写 BIGINT。
const schema = `
create table if not exists sessions(
  id text primary key,
  provider text not null,
  model text not null,
  project text not null default '',
  cwd text not null default '',
  created_at bigint not null,
  updated_at bigint not null default 0
);
create index if not exists sessions_combo on sessions(provider, model, project, updated_at desc);

create table if not exists events(
  session_id text not null,
  seq bigint not null,
  time bigint not null default 0,
  type text not null default 'message',
  dir text not null default '',
  role text not null default '',
  fs_seq bigint not null default 0,
  fs_group text not null default '',
  payload text not null default '{}',
  primary key (session_id, seq)
);
create index if not exists events_by_fs on events(fs_group);
`

// SQL 文本集中在这里，占位符一律写 ?：SQLite 原样用，PostgreSQL 靠 rebind 换成 $n。
const (
	sqlSelectCombo = `select id, provider, model, project, cwd, created_at from sessions
where provider = ? and model = ? and project = ? order by updated_at desc, created_at desc limit 1`
	sqlInsertSession = `insert into sessions(id, provider, model, project, cwd, created_at, updated_at)
values(?, ?, ?, ?, ?, ?, ?)`
	sqlSelectByID = `select id, provider, model, project, cwd, created_at from sessions where id = ?`
	sqlSelectAll  = `select id, provider, model, project, cwd, created_at from sessions order by created_at`
	sqlSelectIDs  = `select id from sessions`

	sqlSelectPayloads = `select payload from events where session_id = ? order by seq`
	sqlSelectNextSeq  = `select coalesce(max(seq), -1) + 1 from events where session_id = ?`
	sqlInsertEvent    = `insert into events(session_id, seq, time, type, dir, role, fs_seq, fs_group, payload)
values(?, ?, ?, ?, ?, ?, ?, ?, ?)`
	// sqlTouch 只把「最后写过」往后推：Resume 靠它认哪段会话是最近的那段。
	// 汇总数字不落库——Summarize 从事件现算，两个来源就会有两套账。
	sqlTouch = `update sessions set updated_at = ? where id = ?`

	// sqlLockSession 是 PostgreSQL 用的：分配 seq 之前先锁住这条会话，
	// 同一段会话的两次追加就只能一个接一个。SQLite 不用它——那边
	// `_txlock=immediate` 在事务开头就拿写锁了。
	sqlLockSession = `select id from sessions where id = ? for update`
)

// schemaStatements 把建表脚本拆成一条一条：
// PostgreSQL 的扩展协议不接受一次多条语句，两种库就都按条执行。
func schemaStatements() []string {
	var statements []string
	for _, statement := range strings.Split(schema, ";") {
		if statement = strings.TrimSpace(statement); statement != "" {
			statements = append(statements, statement)
		}
	}
	return statements
}

// Queries 把所有会发给库的 SQL 摊开，只给测试用。
//
// 一个测试拿它逐条喂给 PostgreSQL 的语法解析器，证明这里没有 SQLite 专有的
// 写法；生产代码里新增一条 SQL 却没加进这里，就等于逃过检查——所以 SQL
// 只准写成上面那组常量，不准在函数里就地拼。
func Queries() []string {
	queries := []string{
		sqlSelectCombo, sqlInsertSession, sqlSelectByID, sqlSelectAll, sqlSelectIDs,
		sqlSelectPayloads, sqlSelectNextSeq, sqlInsertEvent, sqlTouch, sqlLockSession,
	}
	return append(queries, schemaStatements()...)
}

// Open 打开库并建表。地址为空就用默认的 SQLite 文件。
//
//	""                                     <Home>/reassay.db
//	<文件路径>                              SQLite
//	postgres://user:pass@host/db?sslmode=  PostgreSQL
func Open(url string) (*Store, error) {
	if isPostgresURL(url) {
		return openPostgres(url)
	}
	path, err := databasePath(url)
	if err != nil {
		return nil, err
	}
	if url == "" {
		// 默认库的目录可能还不存在（比如 REASSAY_HOME 指到一个新目录）。
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, err
		}
	}
	db, err := sql.Open(sqliteDriver, sqliteDSN(path))
	if err != nil {
		return nil, err
	}
	if err := configure(db); err != nil {
		db.Close()
		return nil, err
	}
	// 占位符原样用：SQLite 认 ?。写锁靠 DSN 的 _txlock=immediate，不用另加锁。
	return prepareStore(db, func(query string) string { return query }, "")
}

// prepareStore 是两种库共用的收尾：建表，交给调用方用。
func prepareStore(db *sql.DB, rebind func(string) string, lock string) (*Store, error) {
	for _, statement := range schemaStatements() {
		if _, err := db.Exec(statement); err != nil {
			db.Close()
			return nil, err
		}
	}
	return &Store{db: db, rebind: rebind, lock: lock}, nil
}

// Close 关掉底层连接池。
func (s *Store) Close() error { return s.db.Close() }

// databasePath 把库地址翻成文件路径。只收文件路径，不收连接串。
func databasePath(url string) (string, error) {
	if url == "" {
		return filepath.Join(Home(), "reassay.db"), nil
	}
	lower := strings.ToLower(url)
	if strings.HasPrefix(lower, "sqlite:") || strings.Contains(url, "://") {
		return "", fmt.Errorf("不认识的库地址：%s（只接受文件路径）", url)
	}
	return url, nil
}

// Resume 找该 (provider, model, project) 里最后写过的会话；没有就新建一段。
func (s *Store) Resume(cwd, provider, model string) (*Session, error) {
	project := ProjectKey(cwd)
	row := s.db.QueryRow(s.q(sqlSelectCombo), provider, model, project)
	session, err := scanSession(s, row)
	if err == nil {
		if err := s.loadEvents(session); err != nil {
			return nil, err
		}
		return session, nil
	}
	if err != sql.ErrNoRows {
		return nil, err
	}

	id, err := s.nextID()
	if err != nil {
		return nil, err
	}
	now := time.Now().UnixMilli()
	for attempt := 0; ; attempt++ {
		session = &Session{
			Header: Header{
				Type: "session", Version: version, ID: id, Project: project,
				Cwd: cwd, Provider: provider, Model: model, CreatedAt: now,
			},
			store: s,
		}
		_, err = s.db.Exec(s.q(sqlInsertSession),
			id, provider, model, project, cwd, now, now)
		if err == nil {
			return session, nil
		}
		// 两个进程同时新建会话时会撞 id；重取一次编号就够了。
		if attempt == 0 && isUnique(err) {
			if id, err = s.nextID(); err == nil {
				continue
			}
		}
		return nil, err
	}
}

// Load 按 id 找一段会话（在所有工程里找）。
func (s *Store) Load(id string) (*Session, error) {
	row := s.db.QueryRow(s.q(sqlSelectByID), id)
	session, err := scanSession(s, row)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("没有名为 %s 的会话", id)
	}
	if err != nil {
		return nil, err
	}
	if err := s.loadEvents(session); err != nil {
		return nil, err
	}
	return session, nil
}

// List 列出全部会话，按开始时间排序。
func (s *Store) List() ([]*Session, error) {
	rows, err := s.db.Query(s.q(sqlSelectAll))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*Session
	for rows.Next() {
		session, err := scanSession(s, rows)
		if err != nil {
			return nil, err
		}
		out = append(out, session)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, session := range out {
		if err := s.loadEvents(session); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// Append 追加一批事件：一个事务里补齐 seq、插事件、更新 updated_at。
//
// SQLite 的写事务一开始就拿写锁（连接串里的 _txlock=immediate），
// 第二个写者会在 busy_timeout 里等，不会拿到同一个 seq。
func (s *Store) Append(session *Session, events ...Event) error {
	if len(events) == 0 {
		return nil
	}
	now := time.Now().UnixMilli()
	prepared := make([]Event, len(events))
	for i, ev := range events {
		if ev.Type == "" {
			ev.Type = "message"
		}
		if ev.Time == 0 {
			ev.Time = now
		}
		prepared[i] = ev
	}

	ctx := context.Background()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			tx.Rollback()
		}
	}()

	// 分配 seq 之前先把这个会话锁住：两个事务同时读到同一个 max(seq)
	// 就会同时插同一个 seq，第二个撞主键。SQLite 靠 _txlock=immediate
	// 在事务开头就拿了写锁，这一句是给 PostgreSQL 的。
	if s.lock != "" {
		var locked string
		if err := tx.QueryRowContext(ctx, s.q(s.lock), session.ID()).Scan(&locked); err != nil {
			return err
		}
	}

	var next int64
	if err := tx.QueryRowContext(ctx, s.q(sqlSelectNextSeq), session.ID()).Scan(&next); err != nil {
		return err
	}
	for i := range prepared {
		prepared[i].Seq = next + int64(i)
		payload, err := json.Marshal(prepared[i])
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, s.q(sqlInsertEvent),
			session.ID(), prepared[i].Seq, prepared[i].Time, prepared[i].Type,
			prepared[i].Dir, prepared[i].Role, prepared[i].FsSeq, prepared[i].FsGroup,
			string(payload)); err != nil {
			return err
		}
	}
	result, err := tx.ExecContext(ctx, s.q(sqlTouch), now, session.ID())
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err == nil && n == 0 {
		return fmt.Errorf("没有名为 %s 的会话", session.ID())
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	committed = true
	session.Events = append(session.Events, prepared...)
	return nil
}

// scanSession 从一行头里拼出 Session。*sql.Row 与 *sql.Rows 都能用。
func scanSession(store *Store, row interface{ Scan(dest ...any) error }) (*Session, error) {
	var header Header
	if err := row.Scan(&header.ID, &header.Provider, &header.Model, &header.Project,
		&header.Cwd, &header.CreatedAt); err != nil {
		return nil, err
	}
	header.Type = "session"
	header.Version = version
	return &Session{Header: header, store: store}, nil
}

// loadEvents 按 seq 顺序把 payload 还原成事件。
func (s *Store) loadEvents(session *Session) error {
	rows, err := s.db.Query(s.q(sqlSelectPayloads), session.ID())
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var payload string
		if err := rows.Scan(&payload); err != nil {
			return err
		}
		var ev Event
		if err := json.Unmarshal([]byte(payload), &ev); err != nil {
			return fmt.Errorf("会话 %s 的事件不是合法 JSON：%w", session.ID(), err)
		}
		session.Events = append(session.Events, ev)
	}
	return rows.Err()
}

// nextID 给新会话编号：全部会话里最大的 s<N> 再加一。
func (s *Store) nextID() (string, error) {
	rows, err := s.db.Query(s.q(sqlSelectIDs))
	if err != nil {
		return "", err
	}
	defer rows.Close()

	max := 0
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return "", err
		}
		if n, err := strconv.Atoi(strings.TrimPrefix(id, "s")); err == nil && n > max {
			max = n
		}
	}
	if err := rows.Err(); err != nil {
		return "", err
	}
	return "s" + strconv.Itoa(max+1), nil
}

// Append 追加一批事件，走的是 Store 那个事务。
func (s *Session) Append(events ...Event) error {
	if s.store == nil {
		return fmt.Errorf("会话没有库")
	}
	return s.store.Append(s, events...)
}

// History 是这段会话已有的全部事件。
func (s *Session) History() []Event { return s.Events }

// Messages 是能重建成 prompt 的事件：只有 message。
// todo / notice 是会话的旁注，不参与重建。
func (s *Session) Messages() []Event {
	out := make([]Event, 0, len(s.Events))
	for _, ev := range s.Events {
		if ev.Type == "message" {
			out = append(out, ev)
		}
	}
	return out
}

// Reads 是这段会话里所有读事件。读是会话的观察，不是世界状态，
// 所以它不参与重建、也不参与撤销。
func (s *Session) Reads() []ReadRef {
	out := make([]ReadRef, 0, len(s.Events))
	for _, ev := range s.Events {
		if ev.Type == "read" && ev.Read != nil {
			out = append(out, *ev.Read)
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

// Summarize 汇总一段会话。按加载出来的事件算，不查库聚合。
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

// Home 是默认库路径与 .env 查找的根。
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

// ProjectKey 把工程目录编成一个标识（照 DSH 的 projectKey）：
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

// Root 从 dir 往上找第一个带 .env 的目录，当作工程根；找不到就返回 dir 本身。
// 只用来找 .env，库的位置与它无关。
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
