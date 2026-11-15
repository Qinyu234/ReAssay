use crate::schema::migrate_statements_pg;
use crate::{body_instruction_sql, EventStore};
use postgres::{Client, NoTls, Row};
use reassay::record::{entry_hash, escape_field, Record, GENESIS_HASH};
use reassay::sql_subset::SafeSql;
use std::io;

pub struct PgStore {
    client: Client,
}

impl PgStore {
    pub fn connect(url: &str) -> io::Result<Self> {
        let client = Client::connect(url, NoTls).map_err(pg_err)?;
        let mut store = Self { client };
        store.migrate()?;
        Ok(store)
    }

    fn migrate(&mut self) -> io::Result<()> {
        for stmt in migrate_statements_pg() {
            self.client.batch_execute(&stmt).map_err(pg_err)?;
        }
        Ok(())
    }

    fn plan_inverse(&mut self, stmt: &SafeSql) -> io::Result<SafeSql> {
        match stmt {
            SafeSql::InsertMeta { key, .. } => Ok(SafeSql::DeleteMeta { key: key.clone() }),
            SafeSql::InsertTrait { .. } => Ok(SafeSql::DeleteTrait { id: -1 }),
            SafeSql::UpdateMeta { key, .. } => {
                let row = self
                    .client
                    .query_one(
                        "SELECT value_json::text FROM profile_meta WHERE key = $1",
                        &[&key],
                    )
                    .map_err(|_| not_found("profile_meta missing"))?;
                let prior: String = row.get(0);
                Ok(SafeSql::UpdateMeta {
                    key: key.clone(),
                    value_json: strip_pg_json_text(&prior),
                })
            }
            SafeSql::UpdateTrait {
                id,
                score,
                evidence_json,
            } => {
                let row = self
                    .client
                    .query_one(
                        "SELECT score, evidence_json::text FROM profile_trait WHERE id = $1",
                        &[id],
                    )
                    .map_err(|_| not_found("profile_trait missing"))?;
                let prior_score: Option<f64> = row.get(0);
                let prior_ev: String = row.get(1);
                Ok(SafeSql::UpdateTrait {
                    id: *id,
                    score: if score.is_some() {
                        Some(prior_score)
                    } else {
                        None
                    },
                    evidence_json: if evidence_json.is_some() {
                        Some(strip_pg_json_text(&prior_ev))
                    } else {
                        None
                    },
                })
            }
            SafeSql::DeleteMeta { key } => {
                let row = self
                    .client
                    .query_one(
                        "SELECT value_json::text FROM profile_meta WHERE key = $1",
                        &[&key],
                    )
                    .map_err(|_| not_found("profile_meta missing"))?;
                let prior: String = row.get(0);
                Ok(SafeSql::InsertMeta {
                    key: key.clone(),
                    value_json: strip_pg_json_text(&prior),
                })
            }
            SafeSql::DeleteTrait { id } => {
                let row = self
                    .client
                    .query_one(
                        "SELECT name, score, evidence_json::text FROM profile_trait WHERE id = $1",
                        &[id],
                    )
                    .map_err(|_| not_found("profile_trait missing"))?;
                Ok(SafeSql::InsertTrait {
                    name: row.get(0),
                    score: row.get(1),
                    evidence_json: strip_pg_json_text(&row.get::<_, String>(2)),
                })
            }
        }
    }

    fn exec_stmt(&mut self, stmt: &SafeSql) -> io::Result<Option<i64>> {
        match stmt {
            SafeSql::InsertMeta { key, value_json } => {
                self.client
                    .execute(
                        "INSERT INTO profile_meta (key, value_json) VALUES ($1, $2::jsonb)",
                        &[&key, &value_json],
                    )
                    .map_err(pg_err)?;
                Ok(None)
            }
            SafeSql::InsertTrait {
                name,
                score,
                evidence_json,
            } => {
                let row = self
                    .client
                    .query_one(
                        "INSERT INTO profile_trait (name, score, evidence_json) VALUES ($1, $2, $3::jsonb) RETURNING id",
                        &[&name, score, &evidence_json],
                    )
                    .map_err(pg_err)?;
                Ok(Some(row.get::<_, i64>(0)))
            }
            SafeSql::UpdateMeta { key, value_json } => {
                let n = self
                    .client
                    .execute(
                        "UPDATE profile_meta SET value_json = $1::jsonb WHERE key = $2",
                        &[&value_json, &key],
                    )
                    .map_err(pg_err)?;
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
                        self.client
                            .execute(
                                "UPDATE profile_trait SET score = $1, evidence_json = $2::jsonb WHERE id = $3",
                                &[s, e, id],
                            )
                            .map_err(pg_err)?;
                    }
                    (Some(s), None) => {
                        self.client
                            .execute(
                                "UPDATE profile_trait SET score = $1 WHERE id = $2",
                                &[s, id],
                            )
                            .map_err(pg_err)?;
                    }
                    (None, Some(e)) => {
                        self.client
                            .execute(
                                "UPDATE profile_trait SET evidence_json = $1::jsonb WHERE id = $2",
                                &[e, id],
                            )
                            .map_err(pg_err)?;
                    }
                    (None, None) => {
                        return Err(io::Error::new(io::ErrorKind::InvalidInput, "empty UPDATE"))
                    }
                }
                Ok(None)
            }
            SafeSql::DeleteMeta { key } => {
                let n = self
                    .client
                    .execute("DELETE FROM profile_meta WHERE key = $1", &[&key])
                    .map_err(pg_err)?;
                if n != 1 {
                    return Err(not_found("DELETE profile_meta affected != 1"));
                }
                Ok(None)
            }
            SafeSql::DeleteTrait { id } => {
                let n = self
                    .client
                    .execute("DELETE FROM profile_trait WHERE id = $1", &[id])
                    .map_err(pg_err)?;
                if n != 1 {
                    return Err(not_found("DELETE profile_trait affected != 1"));
                }
                Ok(None)
            }
        }
    }
}

impl EventStore for PgStore {
    fn append(&mut self, kind: &str, body_json: &str, project_id: Option<&str>) -> io::Result<u64> {
        let row: Row = self
            .client
            .query_one(
                "INSERT INTO log_record (kind, project_id, body_json) VALUES ($1, $2, $3::jsonb) RETURNING seq",
                &[&kind, &project_id, &body_json],
            )
            .map_err(pg_err)?;
        Ok(row.get::<_, i64>(0) as u64)
    }

    fn read_all(&mut self) -> io::Result<Vec<Record>> {
        let rows = self
            .client
            .query(
                "SELECT seq, kind, body_json::text FROM log_record ORDER BY seq ASC",
                &[],
            )
            .map_err(pg_err)?;
        let mut out = Vec::with_capacity(rows.len());
        let mut prev = GENESIS_HASH.to_string();
        for r in rows {
            let seq = r.get::<_, i64>(0) as u64;
            let kind: String = r.get(1);
            let payload: String = r.get(2);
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
        Ok((seq, inverse))
    }

    fn apply_only(&mut self, stmt: &SafeSql) -> io::Result<()> {
        let _ = self.exec_stmt(stmt)?;
        Ok(())
    }
}

fn strip_pg_json_text(s: &str) -> String {
    // postgres text of jsonb may already be object string
    s.to_string()
}

fn pg_err(err: postgres::Error) -> io::Error {
    io::Error::new(io::ErrorKind::Other, err.to_string())
}

fn not_found(msg: &str) -> io::Error {
    io::Error::new(io::ErrorKind::NotFound, msg.to_string())
}
