use crate::pricing::{ApiKind, Endpoint, ModelRate};
use reassay::message::{Block, Role};
use serde_json::{json, Value};
use std::env;
use std::io;
use std::time::Duration;

pub trait Completer {
    fn complete(&self, rate: &ModelRate, blocks: &[Block], user: &str) -> io::Result<String>;
}

pub struct DryRun;

impl Completer for DryRun {
    fn complete(&self, rate: &ModelRate, _blocks: &[Block], user: &str) -> io::Result<String> {
        Ok(format!(
            "dry-run source={}\tregion={}\tendpoint={}\tmodel={}\n/reassay write dry.txt {}\n",
            rate.source().as_str(),
            rate.region().as_str(),
            rate.endpoint.as_str(),
            rate.id,
            user.replace('\n', " ")
        ))
    }
}

pub struct HttpCompleter {
    pub timeout: Duration,
}

impl Default for HttpCompleter {
    fn default() -> Self {
        Self {
            timeout: Duration::from_secs(60),
        }
    }
}

impl Completer for HttpCompleter {
    fn complete(&self, rate: &ModelRate, blocks: &[Block], user: &str) -> io::Result<String> {
        if rate.endpoint == Endpoint::AzureOpenAi {
            return Err(io::Error::new(
                io::ErrorKind::Unsupported,
                "azure needs AZURE_OPENAI_ENDPOINT deployment URL; use complete-dry or openrouter",
            ));
        }
        let key = env::var(rate.endpoint.api_key_env()).map_err(|_| {
            io::Error::new(
                io::ErrorKind::PermissionDenied,
                format!("missing env {}", rate.endpoint.api_key_env()),
            )
        })?;
        match rate.api {
            ApiKind::ChatCompletions => self.chat_completions(&key, rate, blocks, user),
            ApiKind::AnthropicMessages => self.anthropic(&key, rate, blocks, user),
            ApiKind::GeminiGenerate => self.gemini(&key, rate, blocks, user),
        }
    }
}

impl HttpCompleter {
    fn chat_completions(
        &self,
        key: &str,
        rate: &ModelRate,
        blocks: &[Block],
        user: &str,
    ) -> io::Result<String> {
        let mut messages = Vec::new();
        for block in blocks {
            messages.push(json!({
                "role": openai_role(block.role),
                "content": block.body,
            }));
        }
        messages.push(json!({"role": "user", "content": user}));
        let body = json!({
            "model": rate.api_model,
            "messages": messages,
        });
        let url = format!(
            "{}/chat/completions",
            rate.endpoint.default_base_url().trim_end_matches('/')
        );
        let mut headers = vec![("Authorization", format!("Bearer {key}"))];
        if rate.endpoint == Endpoint::OpenRouter {
            headers.push(("HTTP-Referer", "https://github.com/Qinyu234/ReAssay".into()));
            headers.push(("X-Title", "Reassay".into()));
        }
        let header_refs: Vec<(&str, &str)> = headers
            .iter()
            .map(|(k, v)| (*k, v.as_str()))
            .collect();
        let value = post_json(&url, self.timeout, &header_refs, body)?;
        value
            .pointer("/choices/0/message/content")
            .and_then(Value::as_str)
            .map(str::to_string)
            .ok_or_else(|| io::Error::new(io::ErrorKind::InvalidData, "chat missing content"))
    }

    fn anthropic(
        &self,
        key: &str,
        rate: &ModelRate,
        blocks: &[Block],
        user: &str,
    ) -> io::Result<String> {
        let mut system = String::new();
        let mut messages = Vec::new();
        for block in blocks {
            match block.role {
                Role::System => {
                    if !system.is_empty() {
                        system.push('\n');
                    }
                    system.push_str(&block.body);
                }
                Role::User | Role::Assistant => messages.push(json!({
                    "role": block.role.as_str(),
                    "content": block.body,
                })),
                Role::Tool => messages.push(json!({
                    "role": "user",
                    "content": format!("[tool]\n{}", block.body),
                })),
            }
        }
        messages.push(json!({"role": "user", "content": user}));
        let mut body = json!({
            "model": rate.api_model,
            "max_tokens": 2048,
            "messages": messages,
        });
        if !system.is_empty() {
            body["system"] = json!(system);
        }
        let url = format!(
            "{}/v1/messages",
            rate.endpoint.default_base_url().trim_end_matches('/')
        );
        let value = post_json(
            &url,
            self.timeout,
            &[("x-api-key", key), ("anthropic-version", "2023-06-01")],
            body,
        )?;
        value
            .pointer("/content/0/text")
            .and_then(Value::as_str)
            .map(str::to_string)
            .ok_or_else(|| io::Error::new(io::ErrorKind::InvalidData, "anthropic missing text"))
    }

    fn gemini(
        &self,
        key: &str,
        rate: &ModelRate,
        blocks: &[Block],
        user: &str,
    ) -> io::Result<String> {
        let mut contents = Vec::new();
        for block in blocks {
            let role = match block.role {
                Role::Assistant => "model",
                _ => "user",
            };
            contents.push(json!({
                "role": role,
                "parts": [{"text": block.body}],
            }));
        }
        contents.push(json!({
            "role": "user",
            "parts": [{"text": user}],
        }));
        let body = json!({ "contents": contents });
        let url = format!(
            "{}/models/{}:generateContent?key={}",
            rate.endpoint.default_base_url().trim_end_matches('/'),
            rate.api_model,
            key
        );
        let value = post_json(&url, self.timeout, &[], body)?;
        value
            .pointer("/candidates/0/content/parts/0/text")
            .and_then(Value::as_str)
            .map(str::to_string)
            .ok_or_else(|| io::Error::new(io::ErrorKind::InvalidData, "gemini missing text"))
    }
}

fn openai_role(role: Role) -> &'static str {
    match role {
        Role::User => "user",
        Role::Assistant => "assistant",
        Role::System => "system",
        Role::Tool => "user",
    }
}

fn post_json(
    url: &str,
    timeout: Duration,
    headers: &[(&str, &str)],
    body: Value,
) -> io::Result<Value> {
    let mut req = ureq::post(url)
        .set("content-type", "application/json")
        .timeout(timeout);
    for (name, value) in headers {
        req = req.set(name, value);
    }
    let response = req
        .send_json(body)
        .map_err(|error| io::Error::new(io::ErrorKind::Other, error.to_string()))?;
    response
        .into_json()
        .map_err(|error| io::Error::new(io::ErrorKind::InvalidData, error.to_string()))
}
