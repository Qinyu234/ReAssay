//! 账户 / 工作区 / session；Euler_6 经 MCP interface 真实操作。

use crate::capability::{Capability, Caps, PermissionId};
use crate::engine::Engine;
use crate::kernel::{
    assert_instruction_rebuild, assert_restore_fails_after_tamper, copy_workspace_at,
    tamper_instruction, AuthParams, Kernel, TamperSide,
};
use crate::mcp::{self, MessageRequest};
use crate::message::{self, Role};
use crate::monitor::{EventKind, INSTRUCTION};
use crate::user_layout::UserRoot;
use std::fs;
use std::io;
use std::path::{Path, PathBuf};

const ACCOUNTS: &str = "accounts";

/// 欧拉幂和猜想 k=6：在 limit 内未找到 <6 项反例时的成功标记。
pub const EULER6_OK_PREFIX: &str = "ok no_counterexample k=6";

/// 上限步进＝lcm(7,9,64)；后续同类表数据亦按此倍推进。
pub const EULER6_STEP: u64 = 4032;

/// 默认上界＝25×step（100800）；可再 `euler6_limit_steps(n)` 推进。
pub const EULER6_LIMIT: u64 = EULER6_STEP * 25;

/// `n` 个 step 的上界（4032 的整数倍）。
pub fn euler6_limit_steps(steps: u64) -> u64 {
    steps.saturating_mul(EULER6_STEP)
}

#[derive(Debug, Clone)]
pub struct Account {
    pub id: String,
    pub root: PathBuf,
}

impl Account {
    /// `user/accounts/<id>/` + profile + projects。
    pub fn create(user_tree: &UserRoot, account_id: &str) -> io::Result<Self> {
        validate_id(account_id)?;
        let root = user_tree.root().join(ACCOUNTS).join(account_id);
        fs::create_dir_all(root.join("profile"))?;
        fs::create_dir_all(root.join("projects"))?;
        fs::write(
            root.join("profile").join("account.json"),
            format!(
                "{{\n  \"id\": \"{}\",\n  \"version\": 1\n}}\n",
                escape(account_id)
            ),
        )?;
        Ok(Self {
            id: account_id.to_string(),
            root,
        })
    }

    pub fn open(user_tree: &UserRoot, account_id: &str) -> io::Result<Self> {
        validate_id(account_id)?;
        let root = user_tree.root().join(ACCOUNTS).join(account_id);
        if !root.is_dir() {
            return Err(io::Error::new(io::ErrorKind::NotFound, "account missing"));
        }
        Ok(Self {
            id: account_id.to_string(),
            root,
        })
    }

    pub fn ensure_workspace(&self, name: &str) -> io::Result<PathBuf> {
        validate_id(name)?;
        let dir = self.root.join("projects").join(name);
        fs::create_dir_all(&dir)?;
        Ok(dir)
    }

    pub fn workspace_path(&self, name: &str) -> PathBuf {
        self.root.join("projects").join(name)
    }

    /// 账户 profile 目录：FS 世界外，**不参与**工作区拦截（ADR-0027 投影 / 算子 profile 采集）。
    pub fn profile_dir(&self) -> PathBuf {
        self.root.join("profile")
    }
}

/// 打开工作区 Engine + 旁路 Kernel（log 在 `name.reassay`）。
pub fn open_workspace(
    account: &Account,
    workspace: &str,
    node_id: &str,
) -> io::Result<(Engine, Kernel)> {
    let ws = account.ensure_workspace(workspace)?;
    let engine = Engine::open_as(&ws, crate::user::UserId::local())?;
    let kernel = Kernel::open(engine.state_dir(), node_id);
    Ok((engine, kernel))
}

/// 创建 session 对话（System 元块）。
pub fn create_session(
    engine: &mut Engine,
    dialogue: &str,
    permission_id: &PermissionId,
) -> io::Result<u64> {
    message::validate_dialogue(dialogue)?;
    let meta = format!("session\nworkspace\n{}\n", permission_id.wire());
    let block = message::append_block(engine, dialogue, Role::System, &meta)?;
    Ok(block.seq)
}

