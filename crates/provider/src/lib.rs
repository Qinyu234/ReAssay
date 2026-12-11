//! Model provider adapter.
//!
//! The MVP talks to a local Ollama runtime serving `qwen3.5:4b`. The adapter is
//! the only place that knows about provider wire formats; the core speaks
//! `ChatRequest` and `ChatReply` only.

mod endpoint;
mod ollama;

pub use endpoint::Endpoint;
pub use ollama::OllamaClient;

#[cfg(test)]
pub(crate) use ollama::{build_body, parse_reply};

use serde::{Deserialize, Serialize};
use std::fmt;
use std::time::Duration;

/// Default endpoint of a local Ollama runtime.
pub const DEFAULT_BASE_URL: &str = "http://127.0.0.1:11434";
/// Model this MVP is built against.
pub const DEFAULT_MODEL: &str = "qwen3.5:4b";
/// Budget until the provider returns response headers (first byte).
/// Ollama non-stream replies hold the headers until the whole body is ready,
/// so this stage also covers local CPU generation.
pub const DEFAULT_TTFT: Duration = Duration::from_secs(120);
/// Budget to transfer the whole reply body after headers arrive.
pub const DEFAULT_COMPLETION: Duration = Duration::from_secs(120);
/// Largest accepted provider response body.
pub const MAX_RESPONSE_BYTES: usize = 16 * 1024 * 1024;

/// Conversation role.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "lowercase")]
pub enum Role {
    System,
    User,
    Assistant,
}

impl Role {
    pub fn as_str(self) -> &'static str {
        match self {
            Role::System => "system",
            Role::User => "user",
            Role::Assistant => "assistant",
        }
    }
}

/// One message in a model conversation.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
pub struct Message {
    pub role: Role,
    pub content: String,
}

impl Message {
    pub fn user(content: impl Into<String>) -> Message {
        Message {
            role: Role::User,
            content: content.into(),
        }
    }

    pub fn assistant(content: impl Into<String>) -> Message {
        Message {
            role: Role::Assistant,
            content: content.into(),
        }
    }

    pub fn system(content: impl Into<String>) -> Message {
        Message {
            role: Role::System,
            content: content.into(),
        }
    }
}

/// One model call.
#[derive(Debug, Clone)]
pub struct ChatRequest {
    pub model: String,
    pub messages: Vec<Message>,
    pub temperature: Option<f32>,
}

impl ChatRequest {
    pub fn new(model: impl Into<String>, messages: Vec<Message>) -> ChatRequest {
        ChatRequest {
            model: model.into(),
            messages,
            temperature: None,
        }
    }
}

/// One model reply.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ChatReply {
    pub content: String,
    pub prompt_tokens: u64,
    pub reply_tokens: u64,
    pub done_reason: String,
}

/// Provider failures.
#[derive(Debug)]
pub enum ProviderError {
    Transport(String),
    Status { status: u16, body: String },
    Malformed(String),
    Timeout,
}

impl ProviderError {
    pub fn code(&self) -> &'static str {
        match self {
            ProviderError::Transport(_) => "provider_unreachable",
            ProviderError::Status { .. } => "provider_status",
            ProviderError::Malformed(_) => "provider_malformed",
            ProviderError::Timeout => "provider_timeout",
        }
    }
}

impl fmt::Display for ProviderError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            ProviderError::Transport(_) => write!(
                f,
                "Could not reach the model service. Check that the model runner is running \
and the address and port are open."
            ),
            ProviderError::Status { status, .. } => write!(
                f,
                "The model service replied with status {status}. \
Check the model name and that the service is healthy."
            ),
            ProviderError::Malformed(_) => write!(
                f,
                "The model service returned a reply we could not understand. \
Retry; if it persists, check the service version."
            ),
            ProviderError::Timeout => write!(
                f,
                "The model service took too long to answer. \
Retry, or shorten the request and check service load."
            ),
        }
    }
}

impl std::error::Error for ProviderError {}

/// Provider seam: every model adapter speaks the same core request/reply types.
/// A second wire format implements this trait instead of touching the core.
#[expect(
    async_fn_in_trait,
    reason = "the provider seam is intentionally async and never crosses a public boundary"
)]
pub trait ChatProvider {
    /// Send one non-streaming chat request.
    async fn chat(&self, request: &ChatRequest) -> Result<ChatReply, ProviderError>;
    /// Model used when a session does not name one.
    fn default_model(&self) -> &str;
}

#[cfg(test)]
mod tests {
    use super::*;
    use serde_json::Value;
    use tokio::io::{AsyncReadExt, AsyncWriteExt};
    use tokio::net::TcpListener;

    #[test]
    fn endpoint_parses_host_and_port() {
        let endpoint = Endpoint::parse("http://127.0.0.1:11434").unwrap();
        assert_eq!(endpoint.host, "127.0.0.1");
        assert_eq!(endpoint.port, 11434);
        assert_eq!(endpoint.path_prefix, "");
    }

