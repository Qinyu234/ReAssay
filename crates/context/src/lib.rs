//! Append-only model context.
//!
//! One context owns an ordered event stream bound to one model spec. Events
//! are inserted, never rewritten; a sequence mismatch or an archived context
//! fails closed instead of silently repairing the stream.

use std::fmt;

/// One recorded context event.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Event {
    pub seq: u32,
    pub kind: String,
    pub payload: String,
}

/// Context failure.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum ContextError {
    /// Append rejected because the context is archived.
    Archived,
    /// Expected sequence does not match the next sequence.
    Sequence,
}

impl ContextError {
    pub fn code(self) -> &'static str {
        match self {
            ContextError::Archived => "denied",
            ContextError::Sequence => "invalid_instruction",
        }
    }
}

impl fmt::Display for ContextError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            ContextError::Archived => write!(
                f,
                "This context is archived and cannot take new events. Start a new one."
            ),
            ContextError::Sequence => write!(
                f,
                "The event sequence does not match. Re-read the context and retry on purpose."
            ),
        }
    }
}

impl std::error::Error for ContextError {}

/// One append-only event stream bound to one model spec.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Context {
    pub id: String,
    pub model_spec: String,
    archived: bool,
    events: Vec<Event>,
}

impl Context {
    /// Create an empty context bound to one model spec.
    pub fn create(id: &str, model_spec: &str) -> Self {
        Self {
            id: id.to_string(),
            model_spec: model_spec.to_string(),
            archived: false,
            events: Vec::new(),
        }
    }

    /// True when the context is sealed.
    pub fn is_archived(&self) -> bool {
        self.archived
    }

    /// Append one event against the expected next sequence.
    pub fn append(
        &mut self,
        expected_seq: u32,
        kind: &str,
        payload: &str,
    ) -> Result<(), ContextError> {
        if self.archived {
            return Err(ContextError::Archived);
        }
        let next = self.events.len() as u32;
        if expected_seq != next {
            return Err(ContextError::Sequence);
        }
        self.events.push(Event {
            seq: next,
            kind: kind.to_string(),
            payload: payload.to_string(),
        });
        Ok(())
    }

    /// Seal the context. Existing events stay readable.
    pub fn archive(&mut self) {
        self.archived = true;
    }

    /// Read events in sequence order, optionally bounded by a range and limit.
    pub fn read(&self, from: Option<u32>, to: Option<u32>, limit: Option<u32>) -> Vec<&Event> {
        let start = from.unwrap_or(0);
        let end = to.unwrap_or(u32::MAX);
        let mut out: Vec<&Event> = self
            .events
            .iter()
            .filter(|event| event.seq >= start && event.seq <= end)
            .collect();
        if let Some(limit) = limit.map(|value| value as usize) {
            out.truncate(limit);
        }
        out
    }

    /// Search canonical event text for a literal substring.
    pub fn grep(&self, pattern: &str) -> Vec<&Event> {
        self.events
            .iter()
            .filter(|event| event.payload.contains(pattern) || event.kind.contains(pattern))
            .collect()
    }

    /// Number of recorded events.
    pub fn len(&self) -> usize {
        self.events.len()
    }

    /// True when no events are recorded.
    pub fn is_empty(&self) -> bool {
        self.events.is_empty()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn append_records_in_sequence_order() {
        let mut context = Context::create("c1", "local/qwen3.5:4b");
        context.append(0, "user", "hello").unwrap();
        context.append(1, "assistant", "hi").unwrap();
        let events = context.read(None, None, None);
        assert_eq!(events.len(), 2);
        assert_eq!(events[0].payload, "hello");
        assert_eq!(events[1].seq, 1);
    }

    #[test]
    fn sequence_mismatch_fails_closed_without_adding() {
        let mut context = Context::create("c1", "local/model");
        context.append(0, "user", "first").unwrap();
        let retry = context.append(5, "user", "second");
        assert_eq!(retry.unwrap_err(), ContextError::Sequence);
        assert_eq!(context.len(), 1);
    }

    #[test]
    fn archived_context_rejects_append_but_stays_readable() {
        let mut context = Context::create("c1", "local/model");
        context.append(0, "user", "keep").unwrap();
        context.archive();
        assert!(context.is_archived());
        assert_eq!(
            context.append(1, "user", "new").unwrap_err(),
            ContextError::Archived
        );
        let events = context.read(None, None, None);
        assert_eq!(events.len(), 1);
        assert_eq!(events[0].payload, "keep");
    }

    #[test]
    fn grep_finds_matching_events() {
        let mut context = Context::create("c1", "local/model");
        context.append(0, "user", "needle here").unwrap();
        context.append(1, "assistant", "plain reply").unwrap();
        let hits = context.grep("needle");
        assert_eq!(hits.len(), 1);
        assert_eq!(hits[0].seq, 0);
    }

    #[test]
    fn read_respects_range_and_limit() {
        let mut context = Context::create("c1", "local/model");
        for index in 0..4 {
            context
                .append(index, "note", &format!("item {index}"))
                .unwrap();
        }
        let page = context.read(Some(1), Some(2), Some(1));
        assert_eq!(page.len(), 1);
        assert_eq!(page[0].seq, 1);
    }

    #[test]
    fn empty_context_is_tracked() {
        let context = Context::create("c1", "local/model");
        assert!(context.is_empty());
        assert!(!context.is_archived());
        assert_eq!(context.len(), 0);
        let mut context = context;
        context.append(0, "user", "x").unwrap();
        assert!(!context.is_empty());
        assert_eq!(context.len(), 1);
    }

    #[test]
    fn error_codes_and_messages_are_fixed() {
        assert_eq!(ContextError::Archived.code(), "denied");
        assert_eq!(ContextError::Sequence.code(), "invalid_instruction");
        assert!(ContextError::Archived.to_string().contains("archived"));
        assert!(ContextError::Sequence.to_string().contains("Re-read"));
    }
}
