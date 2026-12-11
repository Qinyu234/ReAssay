//! Workflow specs and append-only runs.
//!
//! A spec is an immutable compiled graph. A run records one attempt sequence;
//! retry appends a new attempt, fork copies a recorded prefix, and the source
//! run is never rewritten.

use reassay_pyflow::{compile, hash, Ir, PyflowError};
use std::fmt;

/// One recorded run event.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Event {
    pub seq: u32,
    pub kind: String,
    pub payload: String,
}

/// Workflow failure.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum WorkflowError {
    /// Sequence does not match the next event.
    Sequence,
    /// Run is archived or cancelled and rejects new events.
    Sealed,
    /// Compile failed.
    Compile(PyflowError),
}

impl WorkflowError {
    pub fn code(self) -> &'static str {
        match self {
            WorkflowError::Sequence => "invalid_instruction",
            WorkflowError::Sealed => "denied",
            WorkflowError::Compile(error) => error.code(),
        }
    }
}

impl fmt::Display for WorkflowError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            WorkflowError::Sequence => write!(
                f,
                "The run sequence does not match. Re-read the run and retry on purpose."
            ),
            WorkflowError::Sealed => write!(
                f,
                "This run is sealed and cannot take new events. Start a new run."
            ),
            WorkflowError::Compile(error) => write!(f, "{error}"),
        }
    }
}

impl std::error::Error for WorkflowError {}

impl From<PyflowError> for WorkflowError {
    fn from(error: PyflowError) -> Self {
        WorkflowError::Compile(error)
    }
}

/// One immutable compiled workflow spec.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Spec {
    pub workflow_id: [u8; 32],
    pub ir: Ir,
}

/// One execution of one spec.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Run {
    pub run_id: String,
    pub workflow_id: [u8; 32],
    events: Vec<Event>,
    cancelled: bool,
    archived: bool,
}

impl Spec {
    /// Compile source into an immutable, content-addressed spec.
    pub fn define(source: &str) -> Result<Spec, WorkflowError> {
        let ir = compile(source)?;
        let workflow_id = hash(&ir);
        Ok(Spec { workflow_id, ir })
    }
}

impl Run {
    /// Start a run against a spec.
    pub fn start(spec: &Spec, run_id: &str) -> Self {
        Self {
            run_id: run_id.to_string(),
            workflow_id: spec.workflow_id,
            events: Vec::new(),
            cancelled: false,
            archived: false,
        }
    }

    pub fn is_cancelled(&self) -> bool {
        self.cancelled
    }

    pub fn is_archived(&self) -> bool {
        self.archived
    }

    /// Append one event against the expected next sequence.
    pub fn append(
        &mut self,
        expected_seq: u32,
        kind: &str,
        payload: &str,
    ) -> Result<(), WorkflowError> {
        self.ensure_open()?;
        let next = self.events.len() as u32;
        if expected_seq != next {
            return Err(WorkflowError::Sequence);
        }
        self.events.push(Event {
            seq: next,
            kind: kind.to_string(),
            payload: payload.to_string(),
        });
        Ok(())
    }

    /// Append an external signal event.
    pub fn signal(&mut self, signal: &str, payload: &str) -> Result<(), WorkflowError> {
        self.ensure_open()?;
        let seq = self.events.len() as u32;
        self.events.push(Event {
            seq,
            kind: format!("signal:{signal}"),
            payload: payload.to_string(),
        });
        Ok(())
    }

    /// Cancel the run: no new step starts afterwards.
    pub fn cancel(&mut self) {
        self.cancelled = true;
        let seq = self.events.len() as u32;
        self.events.push(Event {
            seq,
            kind: "cancelled".to_string(),
            payload: String::new(),
        });
    }

    /// Seal the run; existing events stay readable.
    pub fn archive(&mut self) {
        self.archived = true;
    }

    /// Read recorded events in sequence order.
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

    /// Number of recorded events.
    pub fn len(&self) -> usize {
        self.events.len()
    }

    /// Whether the run has no events.
    pub fn is_empty(&self) -> bool {
        self.events.is_empty()
    }

    /// Fork a new run from a recorded prefix. The source run stays unchanged.
    pub fn fork(source: &Run, at: Option<u32>, new_id: &str) -> Run {
        let end = at.unwrap_or(u32::MAX);
        let events = source
            .events
            .iter()
            .filter(|event| event.seq <= end)
            .cloned()
            .collect();
        Run {
            run_id: new_id.to_string(),
            workflow_id: source.workflow_id,
            events,
            cancelled: false,
            archived: false,
        }
    }

