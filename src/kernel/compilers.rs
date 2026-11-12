//! 语言 compiler 注册：rust / go / py / ts。
//! 调用时 **预替换** 为 FS（及可选 SQL）安全指令，再经 Kernel 门执行。

use crate::capability::Capability;
use crate::kernel::bus::Endpoint;
use crate::kernel::registry::{ContractPolicy, ModuleClass, ModuleReg, Zone};
use crate::machine::Step;
use crate::sql_subset::{self, SafeSql};
use std::io;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Lang {
    Rust,
    Go,
    Py,
    Ts,
}

impl Lang {
    pub fn as_str(self) -> &'static str {
        match self {
            Self::Rust => "rust",
            Self::Go => "go",
            Self::Py => "py",
            Self::Ts => "ts",
        }
    }

    pub fn parse(s: &str) -> io::Result<Self> {
        match s {
            "rust" | "rs" => Ok(Self::Rust),
            "go" => Ok(Self::Go),
            "py" | "python" => Ok(Self::Py),
            "ts" | "typescript" => Ok(Self::Ts),
            _ => Err(io::Error::new(io::ErrorKind::InvalidInput, "unknown lang")),
        }
    }

    pub fn registry_id(self) -> &'static str {
        match self {
            Self::Rust => "compiler.rust",
            Self::Go => "compiler.go",
            Self::Py => "compiler.py",
            Self::Ts => "compiler.ts",
        }
    }

    pub fn default_ext(self) -> &'static str {
        match self {
            Self::Rust => "rs",
            Self::Go => "go",
            Self::Py => "py",
            Self::Ts => "ts",
        }
    }

    pub fn all() -> [Lang; 4] {
        [Self::Rust, Self::Go, Self::Py, Self::Ts]
    }
}

/// go/py/ts 若 `run=true`：不 exec 宿主，仅产出 External run 意图（P8 / 0033）。
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ExternalRunIntent {
    pub lang: Lang,
    pub filename: String,
}

impl ExternalRunIntent {
    pub fn wire_payload(&self) -> String {
        format!(
            "external_run\tlang={}\tfile={}",
            self.lang.as_str(),
            escape_field(&self.filename)
        )
    }
}

/// 预替换结果：只含受保护服务可执行的叶子（FS 写 / rustc·runbin / SQL）。
#[derive(Debug, Clone, PartialEq)]
pub struct PreSubstitute {
    pub lang: Lang,
    pub steps: Vec<Step>,
    pub sql: Vec<SafeSql>,
    pub bash_surface: String,
    /// 仅 Go/Py/Ts 且 `run`：由 Kernel `emit_external_run` 记账。
    pub external_run: Option<ExternalRunIntent>,
}

pub fn external_run_intent(lang: Lang, filename: &str) -> Option<ExternalRunIntent> {
    match lang {
        Lang::Go | Lang::Py | Lang::Ts => Some(ExternalRunIntent {
            lang,
            filename: filename.to_string(),
        }),
        Lang::Rust => None,
    }
}

pub fn emit_external_run_payload(intent: &ExternalRunIntent) -> String {
    intent.wire_payload()
}

fn escape_field(value: &str) -> String {
    value
        .replace('\\', "\\\\")
        .replace('\t', "\\t")
        .replace('\n', "\\n")
}

