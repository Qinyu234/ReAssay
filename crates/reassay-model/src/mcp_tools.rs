//! 从 `data/fs/tools/{base,append}/*.json` 加载 MCP Tool；`tools/call` → `x-reassay.bash` → SM。
//! 加载序：base → append（同名覆盖）。

use reassay::capability::Caps;
use reassay::engine::Engine;
use reassay::machine;
use serde_json::{json, Map, Value};
use std::collections::BTreeMap;
use std::fs;
use std::io;
use std::path::{Path, PathBuf};

pub const TOOLS_REL: &str = "data/fs/tools";
pub const TOOLS_BASE: &str = "base";
pub const TOOLS_APPEND: &str = "append";

#[derive(Debug, Clone)]
pub struct McpTool {
    pub name: String,
    pub description: String,
    pub input_schema: Value,
    pub annotations: Option<Value>,
    pub bash_template: Option<String>,
    pub source: PathBuf,
}

#[derive(Debug, Clone)]
pub struct CallResult {
    pub content: Vec<Value>,
    pub is_error: bool,
    pub bash: String,
    pub log: Vec<String>,
}

/// 仓库根下的 `data/fs/tools`。
pub fn default_tools_root() -> PathBuf {
    for candidate in [
        TOOLS_REL,
        &format!("../{TOOLS_REL}"),
        &format!("../../{TOOLS_REL}"),
    ] {
        let path = Path::new(candidate);
        if path.is_dir() {
            return path.to_path_buf();
        }
    }
    PathBuf::from(TOOLS_REL)
}

pub fn default_tools_dir() -> PathBuf {
    default_tools_root().join(TOOLS_BASE)
}

/// `base` 然后 `append`；同名工具后者覆盖。
pub fn load_layered(root: impl AsRef<Path>) -> io::Result<Vec<McpTool>> {
    let root = root.as_ref();
    let mut by_name: BTreeMap<String, McpTool> = BTreeMap::new();
    for layer in [TOOLS_BASE, TOOLS_APPEND] {
        let dir = root.join(layer);
        if !dir.is_dir() {
            continue;
        }
        for tool in load_dir(&dir)? {
            by_name.insert(tool.name.clone(), tool);
        }
    }
    if by_name.is_empty() && !root.join(TOOLS_BASE).is_dir() {
        return Err(io::Error::new(
            io::ErrorKind::NotFound,
            format!("tools root missing base: {}", root.display()),
        ));
    }
    Ok(by_name.into_values().collect())
}

pub fn load_dir(dir: impl AsRef<Path>) -> io::Result<Vec<McpTool>> {
    let dir = dir.as_ref();
    if !dir.is_dir() {
        return Err(io::Error::new(
            io::ErrorKind::NotFound,
            format!("tools dir missing: {}", dir.display()),
        ));
    }
    let mut tools = Vec::new();
    let mut entries: Vec<_> = fs::read_dir(dir)?.filter_map(|e| e.ok()).collect();
    entries.sort_by_key(|e| e.file_name());
    for entry in entries {
        let path = entry.path();
        if path.extension().and_then(|s| s.to_str()) != Some("json") {
            continue;
        }
        tools.push(load_file(&path)?);
    }
    Ok(tools)
}

pub fn load_file(path: &Path) -> io::Result<McpTool> {
    let text = fs::read_to_string(path)?;
    let value: Value = serde_json::from_str(&text)
        .map_err(|e| io::Error::new(io::ErrorKind::InvalidData, e.to_string()))?;
    let name = value
        .get("name")
        .and_then(Value::as_str)
        .ok_or_else(|| invalid("tool missing name"))?
        .to_string();
    let description = value
        .get("description")
        .and_then(Value::as_str)
        .unwrap_or("")
        .to_string();
    let input_schema = value
        .get("inputSchema")
        .cloned()
        .unwrap_or_else(|| json!({"type": "object", "properties": {}}));
    let annotations = value.get("annotations").cloned();
    let bash_template = value
        .pointer("/x-reassay/bash")
        .and_then(Value::as_str)
        .map(str::to_string);
    Ok(McpTool {
        name,
        description,
        input_schema,
        annotations,
        bash_template,
        source: path.to_path_buf(),
    })
}

/// MCP `tools/list` result 形状（无 jsonrpc 信封）。
pub fn list_result(tools: &[McpTool]) -> Value {
    let listed: Vec<Value> = tools
        .iter()
        .map(|tool| {
            let mut obj = json!({
                "name": tool.name,
                "description": tool.description,
                "inputSchema": tool.input_schema,
            });
            if let Some(ann) = &tool.annotations {
                obj["annotations"] = ann.clone();
            }
            obj
        })
        .collect();
    json!({ "tools": listed })
}

