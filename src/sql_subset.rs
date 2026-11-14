//! SQL **子语法**（ADR-0027 / 0028）：与 FS 图 SM 分派，不经指令替代。
//! 先按 **DDL / DCL / DQL / DML** 分类定回退门；当前仅 DML 白名单可进 instruction。

use std::collections::BTreeMap;
use std::io;

pub const TABLE_META: &str = "profile_meta";
pub const TABLE_TRAIT: &str = "profile_trait";

/// SQL 指令族（先分类，再谈是否可回溯）。
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum SqlFamily {
    /// CREATE / ALTER / DROP / TRUNCATE / RENAME …
    Ddl,
    /// GRANT / REVOKE …
    Dcl,
    /// SELECT / WITH…SELECT …
    Dql,
    /// INSERT / UPDATE / DELETE …
    Dml,
}

/// 该族在 agent 指令流上的回退门（设计表；实测另册）。
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum RewindGate {
    /// 可进 instruction，须合成 inverse（现行：受限 DML）。
    InstructionInverse,
    /// 只读，不改世界；不进 instruction（或仅旁路查询）。
    ReadNoInstr,
    /// agent 拒入；运维/迁移通道另议（现行：DDL）。
    DenyAgentMigrateOnly,
    /// agent 拒入（现行：DCL；权限属 Gate2 预设，不由指令改）。
    DenyAgent,
}

impl SqlFamily {
    pub fn as_str(self) -> &'static str {
        match self {
            Self::Ddl => "ddl",
            Self::Dcl => "dcl",
            Self::Dql => "dql",
            Self::Dml => "dml",
        }
    }

    pub fn rewind_gate(self) -> RewindGate {
        match self {
            Self::Dml => RewindGate::InstructionInverse,
            Self::Dql => RewindGate::ReadNoInstr,
            Self::Ddl => RewindGate::DenyAgentMigrateOnly,
            Self::Dcl => RewindGate::DenyAgent,
        }
    }
}

/// 粗分类：只认语句头，不展开完整语法。失败＝无法分类。
pub fn classify(input: &str) -> io::Result<SqlFamily> {
    let raw = input.trim();
    if raw.is_empty() {
        return Err(invalid("empty sql"));
    }
    let lower = raw.to_ascii_lowercase();
    let head = lower.split_whitespace().next().unwrap_or("");
    match head {
        "select" | "with" | "values" | "table" | "show" | "explain" => Ok(SqlFamily::Dql),
        "insert" | "update" | "delete" | "merge" | "replace" => Ok(SqlFamily::Dml),
        "grant" | "revoke" => Ok(SqlFamily::Dcl),
        "create" | "alter" | "drop" | "truncate" | "rename" | "comment" => Ok(SqlFamily::Ddl),
        "begin" | "commit" | "rollback" | "savepoint" | "set" | "pragma" | "vacuum" | "analyze"
        | "attach" | "detach" | "call" | "do" | "copy" | "listen" | "notify" => Err(invalid(
            "statement family not in DDL/DCL/DQL/DML agent axis",
        )),
        _ => Err(invalid("unclassified sql head")),
    }
}

#[derive(Debug, Clone, PartialEq)]
pub enum SqlValue {
    Null,
    Integer(i64),
    Real(f64),
    Text(String),
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum PrimaryKey {
    MetaKey(String),
    TraitId(i64),
}

#[derive(Debug, Clone, PartialEq)]
pub enum SafeSql {
    InsertMeta {
        key: String,
        value_json: String,
    },
    InsertTrait {
        name: String,
        score: Option<f64>,
        evidence_json: String,
    },
    UpdateMeta {
        key: String,
        value_json: String,
    },
    UpdateTrait {
        id: i64,
        score: Option<Option<f64>>,
        evidence_json: Option<String>,
    },
    DeleteMeta {
        key: String,
    },
    DeleteTrait {
        id: i64,
    },
}

impl SafeSql {
    pub fn family(&self) -> SqlFamily {
        SqlFamily::Dml
    }

