use reassay_path::RelPath;
use serde_json::{Map, Value};

use crate::state::RpcError;

pub(crate) fn param_str(params: &Map<String, Value>, key: &str) -> Result<String, RpcError> {
    params
        .get(key)
        .and_then(Value::as_str)
        .map(str::to_string)
        .ok_or_else(|| {
            RpcError::new(
                "invalid_instruction",
                format!("The request is missing the parameter \"{key}\". Include it and resend."),
            )
        })
}

pub(crate) fn param_opt_u32(
    params: &Map<String, Value>,
    key: &str,
) -> Result<Option<u32>, RpcError> {
    match params.get(key) {
        None | Some(Value::Null) => Ok(None),
        Some(value) => value
            .as_u64()
            .and_then(|number| u32::try_from(number).ok())
            .map(Some)
            .ok_or_else(|| {
                RpcError::new(
                    "invalid_instruction",
                    format!("The parameter \"{key}\" is not valid. Check its type and value."),
                )
            }),
    }
}

/// A virtual path parameter. The empty string means the workspace root: `RelPath`
/// has no text form for root, so the translation happens here, once, instead of
/// widening the path grammar.
pub(crate) fn param_relpath(params: &Map<String, Value>, key: &str) -> Result<RelPath, RpcError> {
    let raw = param_str(params, key)?;
    if raw.is_empty() {
        return Ok(RelPath::root());
    }
    RelPath::parse(&raw).map_err(RpcError::from)
}

pub(crate) fn param_opt_u64(
    params: &Map<String, Value>,
    key: &str,
) -> Result<Option<u64>, RpcError> {
    match params.get(key) {
        None | Some(Value::Null) => Ok(None),
        Some(value) => value.as_u64().map(Some).ok_or_else(|| {
            RpcError::new(
                "invalid_instruction",
                format!("The parameter \"{key}\" is not valid. Check its type and value."),
            )
        }),
    }
}

pub(crate) fn param_opt_bool(params: &Map<String, Value>, key: &str) -> Result<bool, RpcError> {
    match params.get(key) {
        None | Some(Value::Null) => Ok(false),
        Some(value) => value.as_bool().ok_or_else(|| {
            RpcError::new(
                "invalid_instruction",
                format!("The parameter \"{key}\" is not valid. Check its type and value."),
            )
        }),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn params(pairs: &[(&str, Value)]) -> Map<String, Value> {
        let mut map = Map::new();
        for (key, value) in pairs {
            map.insert((*key).to_string(), value.clone());
        }
        map
    }

    #[test]
    fn opt_bool_defaults_false_and_reads_real_values() {
        assert!(!param_opt_bool(&params(&[]), "on").unwrap());
        assert!(!param_opt_bool(&params(&[("on", Value::Null)]), "on").unwrap());
        assert!(param_opt_bool(&params(&[("on", Value::Bool(true))]), "on").unwrap());
        assert!(!param_opt_bool(&params(&[("on", Value::Bool(false))]), "on").unwrap());
        let error = param_opt_bool(&params(&[("on", Value::from(1))]), "on").unwrap_err();
        assert_eq!(error.code, "invalid_instruction");
    }
}
