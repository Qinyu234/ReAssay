use serde_json::{json, Map, Value};
use std::sync::Arc;
use tokio::io::{AsyncReadExt, AsyncWriteExt};
use tokio::net::TcpListener;

use crate::handlers::dispatch;
use crate::state::{AppState, RpcError};

/// Largest accepted request body.
pub const MAX_BODY_BYTES: usize = 4 * 1024 * 1024;

struct Request {
    headers: String,
    body: String,
}

/// Wrap one result or error in a JSON-RPC 2.0 envelope.
pub fn envelope(id: &Value, outcome: Result<Value, RpcError>) -> Value {
    match outcome {
        Ok(result) => successful(id, result),
        Err(error) => failed(id, &error),
    }
}

fn successful(id: &Value, result: Value) -> Value {
    json!({ "jsonrpc": "2.0", "id": id, "result": result })
}

fn failed(id: &Value, error: &RpcError) -> Value {
    let data = json!({ "code": error.code });
    let body = json!({ "code": -32000, "message": error.detail, "data": data });
    json!({ "jsonrpc": "2.0", "id": id, "error": body })
}

fn invalid_json() -> Value {
    let data = json!({ "code": "invalid_instruction" });
    let error = json!({
        "code": -32700,
        "message": "The request is not valid JSON. Check the formatting and resend.",
        "data": data
    });
    json!({ "jsonrpc": "2.0", "id": Value::Null, "error": error })
}

/// Handle one JSON-RPC body.
pub async fn handle_body(state: &AppState, body: &str) -> Value {
    let parsed: Value = match serde_json::from_str(body) {
        Ok(value) => value,
        Err(_) => return invalid_json(),
    };
    let id = parsed.get("id").cloned().unwrap_or(Value::Null);
    let method = match parsed.get("method").and_then(Value::as_str) {
        Some(method) => method.to_string(),
        None => {
            return envelope(
                &id,
                Err(RpcError::new(
                    "invalid_instruction",
                    "The request has no instruction name. Include a \"method\" field.",
                )),
            );
        }
    };
    let params = match parsed.get("params") {
        None | Some(Value::Null) => Map::new(),
        Some(Value::Object(map)) => map.clone(),
        Some(_) => {
            return envelope(
                &id,
                Err(RpcError::new(
                    "invalid_instruction",
                    "The request parameters must be an object. Check the \"params\" field.",
                )),
            );
        }
    };
    envelope(&id, dispatch(state, &method, &params).await)
}

/// Serve until the listener fails.
pub async fn serve(listener: TcpListener, state: Arc<AppState>) -> std::io::Result<()> {
    loop {
        let (socket, _) = listener.accept().await?;
        let state = state.clone();
        tokio::spawn(handle_connection(socket, state));
    }
}

async fn handle_connection(mut socket: tokio::net::TcpStream, state: Arc<AppState>) {
    let Some(request) = read_request(&mut socket).await else {
        return;
    };
    if !origin_allowed(&request.headers) {
        let forbidden = json!({ "error": "forbidden" });
        let _ = respond(&mut socket, 403, &forbidden).await;
        return;
    }
    if !authorised(&request.headers, &state.token) {
        let unauthorised = json!({ "error": "unauthorised" });
        let _ = respond(&mut socket, 401, &unauthorised).await;
        return;
    }
    let reply = handle_body(&state, &request.body).await;
    let _ = respond(&mut socket, 200, &reply).await;
}

async fn reject_oversized(
    socket: &mut tokio::net::TcpStream,
    buffered: &[u8],
    header_end: usize,
    length: usize,
) {
    let body_start = header_end + 4;
    let mut already_read = buffered.len().saturating_sub(body_start);
    let mut chunk = [0u8; 8192];
    while already_read < length {
        let read = socket.read(&mut chunk).await.unwrap_or(0);
        if read == 0 {
            break;
        }
        already_read = already_read.saturating_add(read);
    }
    let _ = respond(socket, 413, &json!({ "error": "too_large" })).await;
}

