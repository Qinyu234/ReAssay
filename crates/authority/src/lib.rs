//! Read registration, write claims, and takeover.
//!
//! Reads do not contend. Writes hold one exclusive claim per scope; a stale
//! expected-state fails closed, and takeover revokes the prior holder.

use reassay_path::RelPath;
use std::collections::HashMap;
use std::fmt;

/// Authority failure.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum AuthorityError {
    /// No grant for the scope, or the claim is held by another principal.
    Denied,
    /// Claimed expected snapshot does not match the current state.
    Stale,
}

impl AuthorityError {
    pub fn code(self) -> &'static str {
        match self {
            AuthorityError::Denied => "denied",
            AuthorityError::Stale => "stale",
        }
    }
}

impl fmt::Display for AuthorityError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            AuthorityError::Denied => write!(
                f,
                "You do not have permission for this scope. Ask for the needed access."
            ),
            AuthorityError::Stale => write!(
                f,
                "The scope changed since you last read it. Re-read and retry on purpose."
            ),
        }
    }
}

impl std::error::Error for AuthorityError {}

/// One active or revoked write claim.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Claim {
    pub principal: String,
    pub scope: RelPath,
    pub expected: Option<[u8; 32]>,
    pub revoked: bool,
}

#[derive(Debug, Clone, PartialEq, Eq)]
struct Grant {
    principal: String,
    scope: RelPath,
}

/// Grant and claim registry. In-memory; durability is owned by the store.
#[derive(Debug, Default)]
pub struct Authority {
    grants: Vec<Grant>,
    claims: HashMap<String, Claim>,
}

impl Authority {
    pub fn new() -> Self {
        Self::default()
    }

    /// Register a read grant. A child scope must sit inside an existing parent grant.
    pub fn grant(
        &mut self,
        principal: &str,
        scope: &RelPath,
        parent: Option<&RelPath>,
    ) -> Result<(), AuthorityError> {
        if let Some(parent) = parent {
            let has_parent = self
                .grants
                .iter()
                .any(|grant| grant.principal == principal && parent.is_within(&grant.scope));
            if !has_parent || !scope.is_within(parent) {
                return Err(AuthorityError::Denied);
            }
        }
        self.grants.push(Grant {
            principal: principal.to_string(),
            scope: scope.clone(),
        });
        Ok(())
    }

    /// True when a registered grant covers the scope for this principal.
    pub fn check_read(&self, principal: &str, scope: &RelPath) -> bool {
        self.grants
            .iter()
            .any(|grant| grant.principal == principal && scope.is_within(&grant.scope))
    }

    /// Claim exclusive write on a scope against an expected snapshot hash.
    pub fn claim_write(
        &mut self,
        principal: &str,
        scope: &RelPath,
        expected: Option<[u8; 32]>,
    ) -> Result<(), AuthorityError> {
        let key = scope.as_str().to_string();
        if let Some(existing) = self.claims.get(&key) {
            if !existing.revoked && existing.principal != principal {
                return Err(AuthorityError::Denied);
            }
            if !existing.revoked && existing.expected != expected {
                return Err(AuthorityError::Stale);
            }
        }
        self.claims.insert(
            key,
            Claim {
                principal: principal.to_string(),
                scope: scope.clone(),
                expected,
                revoked: false,
            },
        );
        Ok(())
    }

    /// Take over a scope: revoke the prior claim and record the new holder.
    pub fn takeover(&mut self, principal: &str, scope: &RelPath) {
        let key = scope.as_str().to_string();
        self.claims.insert(
            key,
            Claim {
                principal: principal.to_string(),
                scope: scope.clone(),
                expected: None,
                revoked: false,
            },
        );
    }

    /// Check the active write claim holder matches the principal and scope.
    pub fn check_write(&self, principal: &str, scope: &RelPath) -> Result<(), AuthorityError> {
        let holder = self.claims.values().find(|claim| {
            !claim.revoked && claim.principal == principal && scope.is_within(&claim.scope)
        });
        match holder {
            Some(_) => Ok(()),
            None => Err(AuthorityError::Denied),
        }
    }