    #[test]
    fn endpoint_rejects_https_and_garbage() {
        assert!(matches!(
            Endpoint::parse("https://127.0.0.1:11434").unwrap_err(),
            ProviderError::Malformed(_)
        ));
        assert!(matches!(
            Endpoint::parse("127.0.0.1:11434").unwrap_err(),
            ProviderError::Malformed(_)
        ));
        assert!(matches!(
            Endpoint::parse("http://:11434").unwrap_err(),
            ProviderError::Malformed(_)
        ));
        assert!(matches!(
            Endpoint::parse("http://host:notaport").unwrap_err(),
            ProviderError::Malformed(_)
        ));
    }

    #[test]
    fn body_has_model_messages_and_stream_false() {
        let request = ChatRequest::new(
            DEFAULT_MODEL,
            vec![Message::user("hello"), Message::assistant("hi")],
        );
        let body: Value = serde_json::from_str(&build_body(&request)).unwrap();
        assert_eq!(body["model"], DEFAULT_MODEL);
        assert_eq!(body["stream"], false);
        assert_eq!(body["think"], false);
        assert_eq!(body["messages"][0]["role"], "user");
        assert_eq!(body["messages"][1]["role"], "assistant");
        assert!(body.get("options").is_none());
    }

    #[test]
    fn body_carries_temperature_when_set() {
        let mut request = ChatRequest::new(DEFAULT_MODEL, vec![Message::user("x")]);
        request.temperature = Some(0.2);
        let body: Value = serde_json::from_str(&build_body(&request)).unwrap();
        assert!((body["options"]["temperature"].as_f64().unwrap() - 0.2).abs() < 1e-6);
    }