async fn read_request(socket: &mut tokio::net::TcpStream) -> Option<Request> {
    let mut buffer = Vec::new();
    let mut chunk = [0u8; 8192];
    let mut header_end = None;
    loop {
        let read = socket.read(&mut chunk).await.ok()?;
        if read == 0 {
            return None;
        }
        buffer.extend_from_slice(&chunk[..read]);
        if header_end.is_none() {
            header_end = find_header_end(&buffer);
        }
        if let Some(index) = header_end {
            let headers = String::from_utf8_lossy(&buffer[..index]).to_string();
            let length = content_length(&headers).unwrap_or(0);
            if length > MAX_BODY_BYTES {
                Box::pin(reject_oversized(socket, &buffer, index, length)).await;
                return None;
            }
        } else if buffer.len() > 8192 {
            let _ = respond(socket, 413, &json!({ "error": "too_large" })).await;
            return None;
        }
        if let Some(request) = take_request(&buffer, &mut header_end) {
            return Some(request);
        }
    }
}

fn take_request(buffer: &[u8], header_end: &mut Option<usize>) -> Option<Request> {
    if header_end.is_none() {
        *header_end = find_header_end(buffer);
    }
    let index = (*header_end)?;
    let headers = String::from_utf8_lossy(&buffer[..index]).to_string();
    let length = content_length(&headers).unwrap_or(0);
    let start = index + 4;
    let end = start + length;
    if buffer.len() < end {
        return None;
    }
    Some(Request {
        headers,
        body: String::from_utf8_lossy(&buffer[start..end]).to_string(),
    })
}

async fn respond(
    socket: &mut tokio::net::TcpStream,
    status: u16,
    body: &Value,
) -> std::io::Result<()> {
    let payload = body.to_string();
    let reason = match status {
        200 => "OK",
        400 => "Bad Request",
        401 => "Unauthorized",
        403 => "Forbidden",
        413 => "Payload Too Large",
        _ => "Error",
    };
    let head = format!(
        "HTTP/1.1 {status} {reason}\r\nContent-Type: application/json\r\nContent-Length: {}\r\n\
Access-Control-Allow-Origin: http://localhost\r\n\
Access-Control-Allow-Headers: content-type, x-reassay-token\r\nConnection: close\r\n\r\n",
        payload.len()
    );
    socket.write_all(head.as_bytes()).await?;
    socket.write_all(payload.as_bytes()).await?;
    socket.flush().await
}

fn find_header_end(buffer: &[u8]) -> Option<usize> {
    buffer.windows(4).position(|window| window == b"\r\n\r\n")
}

fn content_length(headers: &str) -> Option<usize> {
    for line in headers.lines() {
        if let Some((name, value)) = line.split_once(':') {
            if name.trim().eq_ignore_ascii_case("content-length") {
                return value.trim().parse().ok();
            }
        }
    }
    None
}

fn authorised(headers: &str, token: &str) -> bool {
    for line in headers.lines() {
        if let Some((name, value)) = line.split_once(':') {
            if name.trim().eq_ignore_ascii_case("x-reassay-token") {
                return constant_time_eq(value.trim().as_bytes(), token.as_bytes());
            }
        }
    }
    false
}

fn header_value<'a>(headers: &'a str, name: &str) -> Option<&'a str> {
    headers.lines().find_map(|line| {
        let (key, value) = line.split_once(':')?;
        if key.trim().eq_ignore_ascii_case(name) {
            Some(value.trim())
        } else {
            None
        }
    })
}

fn origin_allowed(headers: &str) -> bool {
    let Some(host) = header_value(headers, "host") else {
        return false;
    };
    if !host_allowed(host) {
        return false;
    }
    match header_value(headers, "origin") {
        None => true,
        Some(origin) => origin_is_loopback(origin),
    }
}

