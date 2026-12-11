//! Studies, cells, and read-only oracle comparison.
//!
//! A study references workflow specs and records one cell per
//! assignment × repetition. Oracles only append a metric to a cell; they never
//! touch the graded run. Failed cells stay visible and comparable.

use std::fmt;

/// Cell lifecycle state.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum CellStatus {
    Pending,
    Ok,
    Failed,
}

/// One assignment × repetition cell.
#[derive(Debug, Clone, PartialEq)]
pub struct Cell {
    pub cell_id: String,
    pub assignment: String,
    pub repetition: u32,
    pub run_id: Option<String>,
    pub status: CellStatus,
    pub score: Option<f64>,
}

/// Experiment failure.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum StudyError {
    /// Study is sealed and rejects new cells.
    Archived,
    /// Request is outside the declared repetition or assignment bounds.
    Invalid,
    /// No cell matches the id.
    UnknownCell,
}

impl StudyError {
    pub fn code(self) -> &'static str {
        match self {
            StudyError::Archived => "denied",
            StudyError::Invalid => "invalid_instruction",
            StudyError::UnknownCell => "not_found",
        }
    }
}

impl fmt::Display for StudyError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            StudyError::Archived => write!(
                f,
                "This study is sealed and cannot start new cells. Define a new study."
            ),
            StudyError::Invalid => write!(
                f,
                "The cell is outside the declared repetitions or assignment."
            ),
            StudyError::UnknownCell => write!(f, "No cell matches that id. Check the cell id."),
        }
    }
}

impl std::error::Error for StudyError {}

/// One immutable comparison protocol.
#[derive(Debug, Clone, PartialEq)]
pub struct Study {
    pub study_id: String,
    pub baseline: [u8; 32],
    pub candidates: Vec<[u8; 32]>,
    pub repetitions: u32,
    archived: bool,
    cells: Vec<Cell>,
}

/// Aggregated comparison over a study.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Comparison {
    pub total: usize,
    pub ok: usize,
    pub failed: usize,
}

impl Study {
    /// Register an immutable study. `repetitions` must be at least one.
    pub fn define(
        study_id: &str,
        baseline: [u8; 32],
        candidates: Vec<[u8; 32]>,
        repetitions: u32,
    ) -> Result<Study, StudyError> {
        if repetitions == 0 {
            return Err(StudyError::Invalid);
        }
        Ok(Self {
            study_id: study_id.to_string(),
            baseline,
            candidates,
            repetitions,
            archived: false,
            cells: Vec::new(),
        })
    }

    pub fn is_archived(&self) -> bool {
        self.archived
    }

    /// Start one cell for an assignment and repetition, pinning a workflow run.
    #[expect(clippy::expect_used, reason = "invariant: just pushed")]
    pub fn run_cell(
        &mut self,
        assignment: &str,
        repetition: u32,
        run_id: &str,
    ) -> Result<&Cell, StudyError> {
        if self.archived {
            return Err(StudyError::Archived);
        }
        if repetition >= self.repetitions {
            return Err(StudyError::Invalid);
        }
        let cell_id = format!("{assignment}-{repetition}");
        if self.cells.iter().any(|cell| cell.cell_id == cell_id) {
            return Err(StudyError::Invalid);
        }
        self.cells.push(Cell {
            cell_id,
            assignment: assignment.to_string(),
            repetition,
            run_id: Some(run_id.to_string()),
            status: CellStatus::Pending,
            score: None,
        });
        Ok(self.cells.last().expect("just pushed"))
    }

    /// Apply a read-only oracle result to one cell. The oracle does not mutate
    /// the graded run; it only records a score and the cell's verdict.
    pub fn oracle(&mut self, cell_id: &str, score: f64, passed: bool) -> Result<(), StudyError> {
        let cell = self
            .cells
            .iter_mut()
            .find(|cell| cell.cell_id == cell_id)
            .ok_or(StudyError::UnknownCell)?;
        cell.score = Some(score);
        cell.status = if passed {
            CellStatus::Ok
        } else {
            CellStatus::Failed
        };
        Ok(())
    }

