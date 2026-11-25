use std::fmt;

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub struct Record<'a> {
    pub sequence: u64,
    pub key: &'a [u8],
    pub value: Option<&'a [u8]>,
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum WalError {
    InvalidMagic,
    Truncated,
    TrailingData,
    InvalidMarker,
    EmptyKey,
    TooManyRecords,
    CountOverflow,
}

impl fmt::Display for WalError {
    fn fmt(&self, formatter: &mut fmt::Formatter<'_>) -> fmt::Result {
        let message = match self {
            Self::InvalidMagic => "invalid WAL magic",
            Self::Truncated => "truncated WAL data",
            Self::TrailingData => "trailing WAL data",
            Self::InvalidMarker => "invalid value marker",
            Self::EmptyKey => "empty WAL key",
            Self::TooManyRecords => "record count exceeds WAL size",
            Self::CountOverflow => "record count exceeds u32",
        };
        formatter.write_str(message)
    }
}

impl std::error::Error for WalError {}