    pub fn table(&self) -> &'static str {
        match self {
            Self::InsertMeta { .. } | Self::UpdateMeta { .. } | Self::DeleteMeta { .. } => {
                TABLE_META
            }
            Self::InsertTrait { .. } | Self::UpdateTrait { .. } | Self::DeleteTrait { .. } => {
                TABLE_TRAIT
            }
        }
    }
}

/// 先 `classify`，仅 `Dml` + `InstructionInverse` 再进白名单解析。
pub fn parse(input: &str) -> io::Result<SafeSql> {
    let family = classify(input)?;
    match family.rewind_gate() {
        RewindGate::InstructionInverse => {}
        RewindGate::ReadNoInstr => {
            return Err(invalid("DQL is read-only; not an instruction"));
        }
        RewindGate::DenyAgentMigrateOnly => {
            return Err(invalid("DDL denied on agent path; migrate channel only"));
        }
        RewindGate::DenyAgent => {
            return Err(invalid(
                "DCL denied on agent path; use preset DB roles (gate2)",
            ));
        }
    }
    let raw = input.trim();
    if raw.contains(';') {
        return Err(invalid("multi-statement sql rejected"));
    }
    let lower = raw.to_ascii_lowercase();
    let padded = format!(" {lower} ");
    for ban in [
        " into log_",
        " update log_",
        " delete from log_",
        " insert into log_",
        " join ",
        " select ",
        " union ",
        " or ",
        " in (",
        " like ",
        " merge ",
        " replace ",
    ] {
        if padded.contains(ban) {
            return Err(invalid("sql keyword/table outside rewind-safe DML subset"));
        }
    }
    if lower.starts_with("insert ") {
        return parse_insert(raw);
    }
    if lower.starts_with("update ") {
        return parse_update(raw);
    }
    if lower.starts_with("delete ") {
        return parse_delete(raw);
    }
    Err(invalid("DML subset only allows INSERT/UPDATE/DELETE"))
}

fn parse_insert(raw: &str) -> io::Result<SafeSql> {
    let rest = strip_prefix_ci(raw, "insert into")?;
    let (table, rest) = take_ident(rest)?;
    let (cols_raw, rest) = take_paren_list_raw(rest.trim_start())?;
    let cols: Vec<String> = cols_raw
        .into_iter()
        .map(|c| c.trim().to_ascii_lowercase())
        .collect();
    if !cols.iter().all(|c| is_ident(c)) {
        return Err(invalid("bad INSERT column list"));
    }
    let rest = strip_prefix_ci(rest.trim_start(), "values")?;
    let (vals, rest) = take_paren_values(rest.trim_start())?;
    if !rest.trim().is_empty() {
        return Err(invalid("trailing tokens after INSERT"));
    }
    if cols.len() != vals.len() {
        return Err(invalid("INSERT column/value arity mismatch"));
    }
    let map = col_map(&cols, &vals)?;
    match table.as_str() {
        TABLE_META => {
            let key = text_col(&map, "key")?;
            let value_json = text_col(&map, "value_json")?;
            ensure_json_objectish(&value_json)?;
            Ok(SafeSql::InsertMeta { key, value_json })
        }
        TABLE_TRAIT => {
            let name = text_col(&map, "name")?;
            let score = optional_real_col(&map, "score")?;
            let evidence_json =
                text_col(&map, "evidence_json").unwrap_or_else(|_| "{}".to_string());
            ensure_json_objectish(&evidence_json)?;
            if map.contains_key("id") {
                return Err(invalid("INSERT profile_trait must not set id"));
            }
            Ok(SafeSql::InsertTrait {
                name,
                score,
                evidence_json,
            })
        }
        _ => Err(invalid("INSERT table not in allowlist")),
    }
}

