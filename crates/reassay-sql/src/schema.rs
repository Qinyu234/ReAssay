//! Schema 源文件：`data/sql/schema/{sqlite,pgsql}.sql`（ADR-0027 / 0029）。

pub fn migrate_script_sqlite() -> &'static str {
    include_str!("../../../data/sql/schema/sqlite.sql")
}

pub fn migrate_script_pg() -> &'static str {
    include_str!("../../../data/sql/schema/pgsql.sql")
}

/// 按 `;` 切分可执行语句；去掉 `--` 行注释。
pub fn statements(script: &str) -> Vec<String> {
    script
        .split(';')
        .filter_map(|chunk| {
            let body: String = chunk
                .lines()
                .map(str::trim)
                .filter(|l| !l.is_empty() && !l.starts_with("--"))
                .collect::<Vec<_>>()
                .join("\n");
            let body = body.trim().to_string();
            if body.is_empty() {
                None
            } else {
                Some(body)
            }
        })
        .collect()
}

pub fn migrate_statements_sqlite() -> Vec<String> {
    statements(migrate_script_sqlite())
}

pub fn migrate_statements_pg() -> Vec<String> {
    statements(migrate_script_pg())
}
