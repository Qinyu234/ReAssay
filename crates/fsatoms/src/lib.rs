mod atoms;
mod diff;
mod error;
mod hex;
mod types;
mod write;

pub use atoms::{cat, find, glob_match, grep_literal, ls, resolve, sha256_file, stat};
pub use diff::diff_text;
pub use error::FsError;
pub use hex::hex;
pub use types::{Entry, Hunk, StatInfo, TextMatch, TextWindow};
pub use write::{
    chmod, compensate, cp, mkdir, mv, rm, rmdir, sed, sed_delete, sed_insert, tee, touch, truncate,
    Inverse,
};

#[cfg(test)]
mod tests;
