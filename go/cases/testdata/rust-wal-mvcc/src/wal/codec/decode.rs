use super::cursor::{Cursor, ENTRY_MIN_LEN, MAGIC};
use crate::wal::{Record, WalError};

pub(super) fn decode(bytes: &[u8]) -> Result<Vec<Record<'_>>, WalError> {
    let mut cursor = Cursor::new(bytes);
    if cursor.take(MAGIC.len())? != MAGIC {
        return Err(WalError::InvalidMagic);
    }
    let count = cursor.u32()? as usize;
    if count > (bytes.len() - cursor.offset()) / ENTRY_MIN_LEN {
        return Err(WalError::TooManyRecords);
    }
    let mut records = Vec::with_capacity(count);
    for _ in 0..count {
        let sequence = cursor.u64()?;
        let key_len = cursor.u32()? as usize;
        let value = read_value(&mut cursor)?;
        let key = cursor.take(key_len)?;
        if key.is_empty() {
            return Err(WalError::EmptyKey);
        }
        records.push(Record { sequence, key, value });
    }
    if cursor.offset() != bytes.len() {
        return Err(WalError::TrailingData);
    }
    Ok(records)
}

fn read_value<'a>(cursor: &mut Cursor<'a>) -> Result<Option<&'a [u8]>, WalError> {
    match cursor.u8()? {
        0 => {
            if cursor.u32()? != 0 {
                return Err(WalError::InvalidMarker);
            }
            Ok(None)
        }
        1 => {
            let length = cursor.u32()? as usize;
            cursor.take(length).map(Some)
        }
        _ => Err(WalError::InvalidMarker),
    }
}
