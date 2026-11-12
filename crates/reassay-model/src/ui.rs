//! Assay / Edit / Brief (+ Session) UI — design from git `d5f4cf9` Go+htmx IA,
//! served statically by reassay-model with thin Kernel/model APIs.

use reassay::account::{EULER6_LIMIT, EULER6_STEP};
use reassay::engine::Engine;
use reassay::instruction::Command;
use reassay::machine;
use reassay::message::{self, Role};
use reassay::monitor::{self, INSTRUCTION};
use reassay::session_ops;
use reassay::user_layout::UserRoot;
use std::fs;
use std::io::{Read, Write};
use std::net::{TcpListener, TcpStream};
use std::path::{Path, PathBuf};
use std::sync::Mutex;
use std::time::Duration;

use crate::greedy::{self, DispatchPreference};
use crate::pricing;
use crate::server;

struct UiState {
    engine: Engine,
    root: PathBuf,
}

static STATE: Mutex<Option<UiState>> = Mutex::new(None);

pub fn web_root() -> PathBuf {
    PathBuf::from(env!("CARGO_MANIFEST_DIR")).join("../../web")
}

fn ensure_state() -> std::io::Result<()> {
    let mut g = STATE.lock().map_err(|_| {
        std::io::Error::new(std::io::ErrorKind::Other, "ui state lock")
    })?;
    if g.is_some() {
        return Ok(());
    }
    let base = std::env::var("REASSAY_UI_ROOT")
        .map(PathBuf::from)
        .unwrap_or_else(|_| {
            std::env::temp_dir().join(format!("reassay-ui-{}", std::process::id()))
        });
    fs::create_dir_all(&base)?;
    let user = UserRoot::open(&base)?;
    let acc = reassay::account::Account::create(&user, "ui")?;
    let ws = acc.ensure_workspace("session")?;
    let mut engine = Engine::open(&ws)?;
    let _ = session_ops::reset(&mut engine, "main")?;
    // Seed a tiny instruction chain so Assay scrub has something to walk.
    let _ = engine.execute(Command::write("demo/hello.txt", b"one\n".to_vec()));
    let _ = engine.execute(Command::write("demo/hello.txt", b"two\n".to_vec()));
    let _ = engine.execute(Command::write("demo/note.txt", b"assay\n".to_vec()));
    *g = Some(UiState {
        engine,
        root: base,
    });
    Ok(())
}

pub fn serve(addr: &str) -> std::io::Result<()> {
    ensure_state()?;
    let root = web_root();
    if !root.join("faces/assay.html").is_file() {
        return Err(std::io::Error::new(
            std::io::ErrorKind::NotFound,
            format!("web faces missing under {}", root.display()),
        ));
    }
    let listener = TcpListener::bind(addr)?;
    eprintln!("reassay-ui http://{addr}  (Assay/Edit/Brief/Session)");
    for stream in listener.incoming() {
        let mut stream = stream?;
        if let Err(e) = handle(&mut stream, &root) {
            let msg = e.to_string();
            let _ = write!(
                stream,
                "HTTP/1.1 500\r\nContent-Length: {}\r\n\r\n{msg}",
                msg.len()
            );
        }
    }
    Ok(())
}

fn handle(stream: &mut TcpStream, root: &Path) -> std::io::Result<()> {
    stream.set_read_timeout(Some(Duration::from_secs(5)))?;
    let raw = read_http_request(stream)?;
    let mut lines = raw.lines();
    let start = lines.next().unwrap_or("");
    let mut parts = start.split_whitespace();
    let method = parts.next().unwrap_or("GET");
    let path = parts.next().unwrap_or("/");
    let body = body_after_headers(&raw);

    if method == "GET" && path.starts_with("/api/") {
        return respond_json(stream, api_get(path)?);
    }
    if method == "POST" && path == "/api/parse" {
        return respond_text_status(stream, 200, &api_parse(body));
    }
    if method == "POST" && path.starts_with("/api/session/") {
        return respond_json(stream, api_session_post(path, body)?);
    }
    if method == "GET" {
        return respond_file(stream, root, route_file(path));
    }
    respond_text_status(stream, 405, "method not allowed")
}

fn route_file(path: &str) -> &str {
    match path {
        "/" | "/assay" => "faces/assay.html",
        "/edit" => "faces/edit.html",
        "/brief" => "faces/brief.html",
        "/session" => "faces/session.html",
        "/design/system-map.html" | "/map" => "design/system-map.html",
        p if p.starts_with("/static/") => &p[1..],
        p if p.starts_with("/design/") => &p[1..],
        _ => "faces/assay.html",
    }
}