    /// Release the caller's own claim; another holder cannot release it.
    pub fn release(&mut self, principal: &str, scope: &RelPath) -> Result<(), AuthorityError> {
        let key = scope.as_str().to_string();
        let holder = self.claims.get(&key).map(|claim| claim.principal.as_str());
        match holder {
            Some(holder) if holder == principal => {
                self.claims.remove(&key);
                Ok(())
            }
            _ => Err(AuthorityError::Denied),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn rel(raw: &str) -> RelPath {
        RelPath::parse(raw).unwrap()
    }

    #[test]
    fn write_is_denied_without_a_claim() {
        let authority = Authority::new();
        assert_eq!(
            authority.check_write("model", &rel("a/x")).unwrap_err(),
            AuthorityError::Denied
        );
    }

    #[test]
    fn claim_is_exclusive_to_one_holder() {
        let mut authority = Authority::new();
        authority.claim_write("alice", &rel("a"), None).unwrap();
        let second = authority.claim_write("bob", &rel("a"), None);
        assert_eq!(second.unwrap_err(), AuthorityError::Denied);
    }

    #[test]
    fn takeover_revokes_the_prior_holder() {
        let mut authority = Authority::new();
        authority.claim_write("alice", &rel("a"), None).unwrap();
        authority.takeover("bob", &rel("a"));
        assert_eq!(
            authority.check_write("alice", &rel("a")).unwrap_err(),
            AuthorityError::Denied
        );
        assert!(authority.check_write("bob", &rel("a")).is_ok());
    }

    #[test]
    fn stale_expected_fails_closed() {
        let mut authority = Authority::new();
        authority
            .claim_write("alice", &rel("a"), Some([1u8; 32]))
            .unwrap();
        let retry = authority.claim_write("alice", &rel("a"), Some([2u8; 32]));
        assert_eq!(retry.unwrap_err(), AuthorityError::Stale);
    }

    #[test]
    fn child_grant_must_fit_the_parent() {
        let mut authority = Authority::new();
        authority.grant("alice", &rel("a"), None).unwrap();
        assert!(authority
            .grant("alice", &rel("a/b"), Some(&rel("a")))
            .is_ok());
        assert_eq!(
            authority
                .grant("alice", &rel("b"), Some(&rel("a")))
                .unwrap_err(),
            AuthorityError::Denied
        );
    }

    #[test]
    fn cross_principal_parent_grant_is_denied() {
        let mut authority = Authority::new();
        authority.grant("alice", &rel("a"), None).unwrap();
        let other = authority.grant("bob", &rel("a/b"), Some(&rel("a")));
        assert_eq!(other.unwrap_err(), AuthorityError::Denied);
    }

    #[test]
    fn same_expected_reclaim_is_allowed() {
        let mut authority = Authority::new();
        let expected = Some([1u8; 32]);
        authority.claim_write("alice", &rel("a"), expected).unwrap();
        assert!(authority.claim_write("alice", &rel("a"), expected).is_ok());
    }

    #[test]
    fn read_grant_covers_descendants() {
        let mut authority = Authority::new();
        authority.grant("alice", &rel("a"), None).unwrap();
        assert!(authority.check_read("alice", &rel("a/b/c")));
        assert!(!authority.check_read("bob", &rel("a/b")));
    }

    #[test]
    fn release_only_the_holder_can_release() {
        let mut authority = Authority::new();
        authority.claim_write("alice", &rel("a"), None).unwrap();
        assert_eq!(
            authority.release("bob", &rel("a")).unwrap_err(),
            AuthorityError::Denied
        );
        assert!(authority.release("alice", &rel("a")).is_ok());
        assert_eq!(
            authority.check_write("alice", &rel("a")).unwrap_err(),
            AuthorityError::Denied
        );
    }

    #[test]
    fn error_codes_and_messages_are_fixed() {
        assert_eq!(AuthorityError::Denied.code(), "denied");
        assert_eq!(AuthorityError::Stale.code(), "stale");
        assert!(AuthorityError::Denied.to_string().contains("permission"));
        assert!(AuthorityError::Stale.to_string().contains("Re-read"));
    }
}