fn parse_update(raw: &str) -> io::Result<SafeSql> {
    let rest = strip_prefix_ci(raw, "update")?;
    let (table, rest) = take_ident(rest)?;
    let rest = strip_prefix_ci(rest.trim_start(), "set")?;
    let (set_part, where_part) = split_where(rest)?;
    let assigns = parse_assigns(set_part)?;
    let pk = parse_pk_where(&table, where_part)?;
    match (table.as_str(), pk) {
        (TABLE_META, PrimaryKey::MetaKey(key)) => {
            if assigns.len() != 1 || !assigns.contains_key("value_json") {
                return Err(invalid("UPDATE profile_meta only SET value_json"));
            }
            let value_json = match &assigns["value_json"] {
                SqlValue::Text(t) => t.clone(),
                _ => return Err(invalid("value_json must be text")),
            };
            ensure_json_objectish(&value_json)?;
            Ok(SafeSql::UpdateMeta { key, value_json })
        }
        (TABLE_TRAIT, PrimaryKey::TraitId(id)) => {
            let mut score = None;
            let mut evidence_json = None;
            for (k, v) in &assigns {
                match k.as_str() {
                    "score" => {
                        score = Some(match v {
                            SqlValue::Null => None,
                            SqlValue::Real(x) => Some(*x),
                            SqlValue::Integer(i) => Some(*i as f64),
                            _ => return Err(invalid("score must be number or null")),
                        });
                    }
                    "evidence_json" => {
                        let t = match v {
                            SqlValue::Text(t) => t.clone(),
                            _ => return Err(invalid("evidence_json must be text")),
                        };
                        ensure_json_objectish(&t)?;
                        evidence_json = Some(t);
                    }
                    "name" | "id" => return Err(invalid("cannot UPDATE name/id")),
                    _ => return Err(invalid("unknown UPDATE column")),
                }
            }
            if score.is_none() && evidence_json.is_none() {
                return Err(invalid(
                    "UPDATE profile_trait needs score and/or evidence_json",
                ));
            }
            Ok(SafeSql::UpdateTrait {
                id,
                score,
                evidence_json,
            })
        }
        _ => Err(invalid("UPDATE table/pk mismatch")),
    }
}

fn parse_delete(raw: &str) -> io::Result<SafeSql> {
    let rest = strip_prefix_ci(raw, "delete from")?;
    let (table, rest) = take_ident(rest)?;
    let rest = strip_prefix_ci(rest.trim_start(), "where")?;
    let pk = parse_pk_where(&table, rest)?;
    match (table.as_str(), pk) {
        (TABLE_META, PrimaryKey::MetaKey(key)) => Ok(SafeSql::DeleteMeta { key }),
        (TABLE_TRAIT, PrimaryKey::TraitId(id)) => Ok(SafeSql::DeleteTrait { id }),
        _ => Err(invalid("DELETE table/pk mismatch")),
    }
}

fn parse_pk_where(table: &str, where_part: &str) -> io::Result<PrimaryKey> {
    let (col, rest) = take_ident(where_part.trim())?;
    let rest = rest.trim_start();
    if !rest.starts_with('=') {
        return Err(invalid("WHERE must be pk = literal"));
    }
    let lit = parse_value(rest[1..].trim())?;
    match (table, col.as_str(), lit) {
        (TABLE_META, "key", SqlValue::Text(k)) => Ok(PrimaryKey::MetaKey(k)),
        (TABLE_TRAIT, "id", SqlValue::Integer(id)) => Ok(PrimaryKey::TraitId(id)),
        _ => Err(invalid("WHERE pk column invalid for table")),
    }
}

