//! 语言 compiler 注册：rust / go / py / ts。
//! 调用时 **预替换** 为 FS（及可选 SQL）安全指令，再经 Kernel 门执行。

use crate::capability::Capability;
use crate::kernel::bus::Endpoint;
use crate::kernel::registry::{Role, Service};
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

/// 预替换结果：只含受保护服务可执行的叶子（FS 写 / rustc·`./产物` / SQL）。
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
                let stem = filename.strip_suffix(".rs").unwrap_or(filename).to_string();
                steps.push(Step::Run {
                    name: stem.clone(),
                    args: Vec::new(),
                });
                bash.push_str(&format!("./{stem}\n"));
            }
        }
        Lang::Go => {
            // `go build -o` 是**精确文件名**：不带 `.exe` 就真是一个没有扩展名的文件，
            // Windows 的 CreateProcess 不认它当可执行文件（实测「无法在管道中间运行文档」）。
            // 所以扩展名要我们自己给；`Step::Run` 那边会用 `{name}.exe` 去找它。
            let stem = filename.strip_suffix(".go").unwrap_or(filename).to_string();
            let out = if cfg!(windows) {
                format!("{stem}.exe")
            } else {
                stem.clone()
            };
            steps.push(Step::Tool {
                tool: crate::machine::Tool::Go,
                argv: vec!["build".into(), "-o".into(), out.clone(), ".".into()],
                cwd: String::new(),
            });
            bash.push_str(&format!("go build -o {out} .\n"));
            if run {
                steps.push(Step::Run {
                    name: stem.clone(),
                    args: Vec::new(),
                });
                bash.push_str(&format!("./{stem}\n"));
            }
        }
        Lang::Py => {
            // 没有构建步骤：源码就是可执行物。跑＝一条 python 调用。
            if run {
                steps.push(Step::Tool {
                    tool: crate::machine::Tool::Python,
                    argv: vec!["python".into(), filename.to_string()],
                    cwd: String::new(),
                });
                bash.push_str(&format!("python {filename}\n"));
            }
        }
        Lang::Ts => {
            // 同 py：node 自己擦掉类型，没有单独的构建步骤。
            if run {
                steps.push(Step::Tool {
                    tool: crate::machine::Tool::Node,
                    argv: vec!["node".into(), filename.to_string()],
                    cwd: String::new(),
                });
                bash.push_str(&format!("node {filename}\n"));
            }
        }
    }

    // 三种语言现在都产出真的执行步骤，不再需要一个「意图事件」占位。
    // 机制本身留着（`emit_external_run`），给还没有执行面的语言用。
    let external_run: Option<ExternalRunIntent> = None;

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

