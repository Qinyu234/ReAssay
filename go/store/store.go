package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const version = 1

var ErrKilled = errors.New("the session has already been killed")

type Event struct {
	Seq  int64  `json:"seq"`
	Type string `json:"type"`
	Time int64  `json:"time"`

	Dir string `json:"dir,omitempty"`

	ID     string `json:"id,omitempty"`
	Parent string `json:"parent,omitempty"`
	UserID string `json:"user_id,omitempty"`

	BaseSeq       int64  `json:"base_seq,omitempty"`
	RequestDigest string `json:"request_digest,omitempty"`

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

	Configuration         string     `json:"configuration,omitempty"`
	ConfigurationRevision int64      `json:"configuration_revision,omitempty"`
	ConfigurationDigest   string     `json:"config_digest,omitempty"`
	ContextDigest         string     `json:"context_digest,omitempty"`
	PrefixDigest          string     `json:"prefix_digest,omitempty"`
	Operation             *Operation `json:"operation,omitempty"`

	TraceID      string   `json:"trace_id,omitempty"`
	SpanID       string   `json:"span_id,omitempty"`
	Reasoning    int      `json:"reasoning,omitempty"`
	CostUSD      float64  `json:"cost_usd,omitempty"`
	PriceVersion string   `json:"price_version,omitempty"`
	Priced       *bool    `json:"priced,omitempty"`
	Compact      *Compact `json:"compact,omitempty"`

	Child   string `json:"child,omitempty"`
	Depth   int    `json:"depth,omitempty"`
	Persona string `json:"persona,omitempty"`

	PersonaRevision int64    `json:"persona_revision,omitempty"`
	PersonaDigest   string   `json:"persona_digest,omitempty"`
	Tools           []string `json:"tools,omitempty"`

	Capability string `json:"capability,omitempty"`
	Warning    string `json:"warning,omitempty"`
}

type Compact struct {
	FromSeq  int    `json:"from_seq"`
	ToSeq    int    `json:"to_seq"`
	KeepLast int    `json:"keep_last"`
	Summary  string `json:"summary"`
}

type Operation struct {
	ID              string   `json:"id"`
	Kind            string   `json:"kind"`
	Tool            string   `json:"tool"`
	Path            string   `json:"path,omitempty"`
	Command         string   `json:"command,omitempty"`
	Reversibility   string   `json:"reversibility"`
	Writes          bool     `json:"writes,omitempty"`
	NeedsCheckpoint bool     `json:"needs_checkpoint,omitempty"`
	Residuals       []string `json:"residuals,omitempty"`
	Reason          string   `json:"reason,omitempty"`
	Denied          bool     `json:"denied,omitempty"`
	TraceID         string   `json:"trace_id,omitempty"`
	SpanID          string   `json:"span_id,omitempty"`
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
	Parent    string `json:"parent"`
	Root      string `json:"root"`
	Depth     int    `json:"depth"`
	Kind      string `json:"kind"`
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

func (s *Session) Killed() bool {
	for _, event := range s.Events {
		if event.Type == "kill" {
			return true
		}
	}
	return false
}

func (s *Session) Kill(reason string) error {
	if s.Killed() {
		return ErrKilled
	}
	return s.Append(Event{Type: "kill", Dir: "out", Content: reason})
}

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
create index if not exists sessions_order on sessions(updated_at desc, created_at desc);

create table if not exists events(
  session_id text not null,
  seq bigint not null,
  time bigint not null default 0,
  type text not null default 'message',
  dir text not null default '',
  role text not null default '',
  id text not null default '',
  fs_seq bigint not null default 0,
  fs_group text not null default '',
  search_text text not null default '',
  payload text not null default '{}',
  primary key (session_id, seq)
);
create index if not exists events_by_fs on events(fs_group);

create table if not exists session_meta(
  session_id text primary key,
  parent text not null default '',
  root text not null default '',
  depth int not null default 0,
  kind text not null default 'root'
);
create index if not exists session_meta_parent on session_meta(parent);
`

const (
	sqlSessionColumns = `s.id, s.provider, s.model, s.project, s.cwd, s.created_at,
coalesce(m.parent, ''), coalesce(m.root, s.id), coalesce(m.depth, 0), coalesce(m.kind, 'root')`
	sqlSessionFrom = `from sessions s left join session_meta m on m.session_id = s.id`

	sqlSelectCombo = `select ` + sqlSessionColumns + ` ` + sqlSessionFrom + `
where s.provider = ? and s.model = ? and s.project = ?
order by s.updated_at desc, s.created_at desc limit 1`
	sqlInsertSession = `insert into sessions(id, provider, model, project, cwd, created_at, updated_at)
values(?, ?, ?, ?, ?, ?, ?)`
	sqlSelectByID     = `select ` + sqlSessionColumns + ` ` + sqlSessionFrom + ` where s.id = ?`
	sqlSelectAll      = `select ` + sqlSessionColumns + ` ` + sqlSessionFrom + ` order by s.created_at, s.id`
	sqlSelectIDs      = `select id from sessions`
	sqlSearchSessions = `select ` + sqlSessionColumns + ` ` + sqlSessionFrom + `
where instr(reassay_fold(s.id), ?) > 0
   or instr(reassay_fold(s.project), ?) > 0
   or instr(reassay_fold(s.cwd), ?) > 0
   or instr(reassay_fold(coalesce(m.parent, '')), ?) > 0
   or instr(reassay_fold(coalesce(m.root, s.id)), ?) > 0
   or instr(reassay_fold(coalesce(m.kind, 'root')), ?) > 0
   or exists(select 1 from events e where e.session_id = s.id and instr(e.search_text, ?) > 0)
order by s.updated_at desc, s.created_at desc, s.rowid desc limit ?`

	sqlInsertMeta = `insert into session_meta(session_id, parent, root, depth, kind)
values(?, ?, ?, ?, ?)`
	sqlSelectParentRoot = `select coalesce(m.root, s.id) ` + sqlSessionFrom + ` where s.id = ?`
	sqlSelectChildren   = `select ` + sqlSessionColumns + ` ` + sqlSessionFrom + `
where m.parent = ? order by s.created_at, s.id`

	sqlSelectPayloads = `select payload from events where session_id = ? order by seq`
	sqlSelectNextSeq  = `select coalesce(max(seq), -1) + 1 from events where session_id = ?`
	sqlCountKill      = `select count(*) from events where session_id = ? and type = 'kill'`
	sqlInsertEvent    = `insert into events(session_id, seq, time, type, dir, role, id, fs_seq, fs_group, search_text, payload)
values(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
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
		sqlInsertMeta, sqlSelectParentRoot, sqlSelectChildren,
		sqlSelectPayloads, sqlSelectNextSeq, sqlCountKill, sqlInsertEvent, sqlTouch, sqlLockSession,
		sqlSearchSessions,
	}
	return append(queries, schemaStatements()...)
}

