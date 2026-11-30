//! ReAssay Rust zero-dependency `std`-only shim (local Windows & Linux).

use std::env;
use std::fmt;
use std::io::{BufRead, BufReader, Write};
use std::net::TcpStream;
use std::sync::atomic::{AtomicU64, Ordering};

static NEXT_REQ_ID: AtomicU64 = AtomicU64::new(1);

#[derive(Debug, Clone)]
pub struct ShimError(pub String);

impl fmt::Display for ShimError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "{}", self.0)
    }
}

impl std::error::Error for ShimError {}

fn req_env(key: &str) -> Result<String, ShimError> {
    env::var(key)
        .map(|v| v.trim().to_string())
        .ok()
        .filter(|v| !v.is_empty())
        .ok_or_else(|| ShimError(format!("Missing required environment variable: {key}")))
}

fn json_escape(s: &str) -> String {
    let mut out = String::with_capacity(s.len() + 2);
    out.push('"');
    for ch in s.chars() {
        match ch {
            '"' => out.push_str("\\\""),
            '\\' => out.push_str("\\\\"),
            '\n' => out.push_str("\\n"),
            '\r' => out.push_str("\\r"),
            '\t' => out.push_str("\\t"),
            c if (c as u32) < 0x20 => out.push_str(&format!("\\u{:04x}", c as u32)),
            c => out.push(c),
        }
    }
    out.push('"');
    out
}

fn extract_json_string_after(haystack: &str, marker: &str) -> Option<String> {
    let idx = haystack.find(marker)?;
    let rest = haystack[idx + marker.len()..].trim_start();
    if !rest.starts_with('"') {
        return None;
    }
    let mut out = String::new();
    let mut chars = rest[1..].chars();
    while let Some(c) = chars.next() {
        match c {
            '"' => return Some(out),
            '\\' => match chars.next()? {
                '"' => out.push('"'),
                '\\' => out.push('\\'),
                '/' => out.push('/'),
                'n' => out.push('\n'),
                'r' => out.push('\r'),
                't' => out.push('\t'),
                'u' => {
                    let hex: String = chars.by_ref().take(4).collect();
                    if let Ok(code) = u32::from_str_radix(&hex, 16) {
                        if let Some(ch) = char::from_u32(code) {
                            out.push(ch);
                        }
                    }
                }
                other => out.push(other),
            },
            other => out.push(other),
        }
    }
    None
}

fn call_tool(name: &str, args_json_obj: &str) -> Result<String, ShimError> {
    let addr = req_env("REASSAY_BRIDGE_ADDR")?;
    let token = req_env("REASSAY_BRIDGE_TOKEN")?;
    let id = NEXT_REQ_ID.fetch_add(1, Ordering::Relaxed);
    let payload = format!(
        "{{\"jsonrpc\":\"2.0\",\"id\":{id},\"method\":\"tools/call\",\"params\":{{\"name\":{},\"token\":{},\"arguments\":{args_json_obj}}}}}\n",
        json_escape(name),
        json_escape(&token)
    );

    let mut stream = TcpStream::connect(&addr).map_err(|e| ShimError(e.to_string()))?;
    stream
        .write_all(payload.as_bytes())
        .map_err(|e| ShimError(e.to_string()))?;

    let mut line = String::new();
    let mut reader = BufReader::new(stream);
    reader
        .read_line(&mut line)
        .map_err(|e| ShimError(e.to_string()))?;
    if line.trim().is_empty() {
        return Err(ShimError(format!("Empty bridge response for '{name}'")));
    }
    if line.contains("\"error\":{") {
        let msg = extract_json_string_after(&line, "\"message\":")
            .unwrap_or_else(|| "Bridge RPC error".to_string());
        return Err(ShimError(msg));
    }
    let text = extract_json_string_after(&line, "\"text\":").unwrap_or_default();
    if line.contains("\"isError\":true") || line.contains("\"isError\": true") {
        return Err(ShimError(if text.is_empty() {
            format!("Execution failed in '{name}'")
        } else {
            text
        }));
    }
    Ok(text)
}

fn base_snap() -> Result<String, ShimError> {
    req_env("REASSAY_BASE_SNAP_ID")
}

