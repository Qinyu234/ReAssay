#[derive(Debug, PartialEq, Eq)]
pub enum MvccError {
    OutOfOrder,
    EmptyCommit,
}

impl std::fmt::Display for MvccError {
    fn fmt(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        match self {
            Self::OutOfOrder => formatter.write_str("WAL sequence is out of order"),
            Self::EmptyCommit => formatter.write_str("cannot commit an empty batch"),
        }
    }
}

impl std::error::Error for MvccError {}
