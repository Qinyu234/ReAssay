use crate::wal::{Record, WalError};

pub(super) const MAGIC: &[u8; 4] = b"RMW1";
pub(super) const ENTRY_MIN_LEN: usize = 17;

pub(super) struct Cursor<'a> {
    bytes: &'a [u8],
    offset: usize,
}

impl<'a> Cursor<'a> {
    pub(super) fn new(bytes: &'a [u8]) -> Self {
        Self { bytes, offset: 0 }
    }

    pub(super) fn take(&mut self, length: usize) -> Result<&'a [u8], WalError> {
        let end = self.offset.checked_add(length).ok_or(WalError::Truncated)?;
        if end > self.bytes.len() {
            return Err(WalError::Truncated);
        }
        let value = &self.bytes[self.offset..end];
        self.offset = end;
        Ok(value)
    }

    pub(super) fn u8(&mut self) -> Result<u8, WalError> {
        Ok(self.take(1)?[0])
    }

    pub(super) fn u32(&mut self) -> Result<u32, WalError> {
        let bytes: [u8; 4] = self.take(4)?.try_into().map_err(|_| WalError::Truncated)?;
        Ok(u32::from_le_bytes(bytes))
    }

    pub(super) fn u64(&mut self) -> Result<u64, WalError> {
        let bytes: [u8; 8] = self.take(8)?.try_into().map_err(|_| WalError::Truncated)?;
        Ok(u64::from_le_bytes(bytes))
    }

    pub(super) fn offset(&self) -> usize {
        self.offset
    }
}