fn parse_assigns(set_part: &str) -> io::Result<BTreeMap<String, SqlValue>> {
    let mut out = BTreeMap::new();
    for piece in split_top_commas(set_part) {
        let piece = piece.trim();
        let eq = piece
            .find('=')
            .ok_or_else(|| invalid("SET assignment needs ="))?;
        let col = piece[..eq].trim().to_ascii_lowercase();
        if !is_ident(&col) {
            return Err(invalid("bad SET column"));
        }
        let val = parse_value(piece[eq + 1..].trim())?;
        if out.insert(col, val).is_some() {
            return Err(invalid("duplicate SET column"));
        }
    }
    if out.is_empty() {
        return Err(invalid("empty SET"));
    }
    Ok(out)
}

fn col_map(cols: &[String], vals: &[SqlValue]) -> io::Result<BTreeMap<String, SqlValue>> {
    let mut map = BTreeMap::new();
    for (c, v) in cols.iter().zip(vals.iter()) {
        let c = c.to_ascii_lowercase();
        if !is_ident(&c) {
            return Err(invalid("bad column name"));
        }
        if map.insert(c, v.clone()).is_some() {
            return Err(invalid("duplicate column"));
        }
    }
    Ok(map)
}

fn text_col(map: &BTreeMap<String, SqlValue>, key: &str) -> io::Result<String> {
    match map.get(key) {
        Some(SqlValue::Text(t)) => Ok(t.clone()),
        Some(_) => Err(invalid("column must be text")),
        None => Err(invalid("missing column")),
    }
}

fn optional_real_col(map: &BTreeMap<String, SqlValue>, key: &str) -> io::Result<Option<f64>> {
    match map.get(key) {
        None | Some(SqlValue::Null) => Ok(None),
        Some(SqlValue::Real(x)) => Ok(Some(*x)),
        Some(SqlValue::Integer(i)) => Ok(Some(*i as f64)),
        Some(_) => Err(invalid("score must be number or null")),
    }
}

fn ensure_json_objectish(text: &str) -> io::Result<()> {
    let t = text.trim();
    if !(t.starts_with('{') && t.ends_with('}')) {
        return Err(invalid("json payload must be a JSON object"));
    }
    Ok(())
}

fn split_where(rest: &str) -> io::Result<(&str, &str)> {
    let lower = rest.to_ascii_lowercase();
    let idx = lower
        .find(" where ")
        .ok_or_else(|| invalid("UPDATE/DELETE requires WHERE pk = literal"))?;
    Ok((rest[..idx].trim(), rest[idx + 7..].trim()))
}

fn take_paren_values(input: &str) -> io::Result<(Vec<SqlValue>, &str)> {
    let (raw_items, rest) = take_paren_list_raw(input)?;
    let mut vals = Vec::new();
    for item in raw_items {
        vals.push(parse_value(&item)?);
    }
    Ok((vals, rest))
}

fn take_paren_list_raw(input: &str) -> io::Result<(Vec<String>, &str)> {
    let input = input.trim_start();
    if !input.starts_with('(') {
        return Err(invalid("expected (list)"));
    }
    let mut depth = 0usize;
    let mut end = None;
    let mut in_str = false;
    let bytes = input.as_bytes();
    let mut i = 0;
    while i < bytes.len() {
        let c = bytes[i] as char;
        if in_str {
            if c == '\'' {
                if i + 1 < bytes.len() && bytes[i + 1] == b'\'' {
                    i += 2;
                    continue;
                }
                in_str = false;
            }
            i += 1;
            continue;
        }
        match c {
            '\'' => in_str = true,
            '(' => depth += 1,
            ')' => {
                depth -= 1;
                if depth == 0 {
                    end = Some(i);
                    break;
                }
            }
            _ => {}
        }
        i += 1;
    }
    let end = end.ok_or_else(|| invalid("unclosed ("))?;
    let inner = &input[1..end];
    let items = split_top_commas(inner)
        .into_iter()
        .map(|s| s.trim().to_string())
        .filter(|s| !s.is_empty())
        .collect();
    Ok((items, &input[end + 1..]))
}

