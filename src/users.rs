//! 账号注册：首个人类账号=root，编号由 kernel 发，权限写 `acl/<id>`。
//!
//! 为什么注册只允许一次：根身份如果能被重建，「谁是这个仓的主人」就成了可改写的事实。
//! 所以判定只看链上有没有 `user/1` 决策——已经有一条就拒，不覆盖、不补第二条。
//!
//! 权限与身份是两件事、同一次发生：`acl/1` 是普通受保护写（有逆元、可撤销、可重放），
//! `user/1` 是 decision 事件（不碰世界）。两者都入链，读回时只信链。

use crate::engine::Engine;
use crate::instruction::StoredEvent;
use crate::monitor::{parse_event, EventKind, EVENT};
use crate::permission;
use crate::user::{Action, UserId};
use std::io;

pub const USER_CONTRACT: &str = "user/1";
/// 改权限这件事本身也入链：谁在什么时候把哪个 `acl/<id>` 写成了什么。
pub const GRANT_CONTRACT: &str = "grant/1";

/// 权限表的四个动作，也是 `rights` 的固定返回顺序：
/// 同一份权限永远拼成同一个字符串，比较与回写都不用再排序。
pub const RIGHTS: [Action; 4] = [Action::Write, Action::Remove, Action::Undo, Action::Exec];

/// kernel 自己（`0`）永不成为账号；第一个人类 id 固定为 `1`。
const ROOT_ID: u64 = 1;
/// `user/1` payload 的第 3 段。这里只有根账号，所以只有这一个取值。
const ROOT_FLAG: &str = "root";

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Account {
    pub id: u64,
    pub name: String,
    pub root: bool,
}

/// 注册根账号：写 `acl/1`（全部动作）＋ 记一条 `user/1` 决策。
///
/// 发号是 kernel 的动作，所以先确认执行者就是 kernel——不借调用者的写权
/// 「申请」一个根身份；即便有人拿到了写权，`acl/` 也是保留路径，写不进去。
pub fn register_root(engine: &mut Engine, name: &str) -> io::Result<Account> {
    let name = trimmed_name(name)?;
    match engine.user() {
        Some(user) if user.is_kernel() => {}
        Some(user) => {
            return Err(io::Error::new(
                io::ErrorKind::PermissionDenied,
                format!(
                    "only kernel can register the root account; user {} cannot",
                    user.value()
                ),
            ))
        }
        None => {
            return Err(io::Error::new(
                io::ErrorKind::PermissionDenied,
                "user_id required before register_root",
            ))
        }
    }
    if registered(engine)? {
        return Err(io::Error::new(
            io::ErrorKind::AlreadyExists,
            "root account already registered",
        ));
    }

    // 分配即授权：一次普通的受保护写，和 permission_table 测试里的 grant_write 同一条路。
    let rights = [Action::Write, Action::Remove, Action::Undo, Action::Exec];
    let body: String = rights
        .iter()
        .map(|action| format!("{}\n", action.as_str()))
        .collect();
    engine.execute(StoredEvent::redirect(
        permission::path_of(&UserId::new(ROOT_ID)),
        body.into_bytes(),
    ))?;

    engine.event(
        EventKind::Decision,
        USER_CONTRACT,
        &format!("{ROOT_ID}\t{name}\t{ROOT_FLAG}"),
    )?;

    Ok(Account {
        id: ROOT_ID,
        name: name.to_string(),
        root: true,
    })
}

/// 从链上折叠出全部账号，按 seq 顺序。
///
/// payload 读不出来就是 `InvalidData`：账号是「谁是谁」的事实，宁可不给，
/// 也不静默跳过一条坏记录——跳过会让身份列表看起来比实际更干净。
pub fn accounts(engine: &Engine) -> io::Result<Vec<Account>> {
    let mut out = Vec::new();
    for record in engine.records()? {
        if record.kind != EVENT {
            continue;
        }
        // 事件信封坏掉的记录不是用户决策，不在这里判死；只有 user/1 的 payload 才严格。
        let Ok((kind, contract, payload)) = parse_event(&record.payload) else {
            continue;
        };
        if kind != EventKind::Decision || contract != USER_CONTRACT {
            continue;
        }
        out.push(parse_account(&payload)?);
    }
    Ok(out)
}

/// 按 id 找一个账号；没注册过就是 `Ok(None)`，不是错误。
pub fn find(engine: &Engine, id: u64) -> io::Result<Option<Account>> {
    Ok(accounts(engine)?
        .into_iter()
        .find(|account| account.id == id))
}