pub fn find<'a>(tools: &'a [McpTool], name: &str) -> Option<&'a McpTool> {
    tools.iter().find(|t| t.name == name)
}

/// 将 MCP `tools/call` 参数代入 `x-reassay.bash`，经拦截 SM 执行。
pub fn call(
    engine: &mut Engine,
    caps: &Caps,
    tool: &McpTool,
    arguments: &Value,
) -> io::Result<CallResult> {
    let Some(template) = tool.bash_template.as_deref() else {
        return Ok(CallResult {
            content: vec![json!({
                "type": "text",
                "text": format!("tool {} has no x-reassay.bash mapping", tool.name)
            })],
            is_error: true,
            bash: String::new(),
            log: Vec::new(),
        });
    };
    let args = arguments.as_object().ok_or_else(|| {
        io::Error::new(
            io::ErrorKind::InvalidInput,
            "arguments must be a JSON object",
        )
    })?;
    let bash = render_bash(template, args)?;
    // 脚本注册/代入的 lint 两分：能自动处理的先处理，处理不了的拒在入口。
    // 自动处理只做无损归一（首尾/连续空白），语义形状一律不替用户猜。
    let bash = lint_or_fix_bash(template, &bash)?;
    let steps = machine::parse(&bash)?;
    let report = machine::run(engine, caps, &steps)?;
    let text = if report.log.is_empty() {
        format!("ok={}", report.ok)
    } else {
        report.log.join("\n")
    };
    Ok(CallResult {
        content: vec![json!({ "type": "text", "text": text })],
        is_error: !report.ok,
        bash,
        log: report.log,
    })
}

/// MCP `tools/call` result 形状。
pub fn call_result(result: &CallResult) -> Value {
    json!({
        "content": result.content,
        "isError": result.is_error,
        "bash": result.bash,
    })
}

fn render_bash(template: &str, args: &Map<String, Value>) -> io::Result<String> {
    let mut out = template.to_string();
    // 长 key 优先，避免 {path} 被 {p} 误伤
    let mut keys: Vec<&String> = args.keys().collect();
    keys.sort_by_key(|k| std::cmp::Reverse(k.len()));
    for key in keys {
        let token = format!("{{{key}}}");
        let raw = match &args[key] {
            Value::String(s) => s.clone(),
            Value::Number(n) => n.to_string(),
            Value::Bool(b) => b.to_string(),
            Value::Null => String::new(),
            other => {
                return Err(io::Error::new(
                    io::ErrorKind::InvalidInput,
                    format!("arg {key} must be scalar, got {other}"),
                ))
            }
        };
        if raw.contains('\n') || raw.contains('\r') {
            return Err(io::Error::new(
                io::ErrorKind::InvalidInput,
                format!("arg {key} must be single-line for bash SM"),
            ));
        }
        out = out.replace(&token, &raw);
    }
    if out.contains('{') && out.contains('}') {
        return Err(io::Error::new(
            io::ErrorKind::InvalidInput,
            format!("unsubstituted placeholders remain: {out}"),
        ));
    }
    Ok(out)
}

/// lint 的两分：无损归一先做，剩下的注入形状拒在入口（不写 denial）。
///
/// 自动处理：连续空白→单空格、首尾空白——都不改变命令语义。
/// 必须拒：`;` `&&` `||` `$(` 反引号 `|&`、`..` 逃逸、模板外的管道/重定向、
/// 以及代入后残留的占位符（`{`。`render_bash` 已拒）。
/// 不做：不自动去掉元字符（那会静默改变用户意图），不猜转义。
pub fn lint_or_fix_bash(template: &str, bash: &str) -> io::Result<String> {
    // 只 trim 首尾：内部空白可能是引号内的内容（echo "a  b"），压掉就改语义。
    let normalized = bash.trim();

    const META: [&str; 8] = [";", "&&", "||", "$(", "`", "\n", "\r", "|&"];
    if let Some(hit) = META.iter().find(|m| normalized.contains(**m)) {
        return Err(invalid(&format!(
            "rendered script contains shell metacharacter {hit:?}; rewrite the tool mapping"
        )));
    }
    let words: Vec<&str> = normalized.split_whitespace().collect();
    if let Some(seg) = words
        .iter()
        .find(|w| w.split(['/', '\\']).any(|p| p == ".."))
    {
        return Err(invalid(&format!(
            "rendered script escapes the workspace via {seg:?}"
        )));
    }
    // 管道/重定向合法但只能来自模板；参数代入不得造出新结构。
    for (name, needle) in [("pipe", "|"), ("redirect", " > "), ("append", ">>")] {
        if normalized.matches(needle).count() > template.matches(needle).count() {
            return Err(invalid(&format!(
                "rendered script injected a new {name}; rewrite the tool mapping"
            )));
        }
    }
    Ok(normalized.to_string())
}

