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

const version = 1

type Event struct {
	Seq  int64  `json:"seq"`
	Type string `json:"type"`
	Time int64  `json:"time"`

	Dir string `json:"dir,omitempty"`

	ID     string `json:"id,omitempty"`
	Parent string `json:"parent,omitempty"`

	Role    string `json:"role,omitempty"`
	Content string `json:"content,omitempty"`

	Ms         int `json:"ms,omitempty"`
	TTFTMs     int `json:"ttft_ms,omitempty"`
	Input      int `json:"input,omitempty"`
	Cached     int `json:"cached,omitempty"`
	CacheWrite int `json:"cache_write,omitempty"`
	Output     int `json:"output,omitempty"`

	FsSeq     int64     `json:"fs_seq,omitempty"`
	FsChanged []string  `json:"fs_changed,omitempty"`
	FsGroup   string    `json:"fs_group,omitempty"`
	FsAtoms   []AtomRef `json:"fs_atoms,omitempty"`

	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`

	Items []TodoItem `json:"items,omitempty"`

	Read *ReadRef `json:"read,omitempty"`
}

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

type TodoItem struct {
	Content string `json:"content"`
	Status  string `json:"status"`
}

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

type Header struct {
	Type      string `json:"type"`
	Version   int    `json:"version"`
	ID        string `json:"id"`
	Project   string `json:"project"`
	Cwd       string `json:"cwd"`
	Provider  string `json:"provider"`
	Model     string `json:"model"`
	CreatedAt int64  `json:"created_at"`
}

type ToolCall struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type AtomRef struct {
	Stage   int   `json:"stage"`
	Seq     int64 `json:"seq,omitempty"`
	Exit    int   `json:"exit"`
	Skipped bool  `json:"skipped,omitempty"`
}

type Session struct {
	Header Header
	Events []Event
	store  *Store
}

func (s *Session) ID() string { return s.Header.ID }

type Store struct {
	db     *sql.DB
	rebind func(string) string
	lock   string
}

func (s *Store) q(query string) string { return s.rebind(query) }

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
	sqlTouch = `update sessions set updated_at = ? where id = ?`

	sqlLockSession = `select id from sessions where id = ? for update`
)

func schemaStatements() []string {
	var statements []string
	for _, statement := range strings.Split(schema, ";") {
		if statement = strings.TrimSpace(statement); statement != "" {
			statements = append(statements, statement)
		}
	}
	return statements
}

func Queries() []string {
	queries := []string{
		sqlSelectCombo, sqlInsertSession, sqlSelectByID, sqlSelectAll, sqlSelectIDs,
		sqlSelectPayloads, sqlSelectNextSeq, sqlInsertEvent, sqlTouch, sqlLockSession,
	}
	return append(queries, schemaStatements()...)
}

func Open(url string) (*Store, error) {
	if isPostgresURL(url) {
		return openPostgres(url)
	}
	path, err := databasePath(url)
	if err != nil {
		return nil, err
	}
	if url == "" {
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
	return prepareStore(db, func(query string) string { return query }, "")
}

func prepareStore(db *sql.DB, rebind func(string) string, lock string) (*Store, error) {
	for _, statement := range schemaStatements() {
		if _, err := db.Exec(statement); err != nil {
			db.Close()
			return nil, err
		}
	}
	return &Store{db: db, rebind: rebind, lock: lock}, nil
}

func (s *Store) Close() error { return s.db.Close() }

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
		if attempt == 0 && isUnique(err) {
			if id, err = s.nextID(); err == nil {
				continue
			}
		}
		return nil, err
	}
}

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

func (s *Session) Append(events ...Event) error {
	if s.store == nil {
		return fmt.Errorf("会话没有库")
	}
	return s.store.Append(s, events...)
}

func (s *Session) History() []Event { return s.Events }

func (s *Session) Messages() []Event {
	out := make([]Event, 0, len(s.Events))
	for _, ev := range s.Events {
		if ev.Type == "message" {
			out = append(out, ev)
		}
	}
	return out
}

func (s *Session) Reads() []ReadRef {
	out := make([]ReadRef, 0, len(s.Events))
	for _, ev := range s.Events {
		if ev.Type == "read" && ev.Read != nil {
			out = append(out, *ev.Read)
		}
	}
	return out
}

func (s *Session) LastFsSeq() int64 {
	var max int64
	for _, ev := range s.Events {
		if ev.FsSeq > max {
			max = ev.FsSeq
		}
	}
	return max
}

func (s *Session) LastTodo() ([]TodoItem, bool) {
	for index := len(s.Events) - 1; index >= 0; index-- {
		if s.Events[index].Type == "todo" {
			return s.Events[index].Items, true
		}
	}
	return nil, false
}

type Summary struct {
	Session  string
	Provider string
	Model    string
	Cwd      string
	Turns    int
	Input    int
	Cached   int
	Output   int
	TTFTMs   int
	Ms       int
	Last     time.Time
}

func Summarize(session *Session) Summary {
	summary := Summary{
		Session:  session.Header.ID,
		Provider: session.Header.Provider,
		Model:    session.Header.Model,
		Cwd:      session.Header.Cwd,
	}
	for _, ev := range session.Events {
		summary.Last = time.UnixMilli(ev.Time)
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

func NewID() string {
	var bytes [4]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 16)[:8]
	}
	return hex.EncodeToString(bytes[:])
}

func LastID(events []Event) string {
	for index := len(events) - 1; index >= 0; index-- {
		if events[index].ID != "" {
			return events[index].ID
		}
	}
	return ""
}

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

func ProjectKey(cwd string) string {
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
