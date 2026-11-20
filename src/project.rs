//! 项目：工作区 + 名字 + 所有者，落在受保护文件与链上。
//!
//! 「这个目录是不是项目」只由 `project.json` 在不在决定，不从缓存或外部列表猜；
//! 文件在，名字与所有者就从文件读；文件不在，就回答「不是项目」。
//!
//! 写入只走 `engine.execute(StoredEvent::redirect(...))`：这样 `project.json`
//! 和其它文件一样有逆元、可撤销、可重放，而不是绕过内核直接落盘。

use crate::engine::Engine;
use crate::instruction::StoredEvent;
use crate::monitor::EventKind;
use crate::user::UserId;
use std::io;

pub const PROJECT_FILE: &str = "project.json";
pub const PROJECT_CONTRACT: &str = "project/1";

const NAME_KEY: &str = "\"name\":\"";
const OWNER_KEY: &str = "\"owner\":";

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Project {
    pub name: String,
    pub root: String,
    pub owner: u64,
}

/// 创建项目：写一行 `project.json` ＋ 记一条 `project/1` 决策。
///
/// 文件存在就拒（同根重复创建）：项目身份不靠改名或覆盖来重建；
/// 两份记录也会让「谁创建了这个项目」出现两个答案。
pub fn create(engine: &mut Engine, owner: &UserId, name: &str) -> io::Result<Project> {
    let name = project_name(name)?;
    if engine.workspace().exists_file(PROJECT_FILE)? {
        return Err(io::Error::new(
            io::ErrorKind::AlreadyExists,
            "project already exists",
        ));
    }
    let owner_id = owner.value();
    let body = format!(
        "{{\"name\":\"{}\",\"owner\":{}}}",
        escape_json(name),
        owner_id
    );
    engine.execute(StoredEvent::redirect(PROJECT_FILE, body.into_bytes()))?;
    engine.event(
        EventKind::Decision,
        PROJECT_CONTRACT,
        &format!("{name}\t{owner_id}"),
    )?;
    Ok(Project {
        name: name.to_string(),
        root: workspace_root(engine),
        owner: owner_id,
    })
}

/// 打开项目：`project.json` 不在就是 `Ok(None)`——「不是项目」不是错误。
///
/// 文件在但形状不对才是 `InvalidData`：那是坏掉的项目，不是没有项目。
pub fn open(engine: &Engine) -> io::Result<Option<Project>> {
    if !engine.workspace().exists_file(PROJECT_FILE)? {
        return Ok(None);
    }
    let body = engine.workspace().read(PROJECT_FILE)?;
    parse(&body, &workspace_root(engine)).map(Some)
}

fn workspace_root(engine: &Engine) -> String {
    engine.workspace().root().display().to_string()
}

/// 最小的 JSON 提取器：只认本仓自己写出的这一个形状，不引入 JSON 依赖。
///
/// 名字允许 `\"` 与 `\\` 两种转义（写的时候也只产生这两种）；其余转义直接拒，
/// 因为「读不懂」和「空名字」必须能被区分开。
fn parse(body: &str, root: &str) -> io::Result<Project> {
    let body = body.trim();
    if !body.starts_with('{') || !body.ends_with('}') {
        return Err(invalid("project.json must be one JSON object"));
    }
    let name_start = body
        .find(NAME_KEY)
        .ok_or_else(|| invalid("project.json has no name"))?
        + NAME_KEY.len();
    let (name, consumed) = read_name(&body[name_start..])?;
    // owner 从名字结束之后找：名字本身可能包含 `"owner":` 字样，不能让它冒充键。
    let tail = &body[name_start + consumed..];
    let owner_start = tail
        .find(OWNER_KEY)
        .ok_or_else(|| invalid("project.json has no owner"))?
        + OWNER_KEY.len();
    let digits: String = tail[owner_start..]
        .chars()
        .take_while(|ch| ch.is_ascii_digit())
        .collect();
    if digits.is_empty() {
        return Err(invalid("project.json owner is not a number"));
    }
    let owner = digits
        .parse::<u64>()
        .map_err(|_| invalid("project.json owner is not a u64"))?;
    if tail[owner_start + digits.len()..].trim() != "}" {
        return Err(invalid("project.json has content after owner"));
    }
    Ok(Project {
        name,
        root: root.to_string(),
        owner,
    })
}

/// 从 `"name":"` 之后读到闭合引号；返回值与消耗的字节数。
fn read_name(input: &str) -> io::Result<(String, usize)> {
    let mut out = String::new();
    let mut escaped = false;
    for (offset, ch) in input.char_indices() {
        if escaped {
            match ch {
                '"' => out.push('"'),
                '\\' => out.push('\\'),
                _ => return Err(invalid("project.json name has an unsupported escape")),
            }
            escaped = false;
        } else if ch == '\\' {
            escaped = true;
        } else if ch == '"' {
            return Ok((out, offset + ch.len_utf8()));
        } else {
            out.push(ch);
        }
    }
    Err(invalid("project.json name is not terminated"))
}

/// 名字 trim 后不能为空；换行会违背「一行」的形状，也撞坏 `project/1` 的 tab 分段。
fn project_name(name: &str) -> io::Result<&str> {
    let name = name.trim();
    if name.is_empty() {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "project name must not be empty",
        ));
    }
    if name.chars().any(|ch| matches!(ch, '\t' | '\n' | '\r')) {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "project name must be one line: project.json and project/1 are line-based",
        ));
    }
    Ok(name)
}

/// 只转义 JSON 里必须转义的两个字符；这正是 `open` 的提取器能反解的范围。
fn escape_json(name: &str) -> String {
    let mut out = String::with_capacity(name.len());
    for ch in name.chars() {
        match ch {
            '"' => out.push_str("\\\""),
            '\\' => out.push_str("\\\\"),
            _ => out.push(ch),
        }
    }
    out
}

fn invalid(message: &'static str) -> io::Error {
    io::Error::new(io::ErrorKind::InvalidData, message)
}