fn parse_value(token: &str) -> io::Result<SqlValue> {
    let t = token.trim();
    if t.eq_ignore_ascii_case("null") {
        return Ok(SqlValue::Null);
    }
    if let Some(s) = strip_sql_string(t) {
        return Ok(SqlValue::Text(s));
    }
    if let Ok(i) = t.parse::<i64>() {
        return Ok(SqlValue::Integer(i));
    }
    if (t.contains('.') || t.contains('e') || t.contains('E')) && t.parse::<f64>().is_ok() {
        return Ok(SqlValue::Real(t.parse::<f64>().unwrap()));
    }
    Err(invalid("bad SQL literal"))
}

fn strip_sql_string(token: &str) -> Option<String> {
    if token.len() >= 2 && token.starts_with('\'') && token.ends_with('\'') {
        let inner = &token[1..token.len() - 1];
        return Some(inner.replace("''", "'"));
    }
    None
}

fn split_top_commas(input: &str) -> Vec<&str> {
    let mut out = Vec::new();
    let mut start = 0;
    let mut depth = 0i32;
    let mut in_str = false;
    let bytes = input.as_bytes();
    let mut i = 0;
    while i < bytes.len() {
        let c = bytes[i] as char;
        if in_str {
            if c == '\'' {
                if i + 1 < bytes.len() && bytes[i + 1] == b'\'' {
                    i += 2;
                    continue;
                }
                in_str = false;
            }
            i += 1;
            continue;
        }
        match c {
            '\'' => in_str = true,
            '(' => depth += 1,
            ')' => depth -= 1,
            ',' if depth == 0 => {
                out.push(&input[start..i]);
                start = i + 1;
            }
            _ => {}
        }
        i += 1;
    }
    out.push(&input[start..]);
    out
}

fn strip_prefix_ci<'a>(input: &'a str, prefix: &str) -> io::Result<&'a str> {
    let trimmed = input.trim_start();
    if trimmed.len() >= prefix.len() && trimmed[..prefix.len()].eq_ignore_ascii_case(prefix) {
        Ok(&trimmed[prefix.len()..])
    } else {
        Err(invalid("sql prefix mismatch"))
    }
}

fn take_ident(input: &str) -> io::Result<(String, &str)> {
    let input = input.trim_start();
    let mut end = 0;
    for (i, c) in input.char_indices() {
        if i == 0 {
            if !(c.is_ascii_alphabetic() || c == '_') {
                return Err(invalid("expected ident"));
            }
        } else if !(c.is_ascii_alphanumeric() || c == '_') {
            break;
        }
        end = i + c.len_utf8();
    }
    if end == 0 {
        return Err(invalid("expected ident"));
    }
    Ok((input[..end].to_ascii_lowercase(), &input[end..]))
}

fn is_ident(s: &str) -> bool {
    let mut chars = s.chars();
    match chars.next() {
        Some(c) if c.is_ascii_alphabetic() || c == '_' => {}
        _ => return false,
    }
    chars.all(|c| c.is_ascii_alphanumeric() || c == '_')
}

fn invalid(message: &'static str) -> io::Error {
    io::Error::new(io::ErrorKind::InvalidInput, message)
}

