use reassay_path::{PathError, RelPath};
use std::fmt;
use std::io;

/// One atom failure.
#[derive(Debug)]
pub enum FsError {
    Path(PathError),
    NotFound(String),
    WrongKind(String),
    Exists(String),
    NotEmpty(String),
    TooManyFiles(u32),
    InvalidPattern(String),
    Io { path: String, source: io::Error },
}

impl FsError {
    pub fn code(&self) -> &'static str {
        match self {
            FsError::Path(error) => error.code(),
            FsError::NotFound(_) => "not_found",
            FsError::WrongKind(_) => "wrong_kind",
            FsError::Exists(_) => "exists",
            FsError::NotEmpty(_) => "not_empty",
            FsError::TooManyFiles(_) => "too_many_files",
            FsError::InvalidPattern(_) => "invalid_pattern",
            FsError::Io { .. } => "io",
        }
    }
}

impl fmt::Display for FsError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            FsError::Path(error) => write!(f, "{error}"),
            FsError::NotFound(path) => write!(
                f,
                "No file or folder found at \"{path}\". Check the spelling \
and that it sits under a mounted folder."
            ),
            FsError::WrongKind(path) => write!(
                f,
                "\"{path}\" is not the expected kind (file or folder). Check the path."
            ),
            FsError::Exists(path) => write!(
                f,
                "\"{path}\" already exists. Choose another name or overwrite it on purpose."
            ),
            FsError::NotEmpty(path) => write!(
                f,
                "\"{path}\" still holds other files or folders. Remove them first, \
or pick an empty folder."
            ),
            FsError::TooManyFiles(limit) => write!(
                f,
                "Too many files to show at once (limit {limit}). \
Narrow the folder or raise the limit."
            ),
            FsError::InvalidPattern(pattern) => write!(
                f,
                "\"{pattern}\" is not a valid search pattern. Use at least one character."
            ),
            FsError::Io { path, .. } => write!(
                f,
                "Could not read \"{path}\". Check file permissions and that the file \
is not locked by another program."
            ),
        }
    }
}

impl std::error::Error for FsError {}

impl From<PathError> for FsError {
    fn from(error: PathError) -> Self {
        FsError::Path(error)
    }
}

pub(crate) fn io_at(path: &RelPath, source: io::Error) -> FsError {
    if source.kind() == io::ErrorKind::NotFound {
        return FsError::NotFound(path.as_str().to_string());
    }
    FsError::Io {
        path: path.as_str().to_string(),
        source,
    }
}
