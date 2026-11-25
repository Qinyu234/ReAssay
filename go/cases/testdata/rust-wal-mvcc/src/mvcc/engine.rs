use std::collections::BTreeMap;

use super::errors::MvccError;
use super::snapshot::Snapshot;
use super::version::Version;
use crate::wal::Record;

#[derive(Debug, Default)]
pub struct Engine {
    next_sequence: u64,
    pub(super) versions: BTreeMap<Vec<u8>, Vec<Version>>,
}

impl Engine {
    pub fn apply(&mut self, record: Record<'_>) -> Result<(), MvccError> {
        if record.sequence < self.next_sequence || record.sequence == u64::MAX {
            return Err(MvccError::OutOfOrder);
        }
        self.versions
            .entry(record.key.to_vec())
            .or_default()
            .push(Version {
                sequence: record.sequence,
                value: record.value.map(<[u8]>::to_vec),
            });
        self.next_sequence = record.sequence + 1;
        Ok(())
    }

    pub fn commit(&mut self, records: &[Record<'_>]) -> Result<(), MvccError> {
        if records.is_empty() {
            return Err(MvccError::EmptyCommit);
        }
        for record in records {
            self.apply(*record)?;
        }
        Ok(())
    }

    pub fn snapshot(&self) -> Snapshot<'_> {
        Snapshot { engine: self, sequence: self.next_sequence.saturating_sub(1) }
    }

    pub fn latest_sequence(&self) -> u64 {
        self.next_sequence.saturating_sub(1)
    }
}
