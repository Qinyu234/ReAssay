use std::collections::BTreeMap;

use super::version::Version;

pub struct Snapshot {
    versions: BTreeMap<Vec<u8>, Vec<Version>>,
    sequence: u64,
}

impl Snapshot {
    pub(super) fn new(versions: BTreeMap<Vec<u8>, Vec<Version>>, sequence: u64) -> Self {
        Self { versions, sequence }
    }

    pub fn sequence(&self) -> u64 {
        self.sequence
    }

    pub fn read(&self, key: &[u8]) -> Option<&[u8]> {
        self.versions
            .get(key)?
            .iter()
            .rev()
            .find(|version| version.sequence <= self.sequence)
            .and_then(|version| version.value.as_deref())
    }
}
