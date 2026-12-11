use crate::endpoint::Endpoint;
use crate::{
    ChatProvider, ChatReply, ChatRequest, ProviderError, DEFAULT_COMPLETION, DEFAULT_TTFT,
    MAX_RESPONSE_BYTES,
};
use serde_json::{json, Value};
use std::time::Duration;
use tokio::io::{AsyncReadExt, AsyncWriteExt};
use tokio::net::TcpStream;

/// The Ollama chat adapter.
#[derive(Debug, Clone)]
pub struct OllamaClient {
    endpoint: Endpoint,
    default_model: String,
    pub(crate) ttft: Duration,
    pub(crate) completion: Duration,
}

impl OllamaClient {
    pub fn new(base_url: &str, default_model: &str) -> Result<OllamaClient, ProviderError> {
        Ok(OllamaClient {
            endpoint: Endpoint::parse(base_url)?,
            default_model: default_model.to_string(),
            ttft: DEFAULT_TTFT,
            completion: DEFAULT_COMPLETION,
        })
    }

    /// Set both stage budgets at once (kept for tests and callers that only
    /// express one cap); TTFT and completion can be tuned separately below.
    pub fn with_timeout(mut self, total: Duration) -> OllamaClient {
        self.ttft = total;
        self.completion = total;
        self
    }

    pub fn with_ttft(mut self, ttft: Duration) -> OllamaClient {
        self.ttft = ttft;
        self
    }

    pub fn with_completion(mut self, completion: Duration) -> OllamaClient {
        self.completion = completion;
        self
    }
}

impl ChatProvider for OllamaClient {
    async fn chat(&self, request: &ChatRequest) -> Result<ChatReply, ProviderError> {
        let body = build_body(request);
        let response = self.post("/api/chat", &body).await?;
        parse_reply(&response)
    }

    fn default_model(&self) -> &str {
        &self.default_model
    }
}

pub(crate) fn build_body(request: &ChatRequest) -> String {
    let messages: Vec<Value> = request
        .messages
        .iter()
        .map(|message| json!({ "role": message.role.as_str(), "content": message.content }))
        .collect();
    let mut body = json!({
        "model": request.model,
        "messages": messages,
        "stream": false,
        "think": false,
    });
    if let Some(temperature) = request.temperature {
        body["options"] = json!({ "temperature": temperature });
    }
    body.to_string()
}

impl OllamaClient {
    async fn post(&self, path: &str, body: &str) -> Result<String, ProviderError> {
        let target = format!("{}{}", self.endpoint.path_prefix, path);
        let request = format!(
            "POST {target} HTTP/1.1\r\nHost: {host}:{port}\r\nContent-Type: application/json\r\n\
            Content-Length: {len}\r\nConnection: close\r\n\r\n\
            {body}",
            host = self.endpoint.host,
            port = self.endpoint.port,
            len = body.len(),
        );

        let mut stream =
            TcpStream::connect(format!("{}:{}", self.endpoint.host, self.endpoint.port))
                .await
                .map_err(|error| ProviderError::Transport(error.to_string()))?;
        stream
            .write_all(request.as_bytes())
            .await
            .map_err(|error| ProviderError::Transport(error.to_string()))?;

        let (mut raw, split) = tokio::time::timeout(self.ttft, read_head(&mut stream))
            .await
            .map_err(|_| ProviderError::Timeout)??;

        raw = tokio::time::timeout(self.completion, read_rest(&mut stream, raw))
            .await
            .map_err(|_| ProviderError::Timeout)??;

        let head = String::from_utf8_lossy(&raw[..split]).to_string();
        let status = head
            .lines()
            .next()
            .and_then(|line| line.split_whitespace().nth(1))
            .and_then(|code| code.parse::<u16>().ok())
            .ok_or_else(|| ProviderError::Malformed("bad status line".to_string()))?;
        let text = String::from_utf8_lossy(&raw[split + 4..]).to_string();

        if status != 200 {
            return Err(ProviderError::Status {
                status,
                body: text.chars().take(400).collect(),
            });
        }
        Ok(text)
    }
}

/// Read until the `\r\n\r\n` header terminator. Returns the bytes seen and the
/// header terminator offset.
async fn read_head(stream: &mut TcpStream) -> Result<(Vec<u8>, usize), ProviderError> {
    let mut raw = Vec::new();
    let mut chunk = [0u8; 8192];
    loop {
        let read = stream
            .read(&mut chunk)
            .await
            .map_err(|error| ProviderError::Transport(error.to_string()))?;
        if read == 0 {
            return Err(ProviderError::Malformed("no header terminator".to_string()));
        }
        raw.extend_from_slice(&chunk[..read]);
        if raw.len() > MAX_RESPONSE_BYTES {
            return Err(ProviderError::Malformed("response too large".to_string()));
        }
        if let Some(split) = raw.windows(4).position(|window| window == b"\r\n\r\n") {
            return Ok((raw, split));
        }
    }
}

/// Read until EOF after the header terminator is already present.
async fn read_rest(stream: &mut TcpStream, mut raw: Vec<u8>) -> Result<Vec<u8>, ProviderError> {
    let mut chunk = [0u8; 8192];
    loop {
        let read = stream
            .read(&mut chunk)
            .await
            .map_err(|error| ProviderError::Transport(error.to_string()))?;
        if read == 0 {
            break;
        }
        raw.extend_from_slice(&chunk[..read]);
        if raw.len() > MAX_RESPONSE_BYTES {
            return Err(ProviderError::Malformed("response too large".to_string()));
        }
    }
    Ok(raw)
}

pub(crate) fn parse_reply(body: &str) -> Result<ChatReply, ProviderError> {
    let value: Value = serde_json::from_str(body)
        .map_err(|error| ProviderError::Malformed(format!("json: {error}")))?;
    let content = value
        .get("message")
        .and_then(|message| message.get("content"))
        .and_then(Value::as_str)
        .ok_or_else(|| ProviderError::Malformed("missing message.content".to_string()))?;
    Ok(ChatReply {
        content: content.to_string(),
        prompt_tokens: value
            .get("prompt_eval_count")
            .and_then(Value::as_u64)
            .unwrap_or(0),
        reply_tokens: value.get("eval_count").and_then(Value::as_u64).unwrap_or(0),
        done_reason: value
            .get("done_reason")
            .and_then(Value::as_str)
            .unwrap_or("unknown")
            .to_string(),
    })
}