pub fn cat(path: &str, range: Option<(usize, usize)>) -> Result<String, ShimError> {
    let snap = base_snap()?;
    let args = match range {
        Some((s, e)) => format!(
            "{{\"path\":{},\"start_line\":{s},\"end_line\":{e},\"base_snap_id\":{}}}",
            json_escape(path),
            json_escape(&snap)
        ),
        None => format!(
            "{{\"path\":{},\"base_snap_id\":{}}}",
            json_escape(path),
            json_escape(&snap)
        ),
    };
    call_tool("cat", &args)
}

pub fn ls(dir_path: &str) -> Result<String, ShimError> {
    let snap = base_snap()?;
    call_tool(
        "ls",
        &format!(
            "{{\"dir_path\":{},\"base_snap_id\":{}}}",
            json_escape(dir_path),
            json_escape(&snap)
        ),
    )
}

pub fn grep(dir_path: &str, pattern: &str, limit: usize) -> Result<String, ShimError> {
    let snap = base_snap()?;
    call_tool(
        "grep",
        &format!(
            "{{\"dir_path\":{},\"pattern\":{},\"limit\":{limit},\"base_snap_id\":{}}}",
            json_escape(dir_path),
            json_escape(pattern),
            json_escape(&snap)
        ),
    )
}

pub fn diff(snap_a: &str, snap_b: &str, path: Option<&str>) -> Result<String, ShimError> {
    let args = match path {
        Some(p) => format!(
            "{{\"snap_a\":{},\"snap_b\":{},\"path\":{}}}",
            json_escape(snap_a),
            json_escape(snap_b),
            json_escape(p)
        ),
        None => format!(
            "{{\"snap_a\":{},\"snap_b\":{}}}",
            json_escape(snap_a),
            json_escape(snap_b)
        ),
    };
    call_tool("diff", &args)
}

pub fn sed(path: &str, start_line: usize, end_line: usize, new_text: &str) -> Result<String, ShimError> {
    let snap = base_snap()?;
    call_tool(
        "sed",
        &format!(
            "{{\"path\":{},\"start_line\":{start_line},\"end_line\":{end_line},\"new_text\":{},\"base_snap_id\":{}}}",
            json_escape(path),
            json_escape(new_text),
            json_escape(&snap)
        ),
    )
}

pub fn rm(path: &str) -> Result<String, ShimError> {
    let snap = base_snap()?;
    call_tool(
        "rm",
        &format!("{{\"path\":{},\"base_snap_id\":{}}}", json_escape(path), json_escape(&snap)),
    )
}

pub fn rm_restore(path: &str, pre_sha256: &str) -> Result<String, ShimError> {
    let snap = base_snap()?;
    call_tool(
        "rm_restore",
        &format!(
            "{{\"path\":{},\"pre_sha256\":{},\"base_snap_id\":{}}}",
            json_escape(path),
            json_escape(pre_sha256),
            json_escape(&snap)
        ),
    )
}

pub fn mv(src: &str, dst: &str) -> Result<String, ShimError> {
    let snap = base_snap()?;
    call_tool(
        "mv",
        &format!(
            "{{\"src\":{},\"dst\":{},\"base_snap_id\":{}}}",
            json_escape(src),
            json_escape(dst),
            json_escape(&snap)
        ),
    )
}

pub fn mkdir(dir_path: &str) -> Result<String, ShimError> {
    let snap = base_snap()?;
    call_tool(
        "mkdir",
        &format!("{{\"dir_path\":{},\"base_snap_id\":{}}}", json_escape(dir_path), json_escape(&snap)),
    )
}

pub fn rmdir(dir_path: &str) -> Result<String, ShimError> {
    let snap = base_snap()?;
    call_tool(
        "rmdir",
        &format!("{{\"dir_path\":{},\"base_snap_id\":{}}}", json_escape(dir_path), json_escape(&snap)),
    )
}

pub fn curl(url: &str, head_only: bool) -> Result<String, ShimError> {
    let method = if head_only { "HEAD" } else { "GET" };
    call_tool(
        "curl",
        &format!("{{\"url\":{},\"method\":\"{method}\"}}", json_escape(url)),
    )
}

pub fn bash(script: &str) -> Result<String, ShimError> {
    let snap = base_snap()?;
    call_tool(
        "bash",
        &format!("{{\"script\":{},\"base_snap_id\":{}}}", json_escape(script), json_escape(&snap)),
    )
}

pub fn exec_blocked<T>() -> Result<T, ShimError> {
    Err(ShimError(
        "Raw OS process spawn is forbidden in Run Plane. Rewrite using reassay_shim::{bash, cat, ls, grep, sed, mv, rm, mkdir, rmdir, curl}.".to_string(),
    ))
}