    fn ensure_open(&self) -> Result<(), WorkflowError> {
        if self.cancelled || self.archived {
            return Err(WorkflowError::Sealed);
        }
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn spec() -> Spec {
        Spec::define("series step step loop max_iterations 2 fanout all").unwrap()
    }

    #[test]
    fn define_is_content_addressed() {
        let first = spec();
        let second = Spec::define("series step step loop max_iterations 2 fanout all").unwrap();
        assert_eq!(first.workflow_id, second.workflow_id);
        assert_eq!(
            format!("{first:?}"),
            format!("{second:?}"),
            "two full definitions must match byte-for-byte"
        );
    }

    #[test]
    fn append_records_in_sequence() {
        let mut run = Run::start(&spec(), "r1");
        run.append(0, "step", "one").unwrap();
        run.append(1, "step", "two").unwrap();
        assert_eq!(run.read(None, None, None).len(), 2);
    }

    #[test]
    fn sequence_mismatch_fails_closed() {
        let mut run = Run::start(&spec(), "r1");
        run.append(0, "step", "one").unwrap();
        assert_eq!(
            run.append(5, "step", "two").unwrap_err(),
            WorkflowError::Sequence
        );
        assert_eq!(run.len(), 1);
    }

    #[test]
    fn sealed_run_rejects_new_events() {
        let mut run = Run::start(&spec(), "r1");
        run.append(0, "step", "one").unwrap();
        run.archive();
        assert!(run.is_archived());
        assert_eq!(
            run.append(1, "step", "two").unwrap_err(),
            WorkflowError::Sealed
        );
    }

    #[test]
    fn cancel_stops_new_steps() {
        let mut run = Run::start(&spec(), "r1");
        run.append(0, "step", "one").unwrap();
        run.cancel();
        assert!(run.is_cancelled());
        assert_eq!(
            run.signal("retry", "again").unwrap_err(),
            WorkflowError::Sealed
        );
    }

    #[test]
    fn fork_copies_prefix_without_touching_source() {
        let mut source = Run::start(&spec(), "r1");
        source.append(0, "step", "one").unwrap();
        source.append(1, "step", "two").unwrap();
        let forked = Run::fork(&source, Some(0), "r2");
        assert_eq!(forked.read(None, None, None).len(), 1);
        assert_eq!(source.read(None, None, None).len(), 2);
        assert_eq!(forked.workflow_id, source.workflow_id);
    }

    #[test]
    fn read_respects_from_and_to_bounds() {
        let mut run = Run::start(&spec(), "r1");
        for seq in 0..3 {
            run.append(seq, "step", &seq.to_string()).unwrap();
        }
        let range = run.read(Some(1), Some(2), None);
        assert_eq!(range.len(), 2);
        assert_eq!(range[0].seq, 1);
        assert_eq!(range[1].seq, 2);
    }

    #[test]
    fn is_empty_tracks_recorded_events() {
        let run = Run::start(&spec(), "r1");
        assert!(run.is_empty());
        assert!(!run.is_cancelled());
        assert!(!run.is_archived());
        assert_eq!(run.len(), 0);
        let mut run = run;
        run.append(0, "step", "one").unwrap();
        assert!(!run.is_empty());
        assert_eq!(run.len(), 1);
    }

    #[test]
    fn fork_prefix_includes_the_bound_event() {
        let mut source = Run::start(&spec(), "r1");
        source.append(0, "step", "one").unwrap();
        source.append(1, "step", "two").unwrap();
        let forked = Run::fork(&source, Some(1), "r2");
        assert_eq!(forked.read(None, None, None).len(), 2);
    }

    #[test]
    fn error_codes_and_messages_are_fixed() {
        assert_eq!(WorkflowError::Sequence.code(), "invalid_instruction");
        assert_eq!(WorkflowError::Sealed.code(), "denied");
        assert_eq!(
            WorkflowError::Compile(PyflowError::Forbidden).code(),
            PyflowError::Forbidden.code()
        );
        assert!(WorkflowError::Sealed.to_string().contains("sealed"));
        assert!(WorkflowError::Sequence.to_string().contains("Re-read"));
    }
}