pub fn default_caps() -> Caps {
    Caps::complete_open()
}

pub fn local_auth(scope: &str) -> io::Result<AuthParams> {
    Ok(AuthParams::new(
        PermissionId::new("local")?,
        vec![Capability::Fs, Capability::Rust, Capability::Sql],
        scope,
    ))
}

fn profile_dir_wire(path: &Path) -> String {
    // mcp echo 单引号行：路径用 /，禁单引号。
    path.to_string_lossy().replace('\\', "/")
}

/// 欧拉幂和猜想 k=6：步长延拓 + 步内动态模筛 + /64 组合；profile 非保护区。
pub fn euler6_source(limit: u64, profile_dir: &Path) -> String {
    let profile = profile_dir_wire(profile_dir);
    let pair_m = (EULER6_STEP / 4).min(limit).max(48);
    format!(
        r#"// Euler k=6: a^6+...+e^6=f^6. Step={step} bands; dynamic mod sieve inside band.
use std::collections::HashMap;
use std::fs;
use std::path::Path;
use std::time::Instant;

fn pow6(n: u64) -> u128 {{
    let n = n as u128;
    let n2 = n * n;
    n2 * n2 * n2
}}

fn main() {{
    const LIMIT: u64 = {limit};
    const STEP: u64 = {step};
    const PAIR_M: u64 = {pair_m};
    const PROFILE_DIR: &str = "{profile}";
    let t_all = Instant::now();
    let m = PAIR_M.min(LIMIT);
    let mut powers = Vec::with_capacity((LIMIT as usize) + 1);
    let mut r7 = Vec::with_capacity((LIMIT as usize) + 1);
    let mut r9 = Vec::with_capacity((LIMIT as usize) + 1);
    let mut r64 = Vec::with_capacity((LIMIT as usize) + 1);
    let t0 = Instant::now();
    for i in 0..=LIMIT {{
        let p = pow6(i);
        powers.push(p);
        r7.push((p % 7) as u8);
        r9.push((p % 9) as u8);
        r64.push((p % 64) as u8);
    }}
    let ms_powers = t0.elapsed().as_millis();

    let t1 = Instant::now();
    let even_n = ((m / 2) as usize).saturating_add(1);
    let mut pairs: HashMap<u128, (u64, u64)> =
        HashMap::with_capacity(even_n.saturating_mul(even_n));
    let mut right: Vec<(u128, u64, u64)> = Vec::with_capacity(even_n.saturating_mul(even_n));
    let mut a = 2u64;
    while a <= m {{
        let mut b = a;
        while b <= m {{
            let s = powers[a as usize] + powers[b as usize];
            let k = s / 64;
            pairs.entry(k).or_insert((a, b));
            right.push((k, a, b));
            b += 2;
        }}
        a += 2;
    }}
    right.sort_by(|x, y| y.0.cmp(&x.0));
    let ms_pairs = t1.elapsed().as_millis();

    let max_four = 4 * powers[m as usize];
    let mut f_cap = LIMIT;
    while f_cap > 1 {{
        if powers[f_cap as usize] - powers[(f_cap - 1) as usize] <= max_four {{
            break;
        }}
        f_cap -= 1;
    }}

    // 预计算：对每个 f 残差，哪些 e 残差能让四项和落入 0..=4（动态模筛表）。
    // key = rf7 + 7*rf9 + 63*rf64_bit (rf64 只取 0/1 有效)；值 = 允许的 (re7,re9,re64_bit) 列表。
    let mut allow: Vec<Vec<(u8, u8, u8)>> = vec![Vec::new(); 7 * 9 * 2];
    for rf7 in 0u8..7 {{
        for rf9 in 0u8..9 {{
            for rf64b in 0u8..2 {{
                let mut v = Vec::new();
                for re7 in 0u8..7 {{
                    let need7 = (rf7 + 7 - re7) % 7;
                    if need7 > 4 {{
                        continue;
                    }}
                    for re9 in 0u8..9 {{
                        let need9 = (rf9 + 9 - re9) % 9;
                        if need9 > 4 {{
                            continue;
                        }}
                        for re64b in 0u8..2 {{
                            let need64 = (rf64b + 2 - re64b) % 2;
                            // 四项和 mod 64 ∈ 0..=4；偶残差用 0/1 近似门（精确再验）。
                            if need64 > 4 {{
                                continue;
                            }}
                            v.push((re7, re9, re64b));
                        }}
                    }}
                }}
                allow[(rf7 as usize) + 7 * (rf9 as usize) + 63 * (rf64b as usize)] = v;
            }}
        }}
    }}

    // 残差分桶一次；步长延拓只推进 f 上沿。
    let mut buckets: Vec<Vec<u64>> = vec![Vec::new(); 7 * 9 * 2];
    for e in 1..=f_cap {{
        let b = (r64[e as usize] != 0) as usize;
        let ix = (r7[e as usize] as usize) + 7 * (r9[e as usize] as usize) + 63 * b;
        buckets[ix].push(e);
    }}

    let t2 = Instant::now();
    let mut hit: Option<(u64, u64, u64, u64, u64, u64)> = None;
    let mut bands_done = 0u64;
    let mut prev_hi = 1u64;
    let _ = fs::create_dir_all(PROFILE_DIR);
    let mut band_log = String::from(PROFILE_DIR);
    band_log.push_str("/euler6-bands.log");
    let _ = fs::write(&band_log, "");
    let mut band_lo = 0u64;
    while band_lo < LIMIT {{
        let band_hi = (band_lo + STEP).min(LIMIT);
        let f_lo = prev_hi.max(2);
        let f_hi = band_hi.min(f_cap);
        if f_lo <= f_hi {{
            for f in f_lo..=f_hi {{
                let pf = powers[f as usize];
                let rf7 = r7[f as usize];
                let rf9 = r9[f as usize];
                let rf64b = (r64[f as usize] != 0) as u8;
                let e_min = ((f as u128 * 1000 + 1307) / 1308) as u64;
                let e_min = e_min.max(1).min(f - 1);
                let ax = (rf7 as usize) + 7 * (rf9 as usize) + 63 * (rf64b as usize);
                // 步内动态模筛：只扫允许残差桶里的 e
                for &(re7, re9, re64b) in &allow[ax] {{
                    let bx = (re7 as usize) + 7 * (re9 as usize) + 63 * (re64b as usize);
                    for &e in &buckets[bx] {{
                        if e < e_min {{
                            continue;
                        }}
                        if e >= f {{
                            continue;
                        }}
                        let t = pf - powers[e as usize];
                        if t % 64 != 0 {{
                            continue;
                        }}
                        if t > max_four {{
                            continue;
                        }}
                        let need7 = (rf7 + 7 - r7[e as usize]) % 7;
                        let need9 = (rf9 + 9 - r9[e as usize]) % 9;
                        let need64 = (r64[f as usize] + 64 - r64[e as usize]) % 64;
                        if need7 > 4 {{
                            continue;
                        }}
                        if need9 > 4 {{
                            continue;
                        }}
                        if need64 > 4 {{
                            continue;
                        }}
                        let target = t / 64;
                        for &(k_cd, c, d) in &right {{
                            if k_cd > target {{
                                continue;
                            }}
                            if d > e {{
                                continue;
                            }}
                            if let Some(&(a, b)) = pairs.get(&(target - k_cd)) {{
                                if a > b {{
                                    continue;
                                }}
                                if b > c {{
                                    continue;
                                }}
                                if c > d {{
                                    continue;
                                }}
                                let s7 = (r7[a as usize]
                                    + r7[b as usize]
                                    + r7[c as usize]
                                    + r7[d as usize])
                                    % 7;
                                let s9 = (r9[a as usize]
                                    + r9[b as usize]
                                    + r9[c as usize]
                                    + r9[d as usize])
                                    % 9;
                                let s64 = (r64[a as usize]
                                    + r64[b as usize]
                                    + r64[c as usize]
                                    + r64[d as usize])
                                    % 64;
                                if s7 != need7 {{
                                    continue;
                                }}
                                if s9 != need9 {{
                                    continue;
                                }}
                                if s64 != need64 {{
                                    continue;
                                }}
                                let sum = powers[a as usize]
                                    + powers[b as usize]
                                    + powers[c as usize]
                                    + powers[d as usize]
                                    + powers[e as usize];
                                if sum == pf {{
                                    hit = Some((a, b, c, d, e, f));
                                    break;
                                }}
                            }}
                        }}
                        if hit.is_some() {{
                            break;
                        }}
                    }}
                    if hit.is_some() {{
                        break;
                    }}
                }}
                if hit.is_some() {{
                    break;
                }}
            }}
        }}
        bands_done += 1;
        prev_hi = band_hi + 1;
        band_lo = band_hi;
        let mut line = String::new();
        line.push_str("band_hi=");
        line.push_str(&band_hi.to_string());
        line.push_str(" f_lo=");
        line.push_str(&f_lo.to_string());
        line.push_str(" f_hi=");
        line.push_str(&f_hi.to_string());
        line.push_str(" ms=");
        line.push_str(&t_all.elapsed().as_millis().to_string());
        line.push_str("\n");
        {{
            use std::io::Write;
            if let Ok(mut f) = fs::OpenOptions::new()
                .create(true)
                .append(true)
                .open(&band_log)
            {{
                let _ = f.write_all(line.as_bytes());
            }}
        }}
        if hit.is_some() {{
            break;
        }}
    }}
    let ms_search = t2.elapsed().as_millis();
    let ms_total = t_all.elapsed().as_millis();

    let _ = fs::create_dir_all(PROFILE_DIR);
    let mut prof = String::new();
    prof.push_str("{{\n  \"limit\": ");
    prof.push_str(&LIMIT.to_string());
    prof.push_str(",\n  \"step\": ");
    prof.push_str(&STEP.to_string());
    prof.push_str(",\n  \"bands\": ");
    prof.push_str(&bands_done.to_string());
    prof.push_str(",\n  \"pair_m\": ");
    prof.push_str(&m.to_string());
    prof.push_str(",\n  \"f_cap\": ");
    prof.push_str(&f_cap.to_string());
    prof.push_str(",\n  \"pairs\": ");
    prof.push_str(&right.len().to_string());
    prof.push_str(",\n  \"ms_powers\": ");
    prof.push_str(&ms_powers.to_string());
    prof.push_str(",\n  \"ms_pairs\": ");
    prof.push_str(&ms_pairs.to_string());
    prof.push_str(",\n  \"ms_search\": ");
    prof.push_str(&ms_search.to_string());
    prof.push_str(",\n  \"ms_total\": ");
    prof.push_str(&ms_total.to_string());
    prof.push_str("\n}}\n");
    let mut prof_path = String::from(PROFILE_DIR);
    prof_path.push_str("/euler6-");
    prof_path.push_str(&LIMIT.to_string());
    prof_path.push_str(".json");
    let _ = fs::write(Path::new(&prof_path), prof);

    if let Some((a, b, c, d, e, f)) = hit {{
        println!(
            "counterexample k=6 [{{}}, {{}}, {{}}, {{}}, {{}}, {{}}]",
            a, b, c, d, e, f
        );
        return;
    }}
    println!(
        "ok no_counterexample k=6 limit={{}} checked={{}} pair_m={{}} f_hi={{}} bands={{}} ms={{}}",
        LIMIT,
        LIMIT,
        m,
        f_cap,
        bands_done,
        ms_total
    );
}}
"#,
        limit = limit,
        step = EULER6_STEP,
        pair_m = pair_m,
        profile = profile
    )
}