    /// Read recorded cells, optionally filtered by assignment.
    pub fn read(&self, assignment: Option<&str>) -> Vec<&Cell> {
        self.cells
            .iter()
            .filter(|cell| match assignment {
                Some(name) => cell.assignment == name,
                None => true,
            })
            .collect()
    }

    /// Aggregate comparison. Failed cells remain listed and counted.
    pub fn compare(&self) -> Comparison {
        let ok = self
            .cells
            .iter()
            .filter(|cell| cell.status == CellStatus::Ok)
            .count();
        let failed = self
            .cells
            .iter()
            .filter(|cell| cell.status == CellStatus::Failed)
            .count();
        Comparison {
            total: self.cells.len(),
            ok,
            failed,
        }
    }

    /// Seal the study; existing cells stay readable.
    pub fn archive(&mut self) {
        self.archived = true;
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn study() -> Study {
        Study::define("s1", [1u8; 32], vec![[2u8; 32]], 3).unwrap()
    }

    #[test]
    fn zero_repetitions_is_rejected() {
        assert_eq!(
            Study::define("s", [0u8; 32], Vec::new(), 0).unwrap_err(),
            StudyError::Invalid
        );
    }

    #[test]
    fn repetition_out_of_range_is_rejected() {
        let mut study = study();
        assert_eq!(
            study.run_cell("case-a", 3, "r1").unwrap_err(),
            StudyError::Invalid
        );
    }

    #[test]
    fn archived_study_rejects_new_cells() {
        let mut study = study();
        study.archive();
        assert_eq!(
            study.run_cell("case-a", 0, "r1").unwrap_err(),
            StudyError::Archived
        );
    }

    #[test]
    fn failed_cells_are_retained_and_flagged() {
        let mut study = study();
        study.run_cell("case-a", 0, "r1").unwrap();
        study.run_cell("case-a", 1, "r2").unwrap();
        study.oracle("case-a-0", 0.9, true).unwrap();
        study.oracle("case-a-1", 0.2, false).unwrap();
        let cells = study.read(None);
        assert_eq!(cells.len(), 2);
        let failed = cells
            .iter()
            .find(|cell| cell.status == CellStatus::Failed)
            .expect("failed cell retained");
        assert_eq!(failed.cell_id, "case-a-1");
        let comparison = study.compare();
        assert_eq!(comparison.total, 2);
        assert_eq!(comparison.ok, 1);
        assert_eq!(comparison.failed, 1);
    }

    #[test]
    fn compare_counts_ok_failed_and_pending() {
        let mut study = study();
        study.run_cell("case-a", 0, "r1").unwrap();
        study.run_cell("case-a", 1, "r2").unwrap();
        study.run_cell("case-a", 2, "r3").unwrap();
        study.oracle("case-a-0", 0.9, true).unwrap();
        study.oracle("case-a-1", 0.2, false).unwrap();
        let comparison = study.compare();
        assert_eq!(comparison.total, 3);
        assert_eq!(comparison.ok, 1);
        assert_eq!(comparison.failed, 1);
    }

    #[test]
    fn read_filters_by_assignment() {
        let mut study = study();
        study.run_cell("case-a", 0, "r1").unwrap();
        study.run_cell("case-b", 0, "r2").unwrap();
        let only_a = study.read(Some("case-a"));
        assert_eq!(only_a.len(), 1);
        assert_eq!(only_a[0].cell_id, "case-a-0");
        assert_eq!(study.read(None).len(), 2);
    }

    #[test]
    fn archived_study_reports_sealed() {
        let fresh = study();
        assert!(!fresh.is_archived());
        let mut study = study();
        study.archive();
        assert!(study.is_archived());
    }

    #[test]
    fn unknown_cell_oracle_is_rejected() {
        let mut study = study();
        assert_eq!(
            study.oracle("missing", 0.5, true).unwrap_err(),
            StudyError::UnknownCell
        );
    }

    #[test]
    fn error_codes_and_messages_are_fixed() {
        assert_eq!(StudyError::Archived.code(), "denied");
        assert_eq!(StudyError::Invalid.code(), "invalid_instruction");
        assert_eq!(StudyError::UnknownCell.code(), "not_found");
        assert!(StudyError::Archived.to_string().contains("sealed"));
        assert!(StudyError::UnknownCell.to_string().contains("cell id"));
    }
}