/// 将「编译并可选跑」意图预替换为 FS/SQL 指令（不直接 exec 宿主 shell）。
pub fn pre_substitute(
    lang: Lang,
    filename: &str,
    source: &str,
    run: bool,
    sql_lines: &[&str],
) -> io::Result<PreSubstitute> {
    validate_filename(filename, lang)?;
    let mut steps = Vec::new();
    let mut bash = String::new();

    // 文件指令预替换 → echo > file（经图 SM / 指令替代）
    let escaped = source.replace('\\', "\\\\").replace('\'', "'\\''");
    // 用 Step::Write 直接表达，避免巨型 echo 行
    steps.push(Step::Write {
        path: filename.to_string(),
        content: source.to_string(),
    });
    bash.push_str(&format!("# pre: write {filename}\n"));

    match lang {
        Lang::Rust => {
            steps.push(Step::Rustc {
                src: filename.to_string(),
            });
            bash.push_str(&format!("rustc {filename}\n"));
            if run {
                let stem = filename
                    .strip_suffix(".rs")
                    .unwrap_or(filename)
                    .to_string();
                steps.push(Step::RunBin { name: stem.clone() });
                bash.push_str(&format!("runbin {stem}\n"));
            }
        }
        Lang::Go | Lang::Py | Lang::Ts => {
            // 无宿主编译器动词：仅落源文件；跑理由 Emitter event 记录（调用方）
            let _ = escaped;
            bash.push_str(&format!(
                "# pre: {lang} source staged; run via external/event if needed\n",
                lang = lang.as_str()
            ));
            if run {
                bash.push_str("# external_run intent → emitter event (no host exec)\n");
            }
        }
    }

    let external_run = if run {
        external_run_intent(lang, filename)
    } else {
        None
    };

    let mut sql = Vec::new();
    for line in sql_lines {
        let stmt = sql_subset::parse(line)?;
        sql.push(stmt);
        steps.push(Step::SafeSql {
            stmt: sql_subset::parse(line)?,
        });
        bash.push_str(&format!("sql {line}\n"));
    }

    Ok(PreSubstitute {
        lang,
        steps,
        sql,
        bash_surface: bash,
        external_run,
    })
}

fn validate_filename(name: &str, lang: Lang) -> io::Result<()> {
    if name.is_empty() || name.contains("..") || name.contains('/') || name.contains('\\') {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            "compiler filename must be single relative name",
        ));
    }
    let ext = lang.default_ext();
    if !name.ends_with(&format!(".{ext}")) {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            format!("expected .{ext} for {}", lang.as_str()),
        ));
    }
    Ok(())
}

/// 四语言注册描述（写入 MetaRegistry）。
pub fn compiler_regs() -> Vec<ModuleReg> {
    Lang::all()
        .into_iter()
        .map(|lang| ModuleReg {
            id: lang.registry_id().into(),
            class: ModuleClass::ProtectedService,
            zone: Some(Zone::Protected),
            // 预替换后走 FS(/Rust)；契约 Full 以便 instruction
            contract: ContractPolicy::Full,
            endpoint: Endpoint::Kernel,
            caps: match lang {
                Lang::Rust => vec![Capability::Fs, Capability::Rust],
                _ => vec![Capability::Fs],
            },
            notes: format!(
                "compiler {}; file(+sql) pre-substituted to FS/SQL instructions",
                lang.as_str()
            ),
        })
        .collect()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn green_rust_presub_has_write_rustc_runbin() {
        let p = pre_substitute(
            Lang::Rust,
            "euler6.rs",
            "fn main(){println!(\"ok\");}",
            true,
            &[],
        )
        .unwrap();
        assert_eq!(p.steps.len(), 3);
        assert!(matches!(p.steps[0], Step::Write { .. }));
        assert!(matches!(p.steps[1], Step::Rustc { .. }));
        assert!(matches!(p.steps[2], Step::RunBin { .. }));
    }

    #[test]
    fn green_py_presub_write_plus_external_run_intent() {
        let p = pre_substitute(Lang::Py, "t.py", "print(1)", true, &[]).unwrap();
        assert_eq!(p.steps.len(), 1);
        assert!(matches!(p.steps[0], Step::Write { .. }));
        let intent = p.external_run.expect("py run → external intent");
        assert_eq!(intent.lang, Lang::Py);
        assert_eq!(intent.filename, "t.py");
        assert!(intent.wire_payload().contains("external_run"));
    }

    #[test]
    fn green_rust_run_has_no_external_intent() {
        let p = pre_substitute(Lang::Rust, "t.rs", "fn main(){}", true, &[]).unwrap();
        assert!(p.external_run.is_none());
    }

    #[test]
    fn green_sql_presub_appended() {
        let sql = "INSERT INTO profile_meta (key, value_json) VALUES ('k', '{}')";
        let p = pre_substitute(Lang::Go, "m.go", "package main", false, &[sql]).unwrap();
        assert!(p.steps.iter().any(|s| matches!(s, Step::SafeSql { .. })));
    }
}