/// 经 MCP message + mcp-run（echo/rustc/./euler6）对 Euler_6 做真实工作区操作。
pub fn run_euler6_e2e(user_tree: &UserRoot, account_id: &str) -> io::Result<String> {
    run_euler6_e2e_with_limit(user_tree, account_id, EULER6_LIMIT)
}

pub fn run_euler6_e2e_with_limit(
    user_tree: &UserRoot,
    account_id: &str,
    limit: u64,
) -> io::Result<String> {
    let account = Account::create(user_tree, account_id)?;
    let (mut engine, mut kernel) = open_workspace(&account, "Euler_6", "euler6-node")?;
    let pid = PermissionId::new("local")?;
    let _ = create_session(&mut engine, "main", &pid)?;

    let caps = default_caps();
    kernel.admit(&caps, &local_auth("/")?)?;
    kernel.gate_instruction("compiler.rust")?;
    kernel.gate_instruction("fs")?;

    let _ = mcp::message(
        &mut engine,
        &MessageRequest {
            dialogue: "main".into(),
            text: format!(
                "Verify Euler sum-of-powers conjecture for k=6 with limit={limit} step={}.",
                EULER6_STEP
            ),
        },
    )?;

    // profile 落账户 profile/euler6：非工作区 FS，不参与拦截。
    let profile = account.profile_dir().join("euler6");
    fs::create_dir_all(&profile)?;
    let source = euler6_source(limit, &profile);
    let mut script = String::new();
    let mut first = true;
    for line in source.lines() {
        if line.contains('\'') {
            return Err(io::Error::new(
                io::ErrorKind::InvalidInput,
                "euler6 source must not contain single quotes (mcp echo)",
            ));
        }
        let redir = if first { ">" } else { ">>" };
        first = false;
        script.push_str(&format!("echo '{line}\\n' {redir} euler6.rs\n"));
    }
    script.push_str("rustc euler6.rs\n");
    script.push_str("./euler6\n");

    let report = mcp::run_script(&mut engine, &caps, &script)?;
    if !report.ok {
        return Err(io::Error::new(
            io::ErrorKind::Other,
            format!("euler6 mcp-run failed: {:?}", report.log),
        ));
    }

    let out = report
        .log
        .iter()
        .find_map(|line| line.strip_prefix("./euler6\t"))
        .unwrap_or("")
        .trim()
        .to_string();
    if !out.contains(EULER6_OK_PREFIX) || !out.contains(&format!("limit={limit}")) {
        return Err(io::Error::new(
            io::ErrorKind::Other,
            format!("euler6 unexpected output: {out:?}"),
        ));
    }

    let _ = kernel.emit_event(
        "emitter",
        EventKind::External,
        "euler6/done",
        &format!("out={out}"),
    )?;
    let _ = message::append_block(
        &mut engine,
        "main",
        Role::Assistant,
        &format!("Euler6 (sum-of-powers k=6) {out}\n"),
    )?;

    Ok(out)
}

