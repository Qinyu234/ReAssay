use crate::ProviderError;

/// A host and port parsed from a base URL.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Endpoint {
    pub host: String,
    pub port: u16,
    pub path_prefix: String,
}

impl Endpoint {
    /// Parse `http://host:port[/prefix]`. HTTPS is rejected, not silently downgraded.
    pub fn parse(base_url: &str) -> Result<Endpoint, ProviderError> {
        let rest = base_url.strip_prefix("http://").ok_or_else(|| {
            ProviderError::Malformed(format!("only http is supported: {base_url}"))
        })?;
        let (authority, prefix) = match rest.split_once('/') {
            Some((authority, tail)) => (authority, format!("/{tail}")),
            None => (rest, String::new()),
        };
        let (host, port) = match authority.rsplit_once(':') {
            Some((host, port)) => (
                host.to_string(),
                port.parse::<u16>()
                    .map_err(|_| ProviderError::Malformed(format!("bad port: {port}")))?,
            ),
            None => (authority.to_string(), 80),
        };
        if host.is_empty() {
            return Err(ProviderError::Malformed("empty host".to_string()));
        }
        let path_prefix = prefix.trim_end_matches('/').to_string();
        Ok(Endpoint {
            host,
            port,
            path_prefix,
        })
    }
}