/// 把 SafeSql 规范成可存盘的单行 SQL（inverse 合成后也可调用）。
pub fn render(stmt: &SafeSql) -> String {
    match stmt {
        SafeSql::InsertMeta { key, value_json } => format!(
            "INSERT INTO profile_meta (key, value_json) VALUES ('{}', '{}')",
            escape_str(key),
            escape_str(value_json)
        ),
        SafeSql::InsertTrait {
            name,
            score,
            evidence_json,
        } => {
            let score_sql = match score {
                Some(x) => format!("{x}"),
                None => "NULL".to_string(),
            };
            format!(
                "INSERT INTO profile_trait (name, score, evidence_json) VALUES ('{}', {}, '{}')",
                escape_str(name),
                score_sql,
                escape_str(evidence_json)
            )
        }
        SafeSql::UpdateMeta { key, value_json } => format!(
            "UPDATE profile_meta SET value_json = '{}' WHERE key = '{}'",
            escape_str(value_json),
            escape_str(key)
        ),
        SafeSql::UpdateTrait {
            id,
            score,
            evidence_json,
        } => {
            let mut sets = Vec::new();
            if let Some(s) = score {
                match s {
                    Some(x) => sets.push(format!("score = {x}")),
                    None => sets.push("score = NULL".to_string()),
                }
            }
            if let Some(e) = evidence_json {
                sets.push(format!("evidence_json = '{}'", escape_str(e)));
            }
            format!(
                "UPDATE profile_trait SET {} WHERE id = {id}",
                sets.join(", ")
            )
        }
        SafeSql::DeleteMeta { key } => {
            format!("DELETE FROM profile_meta WHERE key = '{}'", escape_str(key))
        }
        SafeSql::DeleteTrait { id } => format!("DELETE FROM profile_trait WHERE id = {id}"),
    }
}

