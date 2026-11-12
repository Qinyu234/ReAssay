//! ADR-0027：预注册的 SQLite / PostgreSQL 后端（与 Filesystem 同级：已采用、可挂接，非强制唯一）。
//! 指令 SQL 必须先过 `reassay::sql_subset::parse`；本 crate 只执行并合成 inverse。

mod pg;
mod schema;
mod sqlite;

pub use pg::PgStore;
pub use schema::{
    migrate_script_pg, migrate_script_sqlite, migrate_statements_pg, migrate_statements_sqlite,
};
pub use sqlite::SqliteStore;

use reassay::record::Record;
use reassay::sql_exec::ProfileSqlExec;
use reassay::sql_subset::{self, render, SafeSql};
use std::io;

/// 把任意 EventStore 挂到 `Engine::attach_sql`。
pub struct SqlBridge<T: EventStore> {
    pub store: T,
}

impl<T: EventStore> SqlBridge<T> {
    pub fn new(store: T) -> Self {
        Self { store }
    }
}

impl<T: EventStore + Send> ProfileSqlExec for SqlBridge<T> {
    fn exec_safe_sql(
        &mut self,
        stmt: &SafeSql,
        project_id: Option<&str>,
    ) -> io::Result<u64> {
        let (seq, _) = self.store.exec_safe_sql(stmt, project_id)?;
        Ok(seq)
    }
}

/// 统一日志 + 安全 SQL 世界。
pub trait EventStore {
    fn append(&mut self, kind: &str, body_json: &str, project_id: Option<&str>) -> io::Result<u64>;
    fn read_all(&mut self) -> io::Result<Vec<Record>>;
    /// 执行安全 SQL，返回 (seq of instruction row, inverse SafeSql)。
    fn exec_safe_sql(
        &mut self,
        stmt: &SafeSql,
        project_id: Option<&str>,
    ) -> io::Result<(u64, SafeSql)>;
    fn apply_only(&mut self, stmt: &SafeSql) -> io::Result<()>;
}

pub fn body_instruction_sql(forward: &SafeSql, inverse: &SafeSql) -> String {
    format!(
        "{{\"type\":\"sql\",\"forward\":{},\"inverse\":{}}}",
        json_str(&render(forward)),
        json_str(&render(inverse))
    )
}

pub fn body_instruction_fs(forward_payload: &str, inverse_payload: &str) -> String {
    format!(
        "{{\"type\":\"fs\",\"forward\":{},\"inverse\":{}}}",
        json_str(forward_payload),
        json_str(inverse_payload)
    )
}

pub fn body_event(kind: &str, contract: &str, payload: &str) -> String {
    format!(
        "{{\"type\":\"event\",\"kind\":{},\"contract\":{},\"payload\":{}}}",
        json_str(kind),
        json_str(contract),
        json_str(payload)
    )
}

pub fn body_denial(attempt: &str, reason: &str) -> String {
    format!(
        "{{\"type\":\"denial\",\"attempt\":{},\"reason\":{}}}",
        json_str(attempt),
        json_str(reason)
    )
}

fn json_str(s: &str) -> String {
    let mut out = String::from("\"");
    for c in s.chars() {
        match c {
            '"' => out.push_str("\\\""),
            '\\' => out.push_str("\\\\"),
            '\n' => out.push_str("\\n"),
            '\r' => out.push_str("\\r"),
            '\t' => out.push_str("\\t"),
            c if c.is_control() => out.push_str(&format!("\\u{:04x}", c as u32)),
            c => out.push(c),
        }
    }
    out.push('"');
    out
}

pub fn parse_checked(sql: &str) -> io::Result<SafeSql> {
    sql_subset::parse(sql)
}

#[cfg(test)]
mod tests {
    use super::*;
    use reassay::sql_subset::SafeSql;

    #[test]
    fn sqlite_roundtrip_insert_delete_inverse() {
        let mut store = SqliteStore::open_in_memory().unwrap();
        let stmt = sql_subset::parse(
            "INSERT INTO profile_meta (key, value_json) VALUES ('tone', '{\"v\":\"calm\"}')",
        )
        .unwrap();
        let (seq, inverse) = store.exec_safe_sql(&stmt, Some("ReAssay")).unwrap();
        assert_eq!(seq, 1);
        assert!(matches!(inverse, SafeSql::DeleteMeta { .. }));
        let rows = store.read_all().unwrap();
        assert_eq!(rows.len(), 1);
        assert_eq!(rows[0].kind, "instruction");
        store.apply_only(&inverse).unwrap();
        // second instruction recording optional; world empty
        let again = sql_subset::parse(
            "INSERT INTO profile_meta (key, value_json) VALUES ('tone', '{\"v\":\"calm\"}')",
        )
        .unwrap();
        store.apply_only(&again).unwrap();
    }

    #[test]
    fn red_subset_still_enforced_before_exec() {
        assert!(parse_checked("DROP TABLE profile_meta").is_err());
    }
}
