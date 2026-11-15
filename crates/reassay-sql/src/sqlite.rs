use crate::schema::migrate_statements_sqlite;
use crate::{body_instruction_sql, EventStore};
use reassay::record::{entry_hash, escape_field, Record, GENESIS_HASH};
use reassay::sql_subset::{render, SafeSql};
use rusqlite::{params, Connection, OptionalExtension};
use std::io;
use std::path::Path;

pub struct SqliteStore {
    conn: Connection,
}

impl SqliteStore {
    pub fn open(path: impl AsRef<Path>) -> io::Result<Self> {
        let conn = Connection::open(path.as_ref()).map_err(sqlite_err)?;
        let mut store = Self { conn };
        store.migrate()?;
        Ok(store)
    }

    pub fn open_in_memory() -> io::Result<Self> {
        let conn = Connection::open_in_memory().map_err(sqlite_err)?;
        let mut store = Self { conn };
        store.migrate()?;
        Ok(store)
    }

    fn migrate(&mut self) -> io::Result<()> {
        for stmt in migrate_statements_sqlite() {
            self.conn.execute(&stmt, []).map_err(sqlite_err)?;
        }
        Ok(())
    }

    fn plan_inverse(&self, stmt: &SafeSql) -> io::Result<SafeSql> {
        match stmt {
            SafeSql::InsertMeta { key, .. } => Ok(SafeSql::DeleteMeta { key: key.clone() }),
            SafeSql::InsertTrait { .. } => {
                // id unknown until after insert — placeholder replaced in exec
                Ok(SafeSql::DeleteTrait { id: -1 })
            }
            SafeSql::UpdateMeta { key, .. } => {
                let prior: String = self
                    .conn
                    .query_row(
                        "SELECT value_json FROM profile_meta WHERE key = ?1",
                        params![key],
                        |r| r.get(0),
                    )
                    .map_err(|_| not_found("profile_meta row missing for UPDATE inverse"))?;
                Ok(SafeSql::UpdateMeta {
                    key: key.clone(),
                    value_json: prior,
                })
            }
            SafeSql::UpdateTrait {
                id,
                score,
                evidence_json,
            } => {
                let (prior_score, prior_ev): (Option<f64>, String) = self
                    .conn
                    .query_row(
                        "SELECT score, evidence_json FROM profile_trait WHERE id = ?1",
                        params![id],
                        |r| Ok((r.get(0)?, r.get(1)?)),
                    )
                    .map_err(|_| not_found("profile_trait row missing for UPDATE inverse"))?;
                Ok(SafeSql::UpdateTrait {
                    id: *id,
                    score: if score.is_some() {
                        Some(prior_score)
                    } else {
                        None
                    },
                    evidence_json: if evidence_json.is_some() {
                        Some(prior_ev)
                    } else {
                        None
                    },
                })
            }
            SafeSql::DeleteMeta { key } => {
                let prior: String = self
                    .conn
                    .query_row(
                        "SELECT value_json FROM profile_meta WHERE key = ?1",
                        params![key],
                        |r| r.get(0),
                    )
                    .map_err(|_| not_found("profile_meta row missing for DELETE inverse"))?;
                Ok(SafeSql::InsertMeta {
                    key: key.clone(),
                    value_json: prior,
                })
            }
            SafeSql::DeleteTrait { id } => {
                let (name, score, evidence_json): (String, Option<f64>, String) = self
                    .conn
                    .query_row(
                        "SELECT name, score, evidence_json FROM profile_trait WHERE id = ?1",
                        params![id],
                        |r| Ok((r.get(0)?, r.get(1)?, r.get(2)?)),
                    )
                    .map_err(|_| not_found("profile_trait row missing for DELETE inverse"))?;
                // inverse insert cannot restore same id via subset INSERT — record DeleteTrait
                // inverse as InsertTrait + note: id may change on redo. For strict id restore
                // we emit a synthetic Update path: store as InsertTrait (new id) is weaker.
                // Prefer: inverse = insert with same fields; verify uses content equality.
                let _ = id;
                Ok(SafeSql::InsertTrait {
                    name,
                    score,
                    evidence_json,
                })
            }
        }
    }