fn api_get(path: &str) -> std::io::Result<String> {
    let q = path.split_once('?').map(|(_, q)| q).unwrap_or("");
    let path = path.split('?').next().unwrap_or(path);
    match path {
        "/api/health" => Ok(format!(
            "{{\"ok\":true,\"faces\":[\"assay\",\"edit\",\"brief\",\"session\"],\"ops\":[\"reset\",\"branch\",\"compact\"],\"euler6_step\":{EULER6_STEP},\"euler6_limit\":{EULER6_LIMIT}}}"
        )),
        "/api/euler6" => Ok(format!(
            "{{\"step\":{EULER6_STEP},\"limit\":{EULER6_LIMIT},\"steps\":{},\"bands\":\"step-extend\",\"sieve\":\"dynamic-in-band\"}}",
            EULER6_LIMIT / EULER6_STEP
        )),
        "/api/catalog" => {
            let _ = pricing::reload_catalog();
            let limit: usize = query_str(q, "limit")
                .and_then(|s| s.parse().ok())
                .unwrap_or(12usize);
            let rates = server::list_catalog();
            let mut out = String::from("{\"rates\":[");
            for (i, r) in rates.into_iter().take(limit).enumerate() {
                if i > 0 {
                    out.push(',');
                }
                out.push_str(&format!(
                    "{{\"id\":\"{}\",\"input\":{},\"output\":{}}}",
                    json_escape(&r.id),
                    r.input_cent_per_mtok,
                    r.output_cent_per_mtok
                ));
            }
            out.push_str("]}");
            Ok(out)
        }
        "/api/dispatch" => {
            let pref = match query_str(q, "pref").as_deref() {
                Some("speed") => DispatchPreference::Speed,
                _ => DispatchPreference::Batch,
            };
            let plan = greedy::plan_dispatch(pref, 5000);
            Ok(format!(
                "{{\"preference\":\"{}\",\"mode\":\"{}\",\"wait_ms\":{},\"batch_price_bps\":{}}}",
                match plan.preference {
                    DispatchPreference::Speed => "speed",
                    DispatchPreference::Batch => "batch",
                },
                match plan.mode {
                    greedy::SendMode::Realtime => "realtime",
                    greedy::SendMode::Batch => "batch",
                },
                plan.wait_ms,
                plan.batch_price_bps
            ))
        }
        "/api/session" => {
            let id = query_str(q, "id").unwrap_or_else(|| "main".into());
            session_json(&id)
        }
        "/api/log" => log_json(),
        "/api/world" => {
            let through = query_str(q, "through").and_then(|s| s.parse::<u64>().ok());
            world_json(through)
        }
        _ => Err(std::io::Error::new(
            std::io::ErrorKind::NotFound,
            "unknown api",
        )),
    }
}

fn log_json() -> std::io::Result<String> {
    ensure_state()?;
    let g = STATE.lock().map_err(|_| {
        std::io::Error::new(std::io::ErrorKind::Other, "ui state lock")
    })?;
    let st = g.as_ref().ok_or_else(|| {
        std::io::Error::new(std::io::ErrorKind::NotFound, "ui state missing")
    })?;
    let records = st.engine.records()?;
    let mut out = String::from("{\"records\":[");
    let mut first = true;
    for r in records {
        if !first {
            out.push(',');
        }
        first = false;
        let summary = truncate_summary(&r.payload, 120);
        out.push_str(&format!(
            "{{\"seq\":{},\"kind\":\"{}\",\"instruction\":{},\"summary\":\"{}\"}}",
            r.seq,
            json_escape(&r.kind),
            if r.kind == INSTRUCTION { "true" } else { "false" },
            json_escape(&summary)
        ));
    }
    out.push_str("]}");
    Ok(out)
}

fn world_json(through: Option<u64>) -> std::io::Result<String> {
    ensure_state()?;
    let g = STATE.lock().map_err(|_| {
        std::io::Error::new(std::io::ErrorKind::Other, "ui state lock")
    })?;
    let st = g.as_ref().ok_or_else(|| {
        std::io::Error::new(std::io::ErrorKind::NotFound, "ui state missing")
    })?;
    let mon = monitor::Monitor::open(st.engine.state_dir())?;
    let world = monitor::reconstruct_world_through(&mon, through)?;
    let mut out = format!(
        "{{\"through\":{},\"files\":[",
        through
            .map(|n| n.to_string())
            .unwrap_or_else(|| "null".into())
    );
    for (i, (path, bytes)) in world.iter().enumerate() {
        if i > 0 {
            out.push(',');
        }
        out.push_str(&format!(
            "{{\"path\":\"{}\",\"bytes\":{}}}",
            json_escape(path),
            bytes.len()
        ));
    }
    out.push_str("]}");
    Ok(out)
}