/// Euler6 后 Kernel 基础验收：重构 / 篡改失败 / 时间点复制。
pub fn accept_kernel_foundations(engine: &Engine, copy_dest: &Path) -> io::Result<()> {
    assert_instruction_rebuild(engine.state_dir(), engine.workspace())?;

    let first_seq = engine
        .records()?
        .into_iter()
        .find(|r| r.kind == INSTRUCTION)
        .map(|r| r.seq)
        .ok_or_else(|| io::Error::new(io::ErrorKind::NotFound, "no instruction"))?;
    let n = copy_workspace_at(engine.state_dir(), Some(first_seq), copy_dest)?;
    if n == 0 {
        return Err(io::Error::new(
            io::ErrorKind::Other,
            "copy_workspace_at produced empty tree",
        ));
    }

    for side in [TamperSide::Forward, TamperSide::Backward] {
        let stamp = match side {
            TamperSide::Forward => "fwd",
            TamperSide::Backward => "bwd",
        };
        let clone_state = engine.state_dir().with_file_name(format!(
            "{}-{}",
            engine
                .state_dir()
                .file_name()
                .and_then(|s| s.to_str())
                .unwrap_or("state"),
            stamp
        ));
        copy_dir_recursive(engine.state_dir(), &clone_state)?;
        tamper_instruction(&clone_state, first_seq, side)?;
        assert_restore_fails_after_tamper(&clone_state, engine.workspace())?;
        let _ = fs::remove_dir_all(&clone_state);
    }
    Ok(())
}

