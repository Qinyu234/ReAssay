use super::Engine;

pub struct Snapshot<'a> {
    pub(super) engine: &'a Engine,
    sequence: u64,
}

impl Snapshot<'_> {
    pub fn sequence(&self) -> u64 {
        self.sequence
    }

    pub fn read(&self, key: &[u8]) -> Option<&[u8]> {
        let versions = self.engine.versions.get(key)?;
        versions
            .iter()
            .rev()
            .find(|version| version.sequence <= self.sequence)
            .and_then(|version| version.value.as_deref())
    }
}