fn truncate_summary(s: &str, max: usize) -> String {
    let flat: String = s.chars().map(|c| if c == '\t' || c == '\n' { ' ' } else { c }).collect();
    if flat.chars().count() <= max {
        flat
    } else {
        flat.chars().take(max).collect::<String>() + "…"
    }
}

fn api_parse(body: &str) -> String {
    match machine::parse(body) {
        Ok(steps) => format!("ok steps={}", steps.len()),
        Err(e) => format!("err {e}"),
    }
}

fn api_session_post(path: &str, body: &str) -> std::io::Result<String> {
    let op = path.trim_start_matches("/api/session/");
    let id = json_field(body, "id").unwrap_or_else(|| "main".into());
    ensure_state()?;
    let mut g = STATE.lock().map_err(|_| {
        std::io::Error::new(std::io::ErrorKind::Other, "ui state lock")
    })?;
    let st = g.as_mut().ok_or_else(|| {
        std::io::Error::new(std::io::ErrorKind::NotFound, "ui state missing")
    })?;
    match op {
        "reset" => {
            let seq = session_ops::reset(&mut st.engine, &id)?;
            Ok(format!("{{\"ok\":true,\"op\":\"reset\",\"id\":\"{}\",\"seq\":{seq}}}", json_escape(&id)))
        }
        "branch" => {
            let to = json_field(body, "to").unwrap_or_else(|| format!("{id}_b"));
            let seq = session_ops::branch(&mut st.engine, &id, &to, 2)?;
            Ok(format!(
                "{{\"ok\":true,\"op\":\"branch\",\"id\":\"{}\",\"from\":\"{}\",\"seq\":{seq}}}",
                json_escape(&to),
                json_escape(&id)
            ))
        }
        "compact" => {
            let keep = json_field(body, "keep")
                .and_then(|s| s.parse().ok())
                .unwrap_or(2usize);
            let seq = session_ops::compact(&mut st.engine, &id, keep)?;
            Ok(format!(
                "{{\"ok\":true,\"op\":\"compact\",\"id\":\"{}\",\"seq\":{seq}}}",
                json_escape(&id)
            ))
        }
        "append" => {
            let role = match json_field(body, "role").as_deref() {
                Some("assistant") => Role::Assistant,
                Some("system") => Role::System,
                _ => Role::User,
            };
            let text = json_field(body, "body").unwrap_or_default();
            let block = message::append_block(&mut st.engine, &id, role, &text)?;
            Ok(format!(
                "{{\"ok\":true,\"op\":\"append\",\"id\":\"{}\",\"seq\":{}}}",
                json_escape(&id),
                block.seq
            ))
        }
        _ => Err(std::io::Error::new(
            std::io::ErrorKind::NotFound,
            "unknown session op",
        )),
    }
}

fn session_json(id: &str) -> std::io::Result<String> {
    ensure_state()?;
    let g = STATE.lock().map_err(|_| {
        std::io::Error::new(std::io::ErrorKind::Other, "ui state lock")
    })?;
    let st = g.as_ref().ok_or_else(|| {
        std::io::Error::new(std::io::ErrorKind::NotFound, "ui state missing")
    })?;
    let blocks = message::list_blocks(&st.engine, id).unwrap_or_default();
    let mut out = format!("{{\"id\":\"{}\",\"root\":\"{}\",\"blocks\":[", json_escape(id), json_escape(&st.root.display().to_string()));
    for (i, b) in blocks.iter().enumerate() {
        if i > 0 {
            out.push(',');
        }
        out.push_str(&format!(
            "{{\"seq\":{},\"role\":\"{}\",\"body\":\"{}\"}}",
            b.seq,
            b.role.as_str(),
            json_escape(&b.body)
        ));
    }
    out.push_str("]}");
    Ok(out)
}

fn respond_json(stream: &mut TcpStream, body: String) -> std::io::Result<()> {
    let head = format!(
        "HTTP/1.1 200 OK\r\nContent-Type: application/json; charset=utf-8\r\nContent-Length: {}\r\nConnection: close\r\n\r\n",
        body.len()
    );
    stream.write_all(head.as_bytes())?;
    stream.write_all(body.as_bytes())?;
    Ok(())
}