func Open(url string) (*Store, error) {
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
	if err := ensureSearchText(db); err != nil {
		db.Close()
		return nil, err
	}
	if err := ensureEventIDs(db); err != nil {
		db.Close()
		return nil, err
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
		return "", fmt.Errorf("unrecognized database URL: %s (only file paths are accepted)", url)
	}
	return url, nil
}

func (s *Store) Create(cwd, provider, model string) (*Session, error) {
	if err := validateSession(provider, model); err != nil {
		return nil, err
	}
	return s.insertSession(cwd, provider, model)
}

type sessionMeta struct {
	parent string
	root   string
	depth  int
	kind   string
}

func (s *Store) insertSession(cwd, provider, model string) (*Session, error) {
	meta := sessionMeta{kind: "root"}
	return s.insertSessionWithMeta(cwd, provider, model, &meta, nil)
}

func (s *Store) insertSessionWithMeta(
	cwd, provider, model string,
	meta *sessionMeta,
	prepare func(context.Context, *sql.Tx) error,
) (*Session, error) {
	project := ProjectKey(cwd)
	now := time.Now().UnixMilli()
	for attempt := 0; ; attempt++ {
		id, err := s.nextID()
		if err != nil {
			return nil, err
		}
		session, err := s.tryInsertSession(project, cwd, provider, model, id, now, meta, prepare)
		if err == nil {
			return session, nil
		}
		if attempt == 0 && isUnique(err) {
			continue
		}
		return nil, err
	}
}

func (s *Store) tryInsertSession(
	project, cwd, provider, model, id string,
	now int64,
	meta *sessionMeta,
	prepare func(context.Context, *sql.Tx) error,
) (*Session, error) {
	ctx := context.Background()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	committed := false
	defer func() {
		if !committed {
			tx.Rollback()
		}
	}()

	if prepare != nil {
		if err := prepare(ctx, tx); err != nil {
			return nil, err
		}
	}
	current := *meta
	if current.root == "" {
		current.root = id
	}
	if current.kind == "" {
		current.kind = "root"
	}

	session := &Session{
		Header: Header{
			Type: "session", Version: version, ID: id, Project: project,
			Cwd: cwd, Provider: provider, Model: model, CreatedAt: now,
			Parent: current.parent, Root: current.root, Depth: current.depth, Kind: current.kind,
		},
		store: s,
	}
	if _, err := tx.ExecContext(ctx, s.q(sqlInsertSession),
		id, provider, model, project, cwd, now, now); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, s.q(sqlInsertMeta),
		id, current.parent, current.root, current.depth, current.kind); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	committed = true
	return session, nil
}