fn invalid(message: &str) -> io::Error {
    io::Error::new(io::ErrorKind::InvalidData, message.to_string())
}

#[cfg(test)]
mod tests {
    use super::*;
    use reassay::capability::Caps;
    use std::sync::atomic::{AtomicU64, Ordering};
    use std::time::{SystemTime, UNIX_EPOCH};

    static NEXT: AtomicU64 = AtomicU64::new(0);

    fn temp_engine() -> (PathBuf, Engine) {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap()
            .as_nanos();
        let seq = NEXT.fetch_add(1, Ordering::Relaxed);
        let dir = std::env::temp_dir().join(format!(
            "reassay-mcp-tools-{}-{}-{}",
            std::process::id(),
            nanos,
            seq
        ));
        fs::create_dir_all(&dir).unwrap();
        let engine = Engine::open_as(&dir, reassay::user::UserId::local()).unwrap();
        (dir, engine)
    }

    #[test]
    fn loads_repo_tools_and_lists_mcp_shape() {
        let root = Path::new(env!("CARGO_MANIFEST_DIR")).join("../../data/fs/tools");
        let tools = load_layered(&root).unwrap();
        assert!(tools.iter().any(|t| t.name == "fs_write"));
        let listed = list_result(&tools);
        let arr = listed["tools"].as_array().unwrap();
        assert!(arr.len() >= 5);
        assert!(arr.iter().any(|t| t["name"] == "fs_write"));
        assert!(arr.iter().any(|t| t.get("inputSchema").is_some()));
    }

    #[test]
    fn call_fs_write_via_bash_mapping() {
        let root = Path::new(env!("CARGO_MANIFEST_DIR")).join("../../data/fs/tools");
        let tools = load_layered(&root).unwrap();
        let tool = find(&tools, "fs_write").unwrap();
        let (root, mut engine) = temp_engine();
        let result = call(
            &mut engine,
            &Caps::default_open(),
            tool,
            &json!({"path": "a.txt", "content": "hi"}),
        )
        .unwrap();
        assert!(!result.is_error);
        assert_eq!(result.bash, "echo hi > a.txt");
        // `echo hi > a.txt` 在 bash 里写的是 `hi\n`——映射成 echo 就得照这个来。
        assert_eq!(engine.workspace().read("a.txt").unwrap(), "hi\n");
        fs::remove_dir_all(root).unwrap();
    }

    #[test]
    fn green_lint_auto_fixes_harmless_whitespace() {
        let fixed = lint_or_fix_bash("echo {c} > {p}", "  echo hi > a.txt  ").unwrap();
        assert_eq!(fixed, "echo hi > a.txt");
        // 引号内双空格是内容，不能压。
        let kept = lint_or_fix_bash("echo {c}", "echo \"a  b\"").unwrap();
        assert_eq!(kept, "echo \"a  b\"");
    }

    #[test]
    fn red_lint_still_refuses_injection_after_fix() {
        for (template, bash) in [
            ("echo {c} > {p}", "echo hi > a.txt; rm -rf ."),
            ("echo {c} > {p}", "echo $(whoami) > a.txt"),
            ("echo {c} > {p}", "echo `id` > a.txt"),
            ("echo {c} > {p}", "echo hi > ../escape.txt"),
            ("echo {c} > {p}", "echo hi > a.txt | tee b.txt"),
        ] {
            let err = lint_or_fix_bash(template, bash).unwrap_err();
            assert_eq!(err.kind(), io::ErrorKind::InvalidData, "bash={bash}");
        }
    }

    #[test]
    fn green_lint_keeps_template_declared_structure() {
        for (template, bash) in [
            ("cat {p} | head -1", "cat a.txt | head -1"),
            ("echo {c} >> {p}", "echo hi >> a.txt"),
        ] {
            assert!(lint_or_fix_bash(template, bash).is_ok(), "bash={bash}");
        }
    }
}