fn host_allowed(host: &str) -> bool {
    let without_port = match host.rsplit_once(':') {
        Some((name, port)) if port.chars().all(|ch| ch.is_ascii_digit()) => name,
        _ => host,
    };
    matches!(without_port, "localhost" | "127.0.0.1" | "[::1]" | "::1")
}

fn origin_is_loopback(origin: &str) -> bool {
    let Some((scheme, rest)) = origin.split_once("://") else {
        return false;
    };
    if scheme != "http" && scheme != "https" {
        return false;
    }
    host_allowed(rest)
}

fn constant_time_eq(left: &[u8], right: &[u8]) -> bool {
    if left.len() != right.len() {
        return false;
    }
    let mut diff = 0u8;
    for (a, b) in left.iter().zip(right.iter()) {
        diff |= a ^ b;
    }
    diff == 0
}

#[cfg(test)]
mod tests {
    use super::*;
    use reassay_store::Store;

    async fn call_over_socket(
        address: std::net::SocketAddr,
        token: Option<&str>,
        body: &str,
        split: bool,
    ) -> String {
        let mut socket = tokio::net::TcpStream::connect(address).await.unwrap();
        let head = match token {
            Some(token) => format!(
                "POST / HTTP/1.1\r\nHost: localhost\r\nContent-Type: application/json\r\n\
X-Reassay-Token: {token}\r\nContent-Length: {}\r\n\r\n",
                body.len()
            ),
            None => format!(
                "POST / HTTP/1.1\r\nHost: localhost\r\nContent-Type: application/json\r\n\
Content-Length: {}\r\n\r\n",
                body.len()
            ),
        };
        if split {
            let _ = socket.write_all(head.as_bytes()).await;
            let _ = socket.flush().await;
            let _ = socket.write_all(body.as_bytes()).await;
        } else {
            let _ = socket.write_all(format!("{head}{body}").as_bytes()).await;
        }
        let _ = socket.flush().await;
        let mut reply = Vec::new();
        let _ = socket.read_to_end(&mut reply).await;
        String::from_utf8_lossy(&reply).to_string()
    }

    async fn serve_once() -> (std::net::SocketAddr, Arc<AppState>) {
        let listener = TcpListener::bind("127.0.0.1:0").await.unwrap();
        let address = listener.local_addr().unwrap();
        let state = Arc::new(AppState::new_with_clock(
            Store::open_memory().unwrap(),
            "t0ken".to_string(),
            || 1_000,
        ));
        let served = state.clone();
        tokio::spawn(async move {
            let _ = serve(listener, served).await;
        });
        (address, state)
    }

    #[test]
    fn token_comparison_is_exact() {
        assert!(constant_time_eq(b"abc", b"abc"));
        assert!(!constant_time_eq(b"abc", b"abd"));
        assert!(!constant_time_eq(b"abc", b"ab"));
        let headers = "Host: 127.0.0.1\r\nX-Reassay-Token: abc\r\n";
        assert!(authorised(headers, "abc"));
        assert!(!authorised(headers, "wrong"));
        assert!(!authorised("Host: 127.0.0.1\r\n", "abc"));
    }

    #[test]
    fn host_and_origin_must_be_loopback() {
        let local = "Host: localhost:1234\r\nOrigin: http://localhost:5678\r\n";
        assert!(origin_allowed(local));
        assert!(origin_allowed("Host: 127.0.0.1\r\n"));
        assert!(!origin_allowed("Host: example.com\r\n"));
        assert!(!origin_allowed(
            "Host: localhost\r\nOrigin: https://example.com\r\n"
        ));
        assert!(!origin_allowed("Origin: http://localhost\r\n"));
    }

    #[test]
    fn body_limit_constant_is_fixed() {
        assert_eq!(MAX_BODY_BYTES, 4 * 1024 * 1024);
    }

    #[test]
    fn content_length_is_parsed_case_insensitively() {
        assert_eq!(content_length("Content-Length: 42\r\n"), Some(42));
        assert_eq!(content_length("content-length:  7 \r\n"), Some(7));
        assert_eq!(content_length("Host: x\r\n"), None);
    }