/// 这个 id 当前持有的动作，按 [`RIGHTS`] 的顺序。
///
/// 从受保护内容读，不从链上「重放一堆授权记录」再自己算一遍：权限表的真相
/// 只有 `acl/<id>` 这一处，`grant/1` 是审计，不是第二份状态。
pub fn rights(engine: &Engine, id: u64) -> io::Result<Vec<Action>> {
    let path = permission::path_of(&UserId::new(id));
    if !engine.workspace().exists_file(&path)? {
        return Ok(Vec::new());
    }
    let body = engine.workspace().read(&path)?;
    let held = permission::parse_rights(&body);
    Ok(RIGHTS
        .iter()
        .copied()
        .filter(|action| held.contains(action))
        .collect())
}

/// 改一个账号的权限表：写 `acl/<id>`，再记一条 `grant/1`。
///
/// 只有两方能改：kernel（写入动作只能由它做，见 `Engine::refuse_self_grant`），
/// 以及**已注册的根账号**。后者是这条命令唯一的人味：root 可以改权限，但改的
/// 那一下仍由 kernel 落笔——所以链上看得到「谁要的」和「谁写的」两件事。
pub fn set_rights(
    engine: &mut Engine,
    actor: &UserId,
    target: u64,
    actions: &[Action],
) -> io::Result<Vec<Action>> {
    if !engine.user().map(UserId::is_kernel).unwrap_or(false) {
        return Err(io::Error::new(
            io::ErrorKind::PermissionDenied,
            "acl/ is reserved: the permission table can only be written by kernel",
        ));
    }
    if !actor.is_kernel() {
        match find(engine, actor.value())? {
            Some(account) if account.root => {}
            Some(_) => {
                return Err(io::Error::new(
                    io::ErrorKind::PermissionDenied,
                    format!(
                    "user {} is not root: only the root account can change the permission table",
                    actor.value()
                ),
                ))
            }
            None => {
                return Err(io::Error::new(
                    io::ErrorKind::PermissionDenied,
                    format!(
                        "user {} is not a registered account: an unregistered caller cannot grant",
                        actor.value()
                    ),
                ))
            }
        }
    }
    if target == 0 {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "kernel has no permission table: id 0 cannot be granted",
        ));
    }
    if find(engine, target)?.is_none() {
        return Err(io::Error::new(
            io::ErrorKind::NotFound,
            format!("user {target} has no account: a right for nobody is not a right"),
        ));
    }

    // 想要的集合先规范化：顺序固定、重复去掉，写完再照文件读回，
    // 返回的是「现在真在表里的」，不是调用方说想要的那个列表。
    let wanted: Vec<Action> = RIGHTS
        .iter()
        .copied()
        .filter(|action| actions.contains(action))
        .collect();
    let body: String = wanted
        .iter()
        .map(|action| format!("{}\n", action.as_str()))
        .collect();
    engine.execute(StoredEvent::redirect(
        permission::path_of(&UserId::new(target)),
        body.into_bytes(),
    ))?;

    let written: Vec<&str> = wanted.iter().map(|action| action.as_str()).collect();
    engine.event(
        EventKind::Decision,
        GRANT_CONTRACT,
        &format!("{target}\t{}\t{}", written.join(","), actor.value()),
    )?;

    rights(engine, target)
}

/// 链上是否已经有根账号决定。只看契约，不看 payload：
/// 哪怕 payload 坏了，这条事实也已经存在，不能再注册一次。
fn registered(engine: &Engine) -> io::Result<bool> {
    for record in engine.records()? {
        if record.kind != EVENT {
            continue;
        }
        let Ok((kind, contract, _)) = parse_event(&record.payload) else {
            continue;
        };
        if kind == EventKind::Decision && contract == USER_CONTRACT {
            return Ok(true);
        }
    }
    Ok(false)
}

fn parse_account(payload: &str) -> io::Result<Account> {
    let fields: Vec<&str> = payload.split('\t').collect();
    if fields.len() != 3 {
        return Err(invalid("user/1 payload must be id\\tname\\troot"));
    }
    let id = fields[0]
        .parse::<u64>()
        .map_err(|_| invalid("user/1 id is not a u64"))?;
    if fields[2] != ROOT_FLAG {
        return Err(invalid("user/1 root flag must be root"));
    }
    Ok(Account {
        id,
        name: fields[1].to_string(),
        root: true,
    })
}

/// 名字先 trim 再用；空名没有身份可言。
///
/// 制表符/换行会撞坏 `user/1` 的 tab 分段与 `acl/` 之外的记录形状，
/// 所以在这里拒绝，而不是写一条之后自己都读不回来的记录。
fn trimmed_name(name: &str) -> io::Result<&str> {
    let name = name.trim();
    if name.is_empty() {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "account name must not be empty",
        ));
    }
    if name.chars().any(|ch| matches!(ch, '\t' | '\n' | '\r')) {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "account name must not contain tabs or newlines: user/1 is tab-separated",
        ));
    }
    Ok(name)
}

fn invalid(message: &'static str) -> io::Error {
    io::Error::new(io::ErrorKind::InvalidData, message)
}
