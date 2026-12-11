//! Restricted workflow source → immutable graph IR.
//!
//! The Rust core parses a small declarative subset and compiles it to a
//! content-addressed graph. Forbidden dynamic constructs are rejected at
//! registration; the raw source is never executed as arbitrary Python.

use sha2::{Digest, Sha256};
use std::fmt;

/// One IR node.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum NodeKind {
    Step,
    Series,
    Loop,
    Fanout,
}

/// One validated graph node.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Node {
    pub id: String,
    pub kind: NodeKind,
    pub budget: Option<u32>,
}

/// Immutable compiled graph.
#[derive(Debug, Clone, PartialEq, Eq, Default)]
pub struct Ir {
    pub nodes: Vec<Node>,
    pub edges: Vec<(String, String)>,
}

/// Compile failure.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum PyflowError {
    /// Source uses a forbidden dynamic construct.
    Forbidden,
    /// Graph shape is not valid under the allowlist.
    Invalid,
}

impl PyflowError {
    pub fn code(self) -> &'static str {
        match self {
            PyflowError::Forbidden => "invalid_instruction",
            PyflowError::Invalid => "unsupported",
        }
    }
}

impl fmt::Display for PyflowError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            PyflowError::Forbidden => write!(
                f,
                "The workflow source uses a construct that is not allowed. Remove the dynamic call."
            ),
            PyflowError::Invalid => write!(
                f,
                "The workflow graph is incomplete. Check budgets, join modes, and links."
            ),
        }
    }
}

impl std::error::Error for PyflowError {}

const FORBIDDEN: [&str; 12] = [
    "eval",
    "exec",
    "import",
    "subprocess",
    "system",
    "popen",
    "getattr",
    "setattr",
    "globals",
    "locals",
    "__import__",
    "breakpoint",
];

const COMBINATORS: [(&str, NodeKind); 4] = [
    ("step", NodeKind::Step),
    ("series", NodeKind::Series),
    ("loop", NodeKind::Loop),
    ("fanout", NodeKind::Fanout),
];

/// Compile workflow source into a validated graph IR.
pub fn compile(source: &str) -> Result<Ir, PyflowError> {
    let tokens = tokenize(source);
    if tokens
        .iter()
        .any(|token| FORBIDDEN.contains(&token.as_str()))
    {
        return Err(PyflowError::Forbidden);
    }

    let mut nodes: Vec<Node> = Vec::new();
    for token in &tokens {
        let Some((_, kind)) = COMBINATORS.iter().find(|(name, _)| name == token) else {
            continue;
        };
        let budget = match kind {
            NodeKind::Loop => first_number(&tokens),
            _ => None,
        };
        nodes.push(Node {
            id: format!("n{}", nodes.len()),
            kind: *kind,
            budget,
        });
    }

    if nodes.is_empty() {
        return Err(PyflowError::Invalid);
    }
    if nodes
        .iter()
        .any(|node| node.kind == NodeKind::Loop && node.budget.is_none())
    {
        return Err(PyflowError::Invalid);
    }
    if nodes.iter().any(|node| node.kind == NodeKind::Fanout)
        && !tokens.iter().any(|token| token == "all" || token == "race")
    {
        return Err(PyflowError::Invalid);
    }

    let edges = nodes
        .windows(2)
        .map(|pair| (pair[0].id.clone(), pair[1].id.clone()))
        .collect();
    Ok(Ir { nodes, edges })
}

/// Content-addressed hash of the compiled IR.
pub fn hash(ir: &Ir) -> [u8; 32] {
    let mut hasher = Sha256::new();
    for node in &ir.nodes {
        hasher.update(node.id.as_bytes());
        hasher.update([node.kind as u8]);
        match node.budget {
            Some(budget) => hasher.update(budget.to_le_bytes()),
            None => hasher.update([0u8]),
        }
    }
    for (from, to) in &ir.edges {
        hasher.update(from.as_bytes());
        hasher.update(to.as_bytes());
    }
    hasher.finalize().into()
}

fn tokenize(source: &str) -> Vec<String> {
    let mut tokens = Vec::new();
    let mut current = String::new();
    for byte in source.bytes() {
        let is_word = byte.is_ascii_alphanumeric() || byte == b'_' || byte == b'$';
        if is_word {
            current.push(byte as char);
        } else if !current.is_empty() {
            tokens.push(std::mem::take(&mut current));
        }
    }
    if !current.is_empty() {
        tokens.push(current);
    }
    tokens
        .into_iter()
        .map(|token| token.to_lowercase())
        .collect()
}

fn first_number(tokens: &[String]) -> Option<u32> {
    tokens.iter().find_map(|token| token.parse::<u32>().ok())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn same_source_compiles_to_the_same_hash() {
        let source = "series step step loop max_iterations 3 fanout all";
        let first = compile(source).unwrap();
        let first_hash = hash(&first);
        for _ in 0..100 {
            let next = compile(source).unwrap();
            assert_eq!(next, first, "full IR must be identical on every run");
            assert_eq!(
                hash(&next),
                first_hash,
                "hash must be identical on every run"
            );
        }
    }

    #[test]
    fn hash_is_nonzero_and_distinct_per_source() {
        let a = hash(&compile("series step step loop max_iterations 3 fanout all").unwrap());
        let b = hash(&compile("series step step").unwrap());
        assert_ne!(a, [0u8; 32]);
        assert_ne!(a, b);
    }

    #[test]
    fn tokenize_keeps_underscore_and_dollar_words() {
        assert_eq!(tokenize("a_b c$1"), vec!["a_b", "c$1"]);
    }

    #[test]
    fn eval_is_rejected() {
        assert_eq!(compile("step eval(1)").unwrap_err(), PyflowError::Forbidden);
    }

    #[test]
    fn import_is_rejected() {
        assert_eq!(compile("import os").unwrap_err(), PyflowError::Forbidden);
    }

    #[test]
    fn reflection_is_rejected() {
        assert_eq!(
            compile("step getattr(obj, 'x')").unwrap_err(),
            PyflowError::Forbidden
        );
    }

    #[test]
    fn shell_call_is_rejected() {
        assert_eq!(
            compile("step subprocess.run('ls')").unwrap_err(),
            PyflowError::Forbidden
        );
    }

    #[test]
    fn loop_without_budget_is_invalid() {
        assert_eq!(compile("series loop").unwrap_err(), PyflowError::Invalid);
    }

    #[test]
    fn fanout_without_join_mode_is_invalid() {
        assert_eq!(compile("series fanout").unwrap_err(), PyflowError::Invalid);
    }

    #[test]
    fn connected_graph_has_chained_edges() {
        let ir = compile("series step step").unwrap();
        assert_eq!(ir.nodes.len(), 3);
        assert_eq!(ir.edges.len(), 2);
    }

    #[test]
    fn error_codes_and_messages_are_fixed() {
        assert_eq!(PyflowError::Forbidden.code(), "invalid_instruction");
        assert_eq!(PyflowError::Invalid.code(), "unsupported");
        assert!(PyflowError::Forbidden.to_string().contains("not allowed"));
        assert!(PyflowError::Invalid.to_string().contains("incomplete"));
    }
}
