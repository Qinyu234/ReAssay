package store

import "database/sql"

func (s *Session) ID() string {
	return s.Header.ID
}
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

func (s *Store) q(query string) string {
	return s.rebind(query)
}

const schema = "\ncreate table if not exists sessions(\n  id text primary key," +
	"\n  provider text not null,\n  model text not null,\n  project " +
	"text not null default '',\n  cwd text not null default '',\n  " +
	"created_at bigint not null,\n  updated_at bigint not null def" +
	"ault 0\n);\ncreate index if not exists sessions_combo on sessi" +
	"ons(provider, model, project, updated_at desc);\ncreate index" +
	" if not exists sessions_order on sessions(updated_at desc, c" +
	"reated_at desc);\n\ncreate table if not exists events(\n  sessi" +
	"on_id text not null,\n  seq bigint not null,\n  time bigint no" +
	"t null default 0,\n  type text not null default 'message',\n  " +
	"dir text not null default '',\n  role text not null default '" +
	"',\n  id text not null default '',\n  fs_seq bigint not null d" +
	"efault 0,\n  fs_group text not null default '',\n  search_text" +
	" text not null default '',\n  payload text not null default '" +
	"{}',\n  primary key (session_id, seq)\n);\ncreate index if not " +
	"exists events_by_fs on events(fs_group);\n\ncreate table if no" +
	"t exists session_meta(\n  session_id text primary key,\n  pare" +
	"nt text not null default '',\n  root text not null default ''" +
	",\n  depth int not null default 0,\n  kind text not null defau" +
	"lt 'root'\n);\ncreate index if not exists session_meta_parent " + "on session_meta(parent);\n"

const (
	sqlSessionColumns = "s.id, s.provider, s.model, s.project, s.cwd, s.created_at,\nc" +
		"oalesce(m.parent, ''), coalesce(m.root, s.id), coalesce(m.de" + "pth, 0), coalesce(m.kind, 'root')"

	sqlSessionFrom = `from sessions s left join session_meta m on m.session_id = s.id`
	sqlSelectCombo = `select ` + sqlSessionColumns + ` ` +
		sqlSessionFrom + ("\nwhere s.provider = ? and s.model = ? and s.project = ?\norde" +
		"r by s.updated_at desc, s.created_at desc limit 1")

	sqlInsertSession = "insert into sessions(id, provider, model, project, cwd, crea" +
		"ted_at, updated_at)\nvalues(?, ?, ?, ?, ?, ?, ?)"

	sqlSelectByID     = `select ` + sqlSessionColumns + ` ` + sqlSessionFrom + ` where s.id = ?`
	sqlSelectAll      = `select ` + sqlSessionColumns + ` ` + sqlSessionFrom + ` order by s.created_at, s.id`
	sqlSelectIDs      = `select id from sessions`
	sqlSearchSessions = `select ` + sqlSessionColumns + ` ` +
		sqlSessionFrom + ("\nwhere instr(reassay_fold(s.id), ?) > 0\n   or instr(reassay_" +
		"fold(s.project), ?) > 0\n   or instr(reassay_fold(s.cwd), ?) " +
		"> 0\n   or instr(reassay_fold(coalesce(m.parent, '')), ?) > 0" +
		"\n   or instr(reassay_fold(coalesce(m.root, s.id)), ?) > 0\n  " +
		" or instr(reassay_fold(coalesce(m.kind, 'root')), ?) > 0\n   " +
		"or exists(select 1 from events e where e.session_id = s.id a" +
		"nd instr(e.search_text, ?) > 0)\norder by s.updated_at desc, " + "s.created_at desc, s.rowid desc limit ?")

	sqlInsertMeta = "insert into session_meta(session_id, parent, root, depth, ki" + "nd)\nvalues(?, ?, ?, ?, ?)"

	sqlSelectParentRoot = `select coalesce(m.root, s.id) ` + sqlSessionFrom + ` where s.id = ?`
	sqlSelectChildren   = `select ` + sqlSessionColumns + ` ` + sqlSessionFrom + `
where m.parent = ? order by s.created_at, s.id`
	sqlSelectPayloads = `select payload from events where session_id = ? order by seq`
	sqlSelectNextSeq  = `select coalesce(max(seq), -1) + 1 from events where session_id = ?`
	sqlCountKill      = `select count(*) from events where session_id = ? and type = 'kill'`
	sqlInsertEvent    = "insert into events(session_id, seq, time, type, dir, role, i" +
		"d, fs_seq, fs_group, search_text, payload)\nvalues(?, ?, ?, ?" + ", ?, ?, ?, ?, ?, ?, ?)"

	sqlTouch       = `update sessions set updated_at = ? where id = ?`
	sqlLockSession = `select id from sessions where id = ? for update`
)