fn escape_str(s: &str) -> String {
    s.replace('\'', "''")
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn green_classify_families() {
        assert_eq!(classify("SELECT 1").unwrap(), SqlFamily::Dql);
        assert_eq!(classify("GRANT SELECT ON t TO u").unwrap(), SqlFamily::Dcl);
        assert_eq!(classify("CREATE TABLE t (id INT)").unwrap(), SqlFamily::Ddl);
        assert_eq!(
            classify("INSERT INTO profile_meta (key, value_json) VALUES ('k', '{}')").unwrap(),
            SqlFamily::Dml
        );
        assert_eq!(SqlFamily::Dml.rewind_gate(), RewindGate::InstructionInverse);
        assert_eq!(SqlFamily::Dql.rewind_gate(), RewindGate::ReadNoInstr);
        assert_eq!(
            SqlFamily::Ddl.rewind_gate(),
            RewindGate::DenyAgentMigrateOnly
        );
        assert_eq!(SqlFamily::Dcl.rewind_gate(), RewindGate::DenyAgent);
    }

    #[test]
    fn green_insert_meta() {
        let s =
            parse("INSERT INTO profile_meta (key, value_json) VALUES ('tone', '{\"v\":\"calm\"}')")
                .unwrap();
        assert!(matches!(s, SafeSql::InsertMeta { .. }));
        assert_eq!(s.family(), SqlFamily::Dml);
    }

    #[test]
    fn green_update_trait_by_id() {
        let s = parse("UPDATE profile_trait SET score = 0.8 WHERE id = 3").unwrap();
        match s {
            SafeSql::UpdateTrait { id, score, .. } => {
                assert_eq!(id, 3);
                assert_eq!(score, Some(Some(0.8)));
            }
            _ => panic!(),
        }
    }

    #[test]
    fn red_ddl_dql_dcl_denied_by_family_gate() {
        let e = parse("DROP TABLE profile_meta").unwrap_err();
        assert!(e.to_string().contains("DDL"));
        let e = parse("SELECT * FROM profile_meta").unwrap_err();
        assert!(e.to_string().contains("DQL"));
        let e = parse("GRANT SELECT ON profile_meta TO u").unwrap_err();
        assert!(e.to_string().contains("DCL"));
    }

    #[test]
    fn red_or_where_rejected() {
        assert!(parse("DELETE FROM profile_meta WHERE key = 'a' OR key = 'b'").is_err());
    }

    #[test]
    fn red_log_table_rejected() {
        assert!(parse("INSERT INTO log_record (kind, body_json) VALUES ('event', '{}')").is_err());
    }

    #[test]
    fn red_multi_statement() {
        assert!(parse(
            "DELETE FROM profile_meta WHERE key = 'a'; DELETE FROM profile_meta WHERE key = 'b'"
        )
        .is_err());
    }

    /// DELETE 两张表各一条主键形态；表与主键不配、WHERE 不是 `pk = 字面量` 都拒。
    #[test]
    fn green_delete_meta_and_trait() {
        match parse("DELETE FROM profile_meta WHERE key = 'tone'").unwrap() {
            SafeSql::DeleteMeta { key } => assert_eq!(key, "tone"),
            other => panic!("{other:?}"),
        }
        match parse("DELETE FROM profile_trait WHERE id = 7").unwrap() {
            SafeSql::DeleteTrait { id } => assert_eq!(id, 7),
            other => panic!("{other:?}"),
        }
        for bad in [
            // 主键列与表不配：两张表各错一次。
            "DELETE FROM profile_meta WHERE id = 1",
            "DELETE FROM profile_trait WHERE key = 'k'",
            "DELETE FROM profile_trait WHERE id = 'k'",
            // 表不在白名单。
            "DELETE FROM profile_note WHERE key = 'k'",
            // WHERE 不是等值。
            "DELETE FROM profile_meta WHERE key > 'k'",
        ] {
            assert!(parse(bad).is_err(), "{bad:?} must be refused");
        }
    }

    /// UPDATE 的列规则：meta 只认 value_json；trait 认 score/evidence_json，
    /// 但不许改 name/id，也不许一个都不改。
    #[test]
    fn green_and_red_update_columns() {
        match parse("UPDATE profile_meta SET value_json = '{\"v\":2}' WHERE key = 'k'").unwrap() {
            SafeSql::UpdateMeta { key, value_json } => {
                assert_eq!(key, "k");
                assert_eq!(value_json, "{\"v\":2}");
            }
            other => panic!("{other:?}"),
        }
        match parse("UPDATE profile_trait SET score = NULL WHERE id = 3").unwrap() {
            SafeSql::UpdateTrait { score, .. } => assert_eq!(score, Some(None)),
            other => panic!("{other:?}"),
        }
        match parse("UPDATE profile_trait SET score = 2 WHERE id = 3").unwrap() {
            SafeSql::UpdateTrait { score, .. } => assert_eq!(score, Some(Some(2.0))),
            other => panic!("{other:?}"),
        }
        match parse(r#"UPDATE profile_trait SET evidence_json = '{"e":1}' WHERE id = 3"#).unwrap() {
            SafeSql::UpdateTrait { evidence_json, .. } => {
                assert_eq!(evidence_json.as_deref(), Some("{\"e\":1}"))
            }
            other => panic!("{other:?}"),
        }
        for bad in [
            // meta 只认 value_json 一个列。
            "UPDATE profile_meta SET key = 'x' WHERE key = 'k'",
            "UPDATE profile_meta SET value_json = 'x', key = 'k' WHERE key = 'k'",
            // value_json 必须是文本、必须是 JSON 对象。
            "UPDATE profile_meta SET value_json = 1 WHERE key = 'k'",
            "UPDATE profile_meta SET value_json = 'nope' WHERE key = 'k'",
            // trait 的列规则。
            "UPDATE profile_trait SET name = 'x' WHERE id = 1",
            "UPDATE profile_trait SET id = 2 WHERE id = 1",
            "UPDATE profile_trait SET other = 1 WHERE id = 1",
            "UPDATE profile_trait SET score = 'x' WHERE id = 1",
            r#"UPDATE profile_trait SET evidence_json = 'nope' WHERE id = 1"#,
            // 一个都不改。
            "UPDATE profile_trait WHERE id = 1",
            // 表与主键不配。
            "UPDATE profile_trait SET score = 1 WHERE key = 'k'",
        ] {
            assert!(parse(bad).is_err(), "{bad:?} must be refused");
        }
    }

    /// `render` 是入链与重放的唯一文本形态：每种指令都要能写出来，
    /// 字符串里的单引号要按 SQL 的写法翻倍（否则重放会断在半句）。
    #[test]
    fn green_render_covers_every_statement() {
        let cases = [
            (
                SafeSql::InsertMeta {
                    key: "k".into(),
                    value_json: r#"{"v":1}"#.into(),
                },
                "INSERT INTO profile_meta (key, value_json) VALUES ('k', '{\"v\":1}')",
            ),
            (
                SafeSql::InsertTrait {
                    name: "n".into(),
                    score: Some(0.5),
                    evidence_json: "{}".into(),
                },
                "INSERT INTO profile_trait (name, score, evidence_json) VALUES ('n', 0.5, '{}')",
            ),
            (
                SafeSql::InsertTrait {
                    name: "n".into(),
                    score: None,
                    evidence_json: "{}".into(),
                },
                "INSERT INTO profile_trait (name, score, evidence_json) VALUES ('n', NULL, '{}')",
            ),
            (
                SafeSql::UpdateMeta {
                    key: "k".into(),
                    value_json: "{}".into(),
                },
                "UPDATE profile_meta SET value_json = '{}' WHERE key = 'k'",
            ),
            (
                SafeSql::UpdateTrait {
                    id: 3,
                    score: Some(Some(0.8)),
                    evidence_json: None,
                },
                "UPDATE profile_trait SET score = 0.8 WHERE id = 3",
            ),
            (
                SafeSql::UpdateTrait {
                    id: 3,
                    score: None,
                    evidence_json: Some("{}".into()),
                },
                "UPDATE profile_trait SET evidence_json = '{}' WHERE id = 3",
            ),
            (
                SafeSql::DeleteMeta { key: "k".into() },
                "DELETE FROM profile_meta WHERE key = 'k'",
            ),
            (
                SafeSql::DeleteTrait { id: 4 },
                "DELETE FROM profile_trait WHERE id = 4",
            ),
        ];
        for (stmt, expected) in cases {
            let rendered = render(&stmt);
            assert_eq!(rendered, expected, "{stmt:?}");
            // 渲染出来的必须还能被白名单读回去（重放的前提）。
            assert_eq!(render(&parse(&rendered).unwrap()), rendered, "{rendered}");
        }
        // 单引号翻倍：不然 `key = 'it's'` 会断成两句。
        let quoted = render(&SafeSql::DeleteMeta { key: "it's".into() });
        assert_eq!(quoted, "DELETE FROM profile_meta WHERE key = 'it''s'");
        assert_eq!(
            parse(&quoted).unwrap(),
            SafeSql::DeleteMeta { key: "it's".into() }
        );
    }

    /// INSERT 的列/value 形状：列名非法、个数不配、profile_trait 自带 id、
    /// score 不是数字、json 不是对象，都不进白名单。
    #[test]
    fn red_insert_shapes() {
        for bad in [
            "INSERT INTO profile_meta (key!) VALUES ('k')",
            "INSERT INTO profile_meta (key) VALUES ('k', 'v')",
            "INSERT INTO profile_meta (key, value_json) VALUES ('k', 'nope')",
            "INSERT INTO profile_meta (key, value_json) VALUES ('k', '{}') trailing",
            "INSERT INTO profile_trait (id, name) VALUES (1, 'x')",
            "INSERT INTO profile_trait (name, score) VALUES ('x', 'high')",
            "INSERT INTO profile_note (key) VALUES ('k')",
        ] {
            assert!(parse(bad).is_err(), "{bad:?} must be refused");
        }
        match parse(
            "INSERT INTO profile_trait (name, score, evidence_json) VALUES ('x', 0.5, '{}')",
        )
        .unwrap()
        {
            SafeSql::InsertTrait {
                name,
                score,
                evidence_json,
            } => {
                assert_eq!(name, "x");
                assert_eq!(score, Some(0.5));
                assert_eq!(evidence_json, "{}");
            }
            other => panic!("{other:?}"),
        }
    }
}