    #[test]
    fn reply_is_parsed_with_token_counts() {
        let reply = parse_reply(
            r#"{"message":{"role":"assistant","content":"pong"},"done":true,
                "done_reason":"stop","prompt_eval_count":11,"eval_count":3}"#,
        )
        .unwrap();
        assert_eq!(reply.content, "pong");
        assert_eq!(reply.prompt_tokens, 11);
        assert_eq!(reply.reply_tokens, 3);
        assert_eq!(reply.done_reason, "stop");
    }

    #[test]
    fn malformed_reply_is_reported() {
        assert_eq!(parse_reply("{}").unwrap_err().code(), "provider_malformed");
        assert_eq!(
            parse_reply("not json").unwrap_err().code(),
            "provider_malformed"
        );
    }

    #[test]
    fn defaults_are_fixed() {
        assert_eq!(MAX_RESPONSE_BYTES, 16 * 1024 * 1024);
        let client = OllamaClient::new(DEFAULT_BASE_URL, DEFAULT_MODEL).unwrap();
        assert_eq!(client.default_model(), DEFAULT_MODEL);
        assert_eq!(client.ttft, DEFAULT_TTFT);
        assert_eq!(client.completion, DEFAULT_COMPLETION);
    }

    async fn stub_server(response: &'static str) -> String {
        let listener = TcpListener::bind("127.0.0.1:0").await.unwrap();
        let addr = listener.local_addr().unwrap();
        tokio::spawn(async move {
            let (mut socket, _) = listener.accept().await.unwrap();
            let mut buffer = vec![0u8; 4096];
            let _ = socket.read(&mut buffer).await;
            socket.write_all(response.as_bytes()).await.unwrap();
            socket.flush().await.unwrap();
        });
        format!("http://{addr}")
    }

    #[tokio::test]
    async fn chat_round_trips_against_a_stub() {
        let base = stub_server(
            "HTTP/1.1 200 OK\r\nContent-Type: application/json\r\n\r\n\
             {\"message\":{\"role\":\"assistant\",\"content\":\"pong\"},\
             \"done_reason\":\"stop\",\"eval_count\":2}",
        )
        .await;
        let client = OllamaClient::new(&base, DEFAULT_MODEL).unwrap();
        let reply = client
            .chat(&ChatRequest::new(
                DEFAULT_MODEL,
                vec![Message::user("ping")],
            ))
            .await
            .unwrap();
        assert_eq!(
            reply,
            ChatReply {
                content: "pong".to_string(),
                prompt_tokens: 0,
                reply_tokens: 2,
                done_reason: "stop".to_string(),
            },
            "the full decoded reply must round-trip"
        );
    }

    #[tokio::test]
    async fn non_200_is_a_status_error() {
        let base = stub_server("HTTP/1.1 404 Not Found\r\n\r\nmodel not found").await;
        let client = OllamaClient::new(&base, DEFAULT_MODEL).unwrap();
        let error = client
            .chat(&ChatRequest::new(DEFAULT_MODEL, vec![Message::user("x")]))
            .await
            .unwrap_err();
        assert_eq!(error.code(), "provider_status");
        assert!(error.to_string().contains("404"));
    }

    #[tokio::test]
    async fn a_silent_provider_times_out_on_ttft() {
        let listener = TcpListener::bind("127.0.0.1:0").await.unwrap();
        let addr = listener.local_addr().unwrap();
        tokio::spawn(async move {
            let (socket, _) = listener.accept().await.unwrap();
            tokio::time::sleep(Duration::from_secs(5)).await;
            drop(socket);
        });
        let client = OllamaClient::new(&format!("http://{addr}"), DEFAULT_MODEL)
            .unwrap()
            .with_ttft(Duration::from_millis(300));
        let error = client
            .chat(&ChatRequest::new(DEFAULT_MODEL, vec![Message::user("x")]))
            .await
            .unwrap_err();
        assert_eq!(error.code(), "provider_timeout");
    }

    #[tokio::test]
    async fn a_stalled_body_times_out_on_completion() {
        let listener = TcpListener::bind("127.0.0.1:0").await.unwrap();
        let addr = listener.local_addr().unwrap();
        tokio::spawn(async move {
            let (mut socket, _) = listener.accept().await.unwrap();
            let mut buffer = [0u8; 4096];
            let _ = socket.read(&mut buffer).await;
            let head = "HTTP/1.1 200 OK\r\nContent-Type: application/json\r\n\r\n";
            let _ = socket.write_all(head.as_bytes()).await;
            tokio::time::sleep(Duration::from_secs(5)).await;
            drop(socket);
        });
        let client = OllamaClient::new(&format!("http://{addr}"), DEFAULT_MODEL)
            .unwrap()
            .with_completion(Duration::from_millis(300));
        let error = client
            .chat(&ChatRequest::new(DEFAULT_MODEL, vec![Message::user("x")]))
            .await
            .unwrap_err();
        assert_eq!(error.code(), "provider_timeout");
    }

    #[tokio::test]
    async fn empty_reply_body_is_malformed() {
        let base = stub_server("HTTP/1.1 200 OK\r\n\r\n{}").await;
        let client = OllamaClient::new(&base, DEFAULT_MODEL).unwrap();
        let error = client
            .chat(&ChatRequest::new(DEFAULT_MODEL, vec![Message::user("x")]))
            .await
            .unwrap_err();
        assert_eq!(error.code(), "provider_malformed");
    }

    #[tokio::test]
    async fn an_oversized_response_is_rejected_as_malformed() {
        let listener = TcpListener::bind("127.0.0.1:0").await.unwrap();
        let addr = listener.local_addr().unwrap();
        tokio::spawn(async move {
            let (mut socket, _) = listener.accept().await.unwrap();
            let mut buffer = [0u8; 4096];
            let _ = socket.read(&mut buffer).await;
            let head = "HTTP/1.1 200 OK\r\nContent-Type: application/json\r\n\r\n";
            let _ = socket.write_all(head.as_bytes()).await;
            let body = vec![b'x'; MAX_RESPONSE_BYTES + 1024];
            let _ = socket.write_all(&body).await;
            let _ = socket.flush().await;
        });
        let client = OllamaClient::new(&format!("http://{addr}"), DEFAULT_MODEL).unwrap();
        let error = client
            .chat(&ChatRequest::new(DEFAULT_MODEL, vec![Message::user("x")]))
            .await
            .unwrap_err();
        assert_eq!(error.code(), "provider_malformed");
    }

    #[tokio::test]
    async fn chat_makes_exactly_one_outbound_connection() {
        use std::sync::atomic::{AtomicUsize, Ordering};
        use std::sync::Arc;

        let listener = TcpListener::bind("127.0.0.1:0").await.unwrap();
        let addr = listener.local_addr().unwrap();
        let calls = Arc::new(AtomicUsize::new(0));
        let calls_clone = calls.clone();
        tokio::spawn(async move {
            let (mut socket, _) = listener.accept().await.unwrap();
            calls_clone.fetch_add(1, Ordering::SeqCst);
            let mut buffer = [0u8; 4096];
            let _ = socket.read(&mut buffer).await;
            let _ = socket
                .write_all(
                    b"HTTP/1.1 200 OK\r\nContent-Type: application/json\r\n\r\n\
                 {\"message\":{\"role\":\"assistant\",\"content\":\"pong\"},\
                 \"done_reason\":\"stop\",\"eval_count\":1}",
                )
                .await;
            let _ = socket.flush().await;
        });

        let client = OllamaClient::new(&format!("http://{addr}"), DEFAULT_MODEL).unwrap();
        let reply = client
            .chat(&ChatRequest::new(DEFAULT_MODEL, vec![Message::user("x")]))
            .await
            .unwrap();
        assert_eq!(reply.content, "pong");
        assert_eq!(calls.load(Ordering::SeqCst), 1, "no silent retry");
    }
}