fn respond_text_status(stream: &mut TcpStream, code: u16, body: &str) -> std::io::Result<()> {
    let reason = if code == 200 { "OK" } else { "Error" };
    let head = format!(
        "HTTP/1.1 {code} {reason}\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Length: {}\r\nConnection: close\r\n\r\n",
        body.len()
    );
    stream.write_all(head.as_bytes())?;
    stream.write_all(body.as_bytes())?;
    Ok(())
}

fn respond_file(stream: &mut TcpStream, root: &Path, rel: &str) -> std::io::Result<()> {
    let path = root.join(rel);
    if !path.starts_with(root) || !path.is_file() {
        return respond_text_status(stream, 404, "not found");
    }
    let bytes = fs::read(&path)?;
    let ctype = if rel.ends_with(".css") {
        "text/css; charset=utf-8"
    } else if rel.ends_with(".js") {
        "application/javascript; charset=utf-8"
    } else {
        "text/html; charset=utf-8"
    };
    let head = format!(
        "HTTP/1.1 200 OK\r\nContent-Type: {ctype}\r\nContent-Length: {}\r\nConnection: close\r\n\r\n",
        bytes.len()
    );
    stream.write_all(head.as_bytes())?;
    stream.write_all(&bytes)?;
    Ok(())
}

fn read_http_request(stream: &mut TcpStream) -> std::io::Result<String> {
    let mut acc = Vec::with_capacity(4096);
    let mut buf = [0u8; 2048];
    loop {
        let n = stream.read(&mut buf)?;
        if n == 0 {
            break;
        }
        acc.extend_from_slice(&buf[..n]);
        if find_header_end(&acc).is_some() {
            break;
        }
        if acc.len() > 64 * 1024 {
            return Err(std::io::Error::new(
                std::io::ErrorKind::InvalidData,
                "headers too large",
            ));
        }
    }
    let header_end = find_header_end(&acc).unwrap_or(acc.len());
    let headers = String::from_utf8_lossy(&acc[..header_end]);
    let want = content_length(&headers).unwrap_or(0);
    let mut body = acc[header_end..].to_vec();
    while body.len() < want {
        let n = stream.read(&mut buf)?;
        if n == 0 {
            break;
        }
        body.extend_from_slice(&buf[..n]);
    }
    if body.len() > want {
        body.truncate(want);
    }
    let mut out = headers.into_owned();
    if !out.contains("\r\n\r\n") && !out.contains("\n\n") {
        out.push_str("\r\n\r\n");
    }
    out.push_str(&String::from_utf8_lossy(&body));
    Ok(out)
}

fn find_header_end(bytes: &[u8]) -> Option<usize> {
    bytes.windows(4).position(|w| w == b"\r\n\r\n").map(|i| i + 4)
        .or_else(|| bytes.windows(2).position(|w| w == b"\n\n").map(|i| i + 2))
}

fn content_length(headers: &str) -> Option<usize> {
    for line in headers.lines() {
        let lower = line.to_ascii_lowercase();
        if let Some(v) = lower.strip_prefix("content-length:") {
            return v.trim().parse().ok();
        }
    }
    None
}

fn body_after_headers(req: &str) -> &str {
    if let Some(i) = req.find("\r\n\r\n") {
        &req[i + 4..]
    } else if let Some(i) = req.find("\n\n") {
        &req[i + 2..]
    } else {
        ""
    }
}

fn query_str(q: &str, key: &str) -> Option<String> {
    for pair in q.split('&') {
        let mut it = pair.splitn(2, '=');
        if it.next()? == key {
            return Some(it.next().unwrap_or("").to_string());
        }
    }
    None
}

fn json_field(body: &str, key: &str) -> Option<String> {
    // Require `"key":` so short keys like `to` do not false-match.
    let pat = format!("\"{key}\":");
    let i = body.find(&pat)?;
    let rest = &body[i + pat.len()..];
    let rest = rest.trim_start_matches(|c: char| c == ' ' || c == '\t');
    if rest.starts_with('"') {
        let rest = &rest[1..];
        let mut out = String::new();
        let mut chars = rest.chars();
        while let Some(c) = chars.next() {
            if c == '"' {
                break;
            }
            if c == '\\' {
                if let Some(n) = chars.next() {
                    out.push(n);
                }
            } else {
                out.push(c);
            }
        }
        Some(out)
    } else {
        let end = rest.find(|c: char| c == ',' || c == '}').unwrap_or(rest.len());
        Some(rest[..end].trim().to_string())
    }
}

fn json_escape(s: &str) -> String {
    s.replace('\\', "\\\\")
        .replace('"', "\\\"")
        .replace('\n', "\\n")
        .replace('\r', "")
        .replace('\t', "\\t")
}
