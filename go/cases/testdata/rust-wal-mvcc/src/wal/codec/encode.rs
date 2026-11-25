use super::cursor::{ENTRY_MIN_LEN, MAGIC};
use crate::wal::{Record, WalError};

pub(super) fn encode(records: &[Record<'_>]) -> Result<Vec<u8>, WalError> {
    let count = u32::try_from(records.len()).map_err(|_| WalError::CountOverflow)?;
    let mut output = Vec::with_capacity(MAGIC.len() + 4 + records.len() * ENTRY_MIN_LEN);
    output.extend_from_slice(MAGIC);
    output.extend_from_slice(&count.to_le_bytes());
    for record in records {
        if record.key.is_empty() {
            return Err(WalError::EmptyKey);
        }
        let key_len = u32::try_from(record.key.len()).map_err(|_| WalError::CountOverflow)?;
        output.extend_from_slice(&record.sequence.to_le_bytes());
        output.extend_from_slice(&key_len.to_le_bytes());
        write_value(&mut output, record.value)?;
        output.extend_from_slice(record.key);
    }
    Ok(output)
}

fn write_value(output: &mut Vec<u8>, value: Option<&[u8]>) -> Result<(), WalError> {
    match value {
        Some(value) => {
            let length = u32::try_from(value.len()).map_err(|_| WalError::CountOverflow)?;
            output.push(1);
            output.extend_from_slice(&length.to_le_bytes());
            output.extend_from_slice(value);
        }
        None => {
            output.push(0);
            output.extend_from_slice(&0u32.to_le_bytes());
        }
    }
    Ok(())
}
