//! Command 块薄路由（BUILD）：解析失败 → 清围栏重试一次 → 再交 `machine::run_planned`。
//! 不做 stream 截断产品化（判决：延后）；不做 F15 wire。

use crate::capability::Caps;
use crate::engine::Engine;
use crate::machine::{self, RunReport};
use std::io;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct RouteReport {
    pub report: RunReport,
    pub retried: bool,
    pub script_used: String,
}

/// 从模型／助手文本抽出可执行脚本行，跑一遍；编译失败则剥 markdown 围栏再试一次。
pub fn route_assistant_script(
    engine: &mut Engine,
    caps: &Caps,
    assistant: &str,
) -> io::Result<RouteReport> {
    let first = extract_script(assistant);
    match try_run(engine, caps, &first)? {
        Ok(report) => Ok(RouteReport {
            report,
            retried: false,
            script_used: first,
        }),
        Err(_) => {
            let second = strip_fences_and_extract(assistant);
            if second == first {
                let report = machine::run(engine, caps, &machine::parse(&first)?)?;
                return Ok(RouteReport {
                    report,
                    retried: false,
                    script_used: first,
                });
            }
            let report = machine::run(engine, caps, &machine::parse(&second)?)?;
            Ok(RouteReport {
                report,
                retried: true,
                script_used: second,
            })
        }
    }
}

fn try_run(engine: &mut Engine, caps: &Caps, script: &str) -> io::Result<Result<RunReport, ()>> {
    let steps = match machine::parse(script) {
        Ok(s) => s,
        Err(_) => return Ok(Err(())),
    };
    if machine::admit_compiled(&steps).is_err() {
        return Ok(Err(()));
    }
    Ok(Ok(machine::run(engine, caps, &steps)?))
}

fn extract_script(text: &str) -> String {
    let mut lines = Vec::new();
    let mut in_fence = false;
    for raw in text.lines() {
        let t = raw.trim();
        if t.starts_with("```") {
            in_fence = !in_fence;
            continue;
        }
        if in_fence {
            if !t.is_empty() {
                lines.push(raw.to_string());
            }
            continue;
        }
        if looks_executable(t) {
            lines.push(raw.to_string());
        }
    }
    let mut out = lines.join("\n");
    if !out.is_empty() && !out.ends_with('\n') {
        out.push('\n');
    }
    out
}

fn strip_fences_and_extract(text: &str) -> String {
    let stripped: String = text
        .lines()
        .filter(|l| !l.trim().starts_with("```"))
        .collect::<Vec<_>>()
        .join("\n");
    extract_script(&stripped)
}

fn looks_executable(line: &str) -> bool {
    if line.is_empty() || line.starts_with('#') {
        return false;
    }
    // 与 complete::is_executable_line 同档的粗门：常见动词起头。
    let first = line.split_whitespace().next().unwrap_or("");
    matches!(
        first,
        "echo"
            | "mkdir"
            | "rm"
            | "cp"
            | "mv"
            | "cat"
            | "sed"
            | "ls"
            | "python"
            | "uv"
            | "go"
            | "node"
            | "npm"
            | "cargo"
            | "rustc"
            | "java"
            | "javac"
            | "git"
            | "curl"
    ) || first.starts_with("./")
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::fs;
    use std::path::PathBuf;
    use std::sync::atomic::{AtomicU64, Ordering};
    use std::time::{SystemTime, UNIX_EPOCH};

    static NEXT: AtomicU64 = AtomicU64::new(0);

    fn temp_engine() -> io::Result<(PathBuf, Engine)> {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .map(|d| d.as_nanos())
            .unwrap_or(0);
        let seq = NEXT.fetch_add(1, Ordering::Relaxed);
        let dir = std::env::temp_dir().join(format!(
            "reassay-cmd-{}-{}-{}",
            std::process::id(),
            nanos,
            seq
        ));
        let _ = fs::remove_dir_all(&dir);
        fs::create_dir_all(&dir)?;
        Ok((
            dir.clone(),
            Engine::open_as(&dir, crate::user::UserId::local())?,
        ))
    }

    fn cleanup(engine: &Engine, dir: &PathBuf) {
        let state = engine.state_dir().to_path_buf();
        let _ = fs::remove_dir_all(dir);
        let _ = fs::remove_dir_all(state);
    }

    #[test]
    fn green_routes_plain_and_retries_fenced() -> io::Result<()> {
        let (dir, mut engine) = temp_engine()?;
        let caps = Caps::default_open();
        let plain = route_assistant_script(&mut engine, &caps, "echo hi > a.txt\n")?;
        assert!(plain.report.ok, "{:?}", plain.report.log);
        assert!(!plain.retried);

        let (dir2, mut engine2) = temp_engine()?;
        let fenced = route_assistant_script(
            &mut engine2,
            &caps,
            "Sure:\n```bash\necho ok > b.txt\n```\n",
        )?;
        assert!(fenced.report.ok, "{:?}", fenced.report.log);
        assert!(engine2.workspace().exists_file("b.txt")?);
        cleanup(&engine, &dir);
        cleanup(&engine2, &dir2);
        Ok(())
    }
}
