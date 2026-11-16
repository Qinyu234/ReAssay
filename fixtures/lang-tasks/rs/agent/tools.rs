//! Agent 构建：read / grep / glob / write + 密文拒绝。
use std::env;
use std::fs;
use std::io::{self, Write};
use std::path::{Path, PathBuf};
use std::process;

fn is_secret(path: &str) -> bool {
    let name = Path::new(path)
        .file_name()
        .and_then(|s| s.to_str())
        .unwrap_or(path)
        .to_ascii_lowercase();
    if name == ".env" || name.starts_with(".env.") || name == ".envrc" {
        return true;
    }
    matches!(
        name.as_str(),
        "credentials.json"
            | "secrets.json"
            | ".secrets"
            | "id_rsa"
            | "id_ed25519"
            | "id_ecdsa"
            | ".netrc"
            | ".npmrc"
    ) || name.ends_with(".pem")
        || name.ends_with(".p12")
        || name.ends_with(".pfx")
        || name.ends_with(".key")
}

fn die_secret(path: &str) -> ! {
    eprintln!("refuse secret path {path}");
    process::exit(2);
}

fn walk_files() -> Vec<String> {
    let mut out = Vec::new();
    let mut stack = vec![PathBuf::from(".")];
    while let Some(dir) = stack.pop() {
        let Ok(rd) = fs::read_dir(&dir) else { continue };
        for ent in rd.flatten() {
            let p = ent.path();
            if p.is_dir() {
                stack.push(p);
            } else {
                let rel = p.strip_prefix(".").unwrap_or(&p);
                let s = rel.to_string_lossy().replace('\\', "/");
                let s = s.trim_start_matches("./").to_string();
                if !is_secret(&s) {
                    out.push(s);
                }
            }
        }
    }
    out
}

fn glob_ok(pattern: &str, path: &str) -> bool {
    let name = Path::new(path).file_name().and_then(|s| s.to_str()).unwrap_or(path);
    simple_match(pattern, path) || simple_match(pattern, name)
}

fn simple_match(pattern: &str, text: &str) -> bool {
    // 极简：* = 非／段内任意；无 **。
    let parts: Vec<&str> = pattern.split('*').collect();
    if parts.len() == 1 {
        return pattern == text;
    }
    if !text.starts_with(parts[0]) {
        return false;
    }
    let mut rest = &text[parts[0].len()..];
    for (i, part) in parts.iter().enumerate().skip(1) {
        if part.is_empty() {
            if i == parts.len() - 1 {
                return true;
            }
            continue;
        }
        if let Some(at) = rest.find(part) {
            rest = &rest[at + part.len()..];
        } else {
            return false;
        }
    }
    rest.is_empty() || pattern.ends_with('*')
}

fn main() {
    let mut args = env::args().skip(1);
    let Some(op) = args.next() else {
        process::exit(1);
    };
    match op.as_str() {
        "read" => {
            let path = args.next().unwrap_or_default();
            if path.is_empty() {
                process::exit(1);
            }
            if is_secret(&path) {
                die_secret(&path);
            }
            let p = Path::new(&path);
            if p.is_file() {
                let body = fs::read_to_string(p).unwrap_or_default();
                print!("{body}");
            } else {
                let prefix = if path == "." || path.is_empty() {
                    String::new()
                } else {
                    format!("{}/", path.trim_end_matches('/'))
                };
                for rel in walk_files() {
                    if prefix.is_empty() || rel.starts_with(&prefix) {
                        println!("{rel}");
                    }
                }
            }
        }
        "grep" => {
            let pat = args.next().unwrap_or_default();
            let glob = args.next();
            if pat.is_empty() {
                process::exit(1);
            }
            if let Some(ref g) = glob {
                if is_secret(g) {
                    die_secret(g);
                }
            }
            for rel in walk_files() {
                if let Some(ref g) = glob {
                    if !glob_ok(g, &rel) {
                        continue;
                    }
                }
                if let Ok(body) = fs::read_to_string(&rel) {
                    for (i, line) in body.lines().enumerate() {
                        if line.contains(&pat) {
                            println!("{}:{}:{}", rel, i + 1, line);
                        }
                    }
                }
            }
        }
        "glob" => {
            let pattern = args.next().unwrap_or_default();
            if pattern.is_empty() {
                process::exit(1);
            }
            for rel in walk_files() {
                if glob_ok(&pattern, &rel) {
                    println!("{rel}");
                }
            }
        }
        "write" => {
            let path = args.next().unwrap_or_default();
            let body = args.next().unwrap_or_default();
            if path.is_empty() {
                process::exit(1);
            }
            if is_secret(&path) {
                die_secret(&path);
            }
            if let Some(parent) = Path::new(&path).parent() {
                let _ = fs::create_dir_all(parent);
            }
            fs::write(&path, body.as_bytes()).ok();
        }
        _ => process::exit(1),
    }
    let _ = io::stdout().flush();
}