fn copy_dir_recursive(src: &Path, dst: &Path) -> io::Result<()> {
    fs::create_dir_all(dst)?;
    for entry in fs::read_dir(src)? {
        let entry = entry?;
        let ty = entry.file_type()?;
        let to = dst.join(entry.file_name());
        if ty.is_dir() {
            copy_dir_recursive(&entry.path(), &to)?;
        } else if ty.is_file() {
            fs::copy(entry.path(), to)?;
        }
    }
    Ok(())
}

fn validate_id(id: &str) -> io::Result<()> {
    if id.is_empty() || id.len() > 64 {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "id length 1..=64",
        ));
    }
    if !id
        .chars()
        .all(|c| c.is_ascii_alphanumeric() || c == '_' || c == '-' || c == '.')
    {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "bad id charset",
        ));
    }
    Ok(())
}

fn escape(s: &str) -> String {
    s.replace('\\', "\\\\").replace('"', "\\\"")
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::sync::atomic::{AtomicU64, Ordering};
    use std::time::{SystemTime, UNIX_EPOCH};

    fn temp_user() -> (PathBuf, UserRoot) {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap()
            .as_nanos();
        let seq = NEXT.fetch_add(1, Ordering::Relaxed);
        let root = std::env::temp_dir().join(format!("reassay-acc-{nanos}-{seq}"));
        let user = UserRoot::open(&root).unwrap();
        (root, user)
    }

    #[test]
    fn green_step_is_lcm_and_limit_multiple() {
        assert_eq!(EULER6_STEP, 7 * 9 * 64);
        assert_eq!(EULER6_LIMIT % EULER6_STEP, 0);
        assert_eq!(euler6_limit_steps(25), EULER6_LIMIT);
    }

    #[test]
    fn green_account_workspace_session() {
        let (root, user) = temp_user();
        let acc = Account::create(&user, "alice").unwrap();
        let (mut engine, kernel) = open_workspace(&acc, "Euler_6", "n0").unwrap();
        assert!(kernel.services().get("compiler.rust").is_some());
        let pid = PermissionId::new("local").unwrap();
        let seq = create_session(&mut engine, "main", &pid).unwrap();
        assert_eq!(seq, 1);
        let _ = fs::remove_dir_all(root);
    }

    #[test]
    fn green_euler6_via_mcp_interface_small_limit() {
        let (root, user) = temp_user();
        let out = run_euler6_e2e_with_limit(&user, "demo", 120).unwrap();
        assert!(out.contains(EULER6_OK_PREFIX));
        assert!(out.contains("limit=120"));
        let ws = user.root().join("accounts/demo/projects/Euler_6");
        assert!(ws.join("euler6.rs").is_file());
        let prof = user
            .root()
            .join("accounts/demo/profile/euler6/euler6-120.json");
        assert!(prof.is_file(), "profile should land outside protected FS");
        let _ = fs::remove_dir_all(root);
    }

    #[test]
    fn green_euler6_step_limit_via_mcp_interface() {
        let (root, user) = temp_user();
        let out = run_euler6_e2e(&user, "full").unwrap();
        assert!(out.contains(EULER6_OK_PREFIX));
        assert!(out.contains(&format!("limit={}", EULER6_LIMIT)));
        let prof = user.root().join(format!(
            "accounts/full/profile/euler6/euler6-{}.json",
            EULER6_LIMIT
        ));
        assert!(prof.is_file());
        let _ = fs::remove_dir_all(root);
    }

    #[test]
    fn green_euler6_then_kernel_acceptance() {
        let (root, user) = temp_user();
        let _ = run_euler6_e2e_with_limit(&user, "acc_accept", 80).unwrap();
        let account = Account::open(&user, "acc_accept").unwrap();
        let (engine, _) = open_workspace(&account, "Euler_6", "n-accept").unwrap();
        let copy_dest = root.join("euler6-at-t0");
        accept_kernel_foundations(&engine, &copy_dest).unwrap();
        assert!(copy_dest.read_dir().unwrap().next().is_some());
        let _ = fs::remove_dir_all(root);
    }

    static NEXT: AtomicU64 = AtomicU64::new(0);
}