    #[test]
    fn header_end_is_found() {
        assert_eq!(find_header_end(b"a\r\nb\r\n\r\nrest"), Some(4));
        assert_eq!(
            find_header_end(b"GET / HTTP/1.1\r\nHost: x\r\n\r\n{}"),
            Some(23)
        );
        assert_eq!(find_header_end(b"no header end"), None);
    }

    #[test]
    fn a_valid_token_gets_a_result_and_one_trace() {
        let runtime = tokio::runtime::Builder::new_multi_thread()
            .enable_all()
            .build()
            .unwrap();
        runtime.block_on(async {
            let (address, state) = serve_once().await;
            let reply = call_over_socket(
                address,
                Some("t0ken"),
                r#"{"jsonrpc":"2.0","id":7,"method":"workspace.create","params":{"name":"w"}}"#,
                false,
            )
            .await;
            assert!(reply.starts_with("HTTP/1.1 200 OK"), "{reply}");
            assert!(reply.contains("\"id\":7"), "{reply}");
            assert!(reply.contains("\"workspace\":\"w\""), "{reply}");
            assert!(reply.contains("Content-Length:"), "{reply}");
            assert_eq!(state.store.lock().unwrap().count_traces().unwrap(), 1);
        });
    }

    #[test]
    fn a_body_split_across_writes_is_still_one_request() {
        let runtime = tokio::runtime::Builder::new_multi_thread()
            .enable_all()
            .build()
            .unwrap();
        runtime.block_on(async {
            let (address, state) = serve_once().await;
            let reply = call_over_socket(
                address,
                Some("t0ken"),
                r#"{"jsonrpc":"2.0","id":1,"method":"workspace.create","params":{"name":"split"}}"#,
                true,
            )
            .await;
            assert!(reply.starts_with("HTTP/1.1 200 OK"), "{reply}");
            assert!(reply.contains("\"workspace\":\"split\""), "{reply}");
            assert_eq!(state.store.lock().unwrap().count_traces().unwrap(), 1);
        });
    }

    #[test]
    fn an_unauthenticated_request_is_401_and_leaves_no_trace() {
        let runtime = tokio::runtime::Builder::new_multi_thread()
            .enable_all()
            .build()
            .unwrap();
        runtime.block_on(async {
            let (address, state) = serve_once().await;
            let reply = call_over_socket(
                address,
                None,
                r#"{"jsonrpc":"2.0","id":1,"method":"workspace.create","params":{"name":"w"}}"#,
                false,
            )
            .await;
            assert!(reply.starts_with("HTTP/1.1 401 Unauthorized"), "{reply}");
            assert!(reply.contains("unauthorised"), "{reply}");
            assert_eq!(
                state.store.lock().unwrap().count_traces().unwrap(),
                0,
                "rejected credentials must not masquerade as an instruction"
            );

            let wrong = call_over_socket(
                address,
                Some("t0kEn"),
                r#"{"jsonrpc":"2.0","id":1,"method":"workspace.create","params":{"name":"w"}}"#,
                false,
            )
            .await;
            assert!(wrong.starts_with("HTTP/1.1 401 Unauthorized"), "{wrong}");
        });
    }

    #[test]
    fn an_oversized_request_is_refused() {
        let runtime = tokio::runtime::Builder::new_multi_thread()
            .enable_all()
            .build()
            .unwrap();
        runtime.block_on(async {
            let (address, state) = serve_once().await;
            let filler = "x".repeat(MAX_BODY_BYTES + 64 * 1024);
            let reply = call_over_socket(address, Some("t0ken"), &filler, false).await;
            assert!(reply.starts_with("HTTP/1.1 413"), "{reply}");
            assert!(reply.contains("Payload Too Large"), "{reply}");
            assert_eq!(state.store.lock().unwrap().count_traces().unwrap(), 0);
        });
    }
}