    fn exec_stmt(&self, stmt: &SafeSql) -> io::Result<Option<i64>> {
        match stmt {
            SafeSql::InsertMeta { key, value_json } => {
                self.conn
                    .execute(
                        "INSERT INTO profile_meta (key, value_json) VALUES (?1, ?2)",
                        params![key, value_json],
                    )
                    .map_err(sqlite_err)?;
                Ok(None)
            }
            SafeSql::InsertTrait {
                name,
                score,
                evidence_json,
            } => {
                self.conn
                    .execute(
                        "INSERT INTO profile_trait (name, score, evidence_json) VALUES (?1, ?2, ?3)",
                        params![name, score, evidence_json],
                    )
                    .map_err(sqlite_err)?;
                let id = self.conn.last_insert_rowid();
                Ok(Some(id))
            }
            SafeSql::UpdateMeta { key, value_json } => {
                let n = self
                    .conn
                    .execute(
                        "UPDATE profile_meta SET value_json = ?1 WHERE key = ?2",
                        params![value_json, key],
                    )
                    .map_err(sqlite_err)?;
                if n != 1 {
                    return Err(not_found("UPDATE profile_meta affected != 1"));
                }
                Ok(None)
            }
            SafeSql::UpdateTrait {
                id,
                score,
                evidence_json,
            } => {
                match (score, evidence_json) {
                    (Some(s), Some(e)) => {
                        self.conn
                            .execute(
                                "UPDATE profile_trait SET score = ?1, evidence_json = ?2 WHERE id = ?3",
                                params![s, e, id],
                            )
                            .map_err(sqlite_err)?;
                    }
                    (Some(s), None) => {
                        self.conn
                            .execute(
                                "UPDATE profile_trait SET score = ?1 WHERE id = ?2",
                                params![s, id],
                            )
                            .map_err(sqlite_err)?;
                    }
                    (None, Some(e)) => {
                        self.conn
                            .execute(
                                "UPDATE profile_trait SET evidence_json = ?1 WHERE id = ?2",
                                params![e, id],
                            )
                            .map_err(sqlite_err)?;
                    }
                    (None, None) => return Err(invalid("empty UPDATE")),
                }
                Ok(None)
            }
            SafeSql::DeleteMeta { key } => {
                let n = self
                    .conn
                    .execute("DELETE FROM profile_meta WHERE key = ?1", params![key])
                    .map_err(sqlite_err)?;
                if n != 1 {
                    return Err(not_found("DELETE profile_meta affected != 1"));
                }
                Ok(None)
            }
            SafeSql::DeleteTrait { id } => {
                let n = self
                    .conn
                    .execute("DELETE FROM profile_trait WHERE id = ?1", params![id])
                    .map_err(sqlite_err)?;
                if n != 1 {
                    return Err(not_found("DELETE profile_trait affected != 1"));
                }
                Ok(None)
            }
        }
    }
}

impl EventStore for SqliteStore {
    fn append(&mut self, kind: &str, body_json: &str, project_id: Option<&str>) -> io::Result<u64> {
        self.conn
            .execute(
                "INSERT INTO log_record (kind, project_id, body_json) VALUES (?1, ?2, ?3)",
                params![kind, project_id, body_json],
            )
            .map_err(sqlite_err)?;
        Ok(self.conn.last_insert_rowid() as u64)
    }

    fn read_all(&mut self) -> io::Result<Vec<Record>> {
        let mut stmt = self
            .conn
            .prepare("SELECT seq, kind, body_json FROM log_record ORDER BY seq ASC")
            .map_err(sqlite_err)?;
        let rows = stmt
            .query_map([], |r| {
                Ok((
                    r.get::<_, i64>(0)? as u64,
                    r.get::<_, String>(1)?,
                    r.get::<_, String>(2)?,
                ))
            })
            .map_err(sqlite_err)?;
        let mut out = Vec::new();
        let mut prev = GENESIS_HASH.to_string();
        for row in rows {
            let (seq, kind, payload) = row.map_err(sqlite_err)?;
            let kind_e = escape_field(&kind);
            let payload_e = escape_field(&payload);
            let hash = entry_hash(seq, &prev, &kind_e, &payload_e);
            out.push(Record {
                seq,
                prev_hash: prev.clone(),
                hash: hash.clone(),
                kind,
                payload,
            });
            prev = hash;
        }
        Ok(out)
    }

    fn exec_safe_sql(
        &mut self,
        stmt: &SafeSql,
        project_id: Option<&str>,
    ) -> io::Result<(u64, SafeSql)> {
        let mut inverse = self.plan_inverse(stmt)?;
        let new_id = self.exec_stmt(stmt)?;
        if let (SafeSql::InsertTrait { .. }, Some(id)) = (stmt, new_id) {
            inverse = SafeSql::DeleteTrait { id };
        }
        let body = body_instruction_sql(stmt, &inverse);
        let seq = self.append("instruction", &body, project_id)?;
        if let Some(id) = new_id {
            let _ = self.conn.execute(
                "UPDATE profile_trait SET updated_at_seq = ?1 WHERE id = ?2",
                params![seq as i64, id],
            );
        }
        let _ = render(stmt);
        Ok((seq, inverse))
    }

    fn apply_only(&mut self, stmt: &SafeSql) -> io::Result<()> {
        let _ = self.exec_stmt(stmt)?;
        Ok(())
    }
}

fn sqlite_err(err: rusqlite::Error) -> io::Error {
    io::Error::new(io::ErrorKind::Other, err.to_string())
}

fn not_found(msg: &str) -> io::Error {
    io::Error::new(io::ErrorKind::NotFound, msg.to_string())
}

fn invalid(msg: &str) -> io::Error {
    io::Error::new(io::ErrorKind::InvalidInput, msg.to_string())
}

#[allow(dead_code)]
fn optional_meta(conn: &Connection, key: &str) -> io::Result<Option<String>> {
    conn.query_row(
        "SELECT value_json FROM profile_meta WHERE key = ?1",
        params![key],
        |r| r.get(0),
    )
    .optional()
    .map_err(sqlite_err)
}