func validateSession(provider, model string) error {
	if strings.TrimSpace(provider) == "" {
		return errors.New("provider must not be empty")
	}
	if strings.TrimSpace(model) == "" {
		return errors.New("model must not be empty")
	}
	return nil
}

func (s *Store) CreateChild(cwd, provider, model, parent string, depth int) (*Session, error) {
	if err := validateSession(provider, model); err != nil {
		return nil, err
	}
	if strings.TrimSpace(parent) == "" {
		return nil, errors.New("parent must not be empty")
	}
	if depth < 0 {
		return nil, errors.New("depth must not be negative")
	}
	meta := sessionMeta{parent: parent, depth: depth, kind: "subagent"}
	prepare := func(ctx context.Context, tx *sql.Tx) error {
		if s.lock != "" {
			var locked string
			if err := tx.QueryRowContext(ctx, s.q(s.lock), parent).Scan(&locked); err != nil {
				if err == sql.ErrNoRows {
					return fmt.Errorf("no session named %s", parent)
				}
				return err
			}
		}
		var root string
		if err := tx.QueryRowContext(ctx, s.q(sqlSelectParentRoot), parent).Scan(&root); err != nil {
			if err == sql.ErrNoRows {
				return fmt.Errorf("no session named %s", parent)
			}
			return err
		}
		var kills int
		if err := tx.QueryRowContext(ctx, s.q(sqlCountKill), parent).Scan(&kills); err != nil {
			return err
		}
		if kills > 0 {
			return ErrKilled
		}
		if root == "" {
			root = parent
		}
		meta.root = root
		return nil
	}
	return s.insertSessionWithMeta(cwd, provider, model, &meta, prepare)
}

func (s *Store) Children(parent string) ([]*Session, error) {
	if strings.TrimSpace(parent) == "" {
		return []*Session{}, nil
	}
	rows, err := s.db.Query(s.q(sqlSelectChildren), parent)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	sessions := []*Session{}
	for rows.Next() {
		session, err := scanSession(s, rows)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, session)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, session := range sessions {
		if err := s.loadEvents(session); err != nil {
			return nil, err
		}
	}
	return sessions, nil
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

	return s.insertSession(cwd, provider, model)
}

func (s *Store) Load(id string) (*Session, error) {
	row := s.db.QueryRow(s.q(sqlSelectByID), id)
	session, err := scanSession(s, row)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("no session named %s", id)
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

func (s *Store) Search(query string, limit int) ([]*Session, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, errors.New("search query must not be empty")
	}
	if utf8.RuneCountInString(query) > 256 {
		return nil, errors.New("search query must not exceed 256 characters")
	}
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	folded := foldText(query)
	rows, err := s.db.Query(s.q(sqlSearchSessions), folded, folded, folded, folded, folded, folded, folded, limit)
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
	if err := s.loadManyEvents(out); err != nil {
		return nil, err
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

	var kills int
	if err := tx.QueryRowContext(ctx, s.q(sqlCountKill), session.ID()).Scan(&kills); err != nil {
		return err
	}
	if kills > 0 {
		return ErrKilled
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
			prepared[i].Dir, prepared[i].Role, prepared[i].ID, prepared[i].FsSeq, prepared[i].FsGroup,
			searchText(payload), string(payload)); err != nil {
			return err
		}
	}
	result, err := tx.ExecContext(ctx, s.q(sqlTouch), now, session.ID())
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err == nil && n == 0 {
		return fmt.Errorf("no session named %s", session.ID())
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
		&header.Cwd, &header.CreatedAt, &header.Parent, &header.Root, &header.Depth,
		&header.Kind); err != nil {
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
			return fmt.Errorf("events for session %s are not valid JSON: %w", session.ID(), err)
		}
		session.Events = append(session.Events, ev)
	}
	return rows.Err()
}

func (s *Store) loadManyEvents(sessions []*Session) error {
	if len(sessions) == 0 {
		return nil
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(sessions)), ",")
	args := make([]any, 0, len(sessions))
	byID := make(map[string]*Session, len(sessions))
	for _, session := range sessions {
		args = append(args, session.ID())
		byID[session.ID()] = session
	}
	rows, err := s.db.Query(`select session_id, payload from events where session_id in (`+placeholders+`) order by session_id, seq`, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id, payload string
		if err := rows.Scan(&id, &payload); err != nil {
			return err
		}
		var event Event
		if err := json.Unmarshal([]byte(payload), &event); err != nil {
			return fmt.Errorf("events for session %s are not valid JSON: %w", id, err)
		}
		byID[id].Events = append(byID[id].Events, event)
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
		return fmt.Errorf("the session has no store")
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