/// 四语言注册描述（写入 [`crate::kernel::registry::ServiceTable`]）。
/// 角色是**适配器**：只准产出指令，不写世界。
pub fn compiler_services() -> Vec<Service> {
    Lang::all()
        .into_iter()
        .map(|lang| Service {
            id: lang.registry_id().into(),
            role: Role::Adapter,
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
    fn green_rust_presub_has_write_rustc_and_run() {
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
        assert!(matches!(p.steps[2], Step::Run { .. }));
    }

    #[test]
    fn green_go_presub_builds_then_runs() {
        let p = pre_substitute(Lang::Go, "m.go", "package main", true, &[]).unwrap();
        assert_eq!(p.steps.len(), 3);
        assert!(matches!(p.steps[0], Step::Write { .. }));
        match &p.steps[1] {
            Step::Tool { tool, argv, .. } => {
                assert_eq!(*tool, crate::machine::Tool::Go);
                let out = if cfg!(windows) { "m.exe" } else { "m" };
                assert_eq!(argv.join(" "), format!("build -o {out} ."));
            }
            other => panic!("expected a go build step, got {other:?}"),
        }
        assert!(matches!(&p.steps[2], Step::Run { name, .. } if name == "m"));
        assert!(p.bash_surface.contains("go build -o m"));
        assert!(p.external_run.is_none());
    }

    #[test]
    fn green_py_presub_runs_the_file() {
        let p = pre_substitute(Lang::Py, "t.py", "print(1)", true, &[]).unwrap();
        assert_eq!(p.steps.len(), 2);
        match &p.steps[1] {
            Step::Tool { tool, argv, .. } => {
                assert_eq!(*tool, crate::machine::Tool::Python);
                assert_eq!(argv.join(" "), "python t.py");
            }
            other => panic!("expected a python step, got {other:?}"),
        }
        assert!(p.external_run.is_none());
    }

    /// 不跑就只落源文件：py 没有构建步骤，`run=false` 不该产生任何执行。
    #[test]
    fn green_py_without_run_only_writes() {
        let p = pre_substitute(Lang::Py, "t.py", "print(1)", false, &[]).unwrap();
        assert_eq!(p.steps.len(), 1);
        assert!(matches!(p.steps[0], Step::Write { .. }));
    }

    /// ts 直接交给 node（Node 24 默认擦类型）；没有单独的构建步骤。
    #[test]
    fn green_ts_presub_runs_through_node() {
        let p = pre_substitute(Lang::Ts, "t.ts", "const n: number = 1;", true, &[]).unwrap();
        match &p.steps[1] {
            Step::Tool { tool, argv, .. } => {
                assert_eq!(*tool, crate::machine::Tool::Node);
                assert_eq!(argv.join(" "), "node t.ts");
            }
            other => panic!("expected a node step, got {other:?}"),
        }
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

    /// 四个名字、四个别名、四个 id、四个扩展名：一张表要能对上。
    #[test]
    fn green_lang_names_aliases_ids_and_extensions() {
        assert_eq!(Lang::as_str(Lang::Rust), "rust");
        assert_eq!(Lang::as_str(Lang::Go), "go");
        assert_eq!(Lang::as_str(Lang::Py), "py");
        assert_eq!(Lang::as_str(Lang::Ts), "ts");

        for (alias, lang) in [
            ("rust", Lang::Rust),
            ("rs", Lang::Rust),
            ("go", Lang::Go),
            ("py", Lang::Py),
            ("python", Lang::Py),
            ("ts", Lang::Ts),
            ("typescript", Lang::Ts),
        ] {
            assert_eq!(Lang::parse(alias).unwrap(), lang, "{alias}");
        }
        let error = Lang::parse("cobol").unwrap_err();
        assert_eq!(error.kind(), io::ErrorKind::InvalidInput);

        assert_eq!(Lang::registry_id(Lang::Rust), "compiler.rust");
        assert_eq!(Lang::registry_id(Lang::Go), "compiler.go");
        assert_eq!(Lang::registry_id(Lang::Py), "compiler.py");
        assert_eq!(Lang::registry_id(Lang::Ts), "compiler.ts");

        assert_eq!(Lang::default_ext(Lang::Rust), "rs");
        assert_eq!(Lang::default_ext(Lang::Go), "go");
        assert_eq!(Lang::default_ext(Lang::Py), "py");
        assert_eq!(Lang::default_ext(Lang::Ts), "ts");

        assert_eq!(
            Lang::all(),
            [Lang::Rust, Lang::Go, Lang::Py, Lang::Ts],
            "order is part of the table"
        );
    }

    /// 文件名是**单层相对名**：`..`、斜杠、不带扩展名都拒（这也是防穿越的那条线）。
    #[test]
    fn red_compiler_filename_must_be_one_relative_name() {
        for name in ["", "../x.rs", "a/b.rs", "a\\b.rs", "noext", "x.py"] {
            let error = pre_substitute(Lang::Rust, name, "", false, &[]).unwrap_err();
            assert_eq!(
                error.kind(),
                io::ErrorKind::InvalidInput,
                "{name:?} must be refused"
            );
        }
        assert!(pre_substitute(Lang::Rust, "ok.rs", "", false, &[]).is_ok());
        assert!(pre_substitute(Lang::Py, "ok.py", "", false, &[]).is_ok());
        // `.rs` 结尾就够了，但 `..rs` 这种前后都带点的名字仍要过 `..` 这道关。
        assert!(pre_substitute(Lang::Rust, "..rs", "", false, &[]).is_err());
    }

    /// 线上 payload：字段有名字、位置有顺序，转义要吃掉制表/换行。
    #[test]
    fn green_external_run_payload_is_wire_shaped() {
        let intent = ExternalRunIntent {
            lang: Lang::Py,
            filename: "a\tb\nc.py".to_string(),
        };
        assert_eq!(
            intent.wire_payload(),
            "external_run\tlang=py\tfile=a\\tb\\nc.py"
        );
        assert_eq!(
            emit_external_run_payload(&intent),
            "external_run\tlang=py\tfile=a\\tb\\nc.py"
        );
        let rust = ExternalRunIntent {
            lang: Lang::Rust,
            filename: "m.rs".to_string(),
        };
        assert_eq!(rust.wire_payload(), "external_run\tlang=rust\tfile=m.rs");
    }

    /// 只有 go/py/ts 有「外部 run 意图」；rust 是真编译，没有这一层。
    #[test]
    fn green_external_run_intent_only_for_the_interpreted_three() {
        for lang in [Lang::Go, Lang::Py, Lang::Ts] {
            let intent = external_run_intent(lang, "f").expect("these three have an intent");
            assert_eq!(intent.lang, lang);
            assert_eq!(intent.filename, "f");
        }
        assert!(external_run_intent(Lang::Rust, "f").is_none());
    }

    /// 四份注册描述：适配器、走 Kernel、能力按语言分。
    #[test]
    fn green_compiler_services_are_adapters() {
        let services = compiler_services();
        assert_eq!(services.len(), 4);
        let ids: Vec<&str> = services.iter().map(|s| s.id.as_str()).collect();
        assert_eq!(
            ids,
            vec!["compiler.rust", "compiler.go", "compiler.py", "compiler.ts"]
        );
        for service in &services {
            assert_eq!(service.role, Role::Adapter);
            assert_eq!(service.endpoint, Endpoint::Kernel);
            assert!(service.notes.contains("pre-substituted"));
        }
        assert_eq!(
            services[0].caps,
            vec![Capability::Fs, Capability::Rust],
            "only rust needs the Rust capability"
        );
        for service in &services[1..] {
            assert_eq!(service.caps, vec![Capability::Fs]);
        }
    }

    /// 不跑（`run=false`）时 rust 只写+编译，go 只写+构建。
    #[test]
    fn green_no_run_keeps_only_the_build_steps() {
        let rust = pre_substitute(Lang::Rust, "m.rs", "", false, &[]).unwrap();
        assert_eq!(rust.steps.len(), 2);
        assert!(matches!(rust.steps[0], Step::Write { .. }));
        assert!(matches!(rust.steps[1], Step::Rustc { .. }));
        assert!(rust.bash_surface.contains("rustc m.rs"));

        let go = pre_substitute(Lang::Go, "m.go", "", false, &[]).unwrap();
        assert_eq!(go.steps.len(), 2);

        let ts = pre_substitute(Lang::Ts, "m.ts", "", false, &[]).unwrap();
        assert_eq!(ts.steps.len(), 1);
    }
}
